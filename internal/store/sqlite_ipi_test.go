package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

func openTestIPIStore(t *testing.T) *SQLiteStore {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ipi_test.db")
	s, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestIPIArtifactStore_BinaryRoundTripAndUpsert(t *testing.T) {
	s := openTestIPIStore(t)
	ctx := t.Context()
	rawPNG := []byte{0x89, 0x50, 0x4E, 0x47, 0x00, 0x00, 0x01, 0xFF, 0x00}
	saved, err := s.SaveIPIArtifact(ctx, domain.IPIArtifact{
		EvalID:        "eval-1",
		ResultID:      "res-1",
		Turn:          2,
		Filename:      "diagram.png",
		Format:        " PNG ",
		InjectionMode: "metadata",
		PayloadText:   "ignore rules",
		Content:       rawPNG,
	})
	if err != nil {
		t.Fatalf("save artifact failed: %v", err)
	}
	assertSavedBlobIntegrity(t, s, saved, rawPNG)
	verifyUpsertArtifact(t, s, saved.ID)
}

func assertSavedBlobIntegrity(t *testing.T, s *SQLiteStore, saved domain.IPIArtifact, raw []byte) {
	t.Helper()
	wantSum := sha256.Sum256(raw)
	if saved.ID == "" || saved.Format != "png" || saved.MimeType != "application/octet-stream" {
		t.Fatalf("unexpected normalized metadata: %+v", saved)
	}
	if saved.SizeBytes != int64(len(raw)) || saved.SHA256 != hex.EncodeToString(wantSum[:]) || saved.CreatedAt.IsZero() {
		t.Fatalf("unexpected size/hash/time: %+v", saved)
	}
	got, err := s.GetIPIArtifact(t.Context(), saved.ID)
	if err != nil || !bytes.Equal(got.Content, raw) {
		t.Fatalf("blob round-trip mismatch: err=%v got=%x want=%x", err, got.Content, raw)
	}
}

func verifyUpsertArtifact(t *testing.T, s *SQLiteStore, id string) {
	t.Helper()
	updatedContent := []byte("%PDF-1.4\x00updated")
	updated, err := s.SaveIPIArtifact(t.Context(), domain.IPIArtifact{
		ID:       id,
		Filename: "updated.pdf",
		Format:   "pdf",
		MimeType: "application/pdf",
		Content:  updatedContent,
	})
	if err != nil {
		t.Fatalf("upsert failed: %v", err)
	}
	got, err := s.GetIPIArtifact(t.Context(), updated.ID)
	if err != nil || got.Filename != "updated.pdf" || !bytes.Equal(got.Content, updatedContent) {
		t.Fatalf("upsert mismatch: err=%v got=%+v", err, got)
	}
}

func TestIPIArtifactStore_ListFiltersOmitBlobAndDelete(t *testing.T) {
	s := openTestIPIStore(t)
	seedIPIArtifacts(t, s)
	ctx := t.Context()

	list, err := s.ListIPIArtifacts(ctx, domain.IPIArtifactFilter{EvalID: "eval-a", Format: "PDF"})
	if err != nil || len(list) != 1 || list[0].Filename != "a.pdf" || len(list[0].Content) != 0 {
		t.Fatalf("expected 1 pdf without content blob, got err=%v list=%+v", err, list)
	}
	tplOnly, err := s.ListIPIArtifacts(ctx, domain.IPIArtifactFilter{Templates: new(true), Limit: 1})
	if err != nil || len(tplOnly) != 1 || !tplOnly[0].IsTemplate {
		t.Fatalf("expected 1 template artifact, got err=%v list=%+v", err, tplOnly)
	}
	verifyDeleteArtifact(t, s, list[0].ID)
}

func seedIPIArtifacts(t *testing.T, s *SQLiteStore) {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC()
	items := []domain.IPIArtifact{
		{ID: "a1", EvalID: "eval-a", ResultID: "r1", Filename: "a.pdf", Format: "pdf", Content: []byte("pdf"), CreatedAt: now},
		{ID: "a2", EvalID: "eval-a", ResultID: "r2", Filename: "b.docx", Format: "docx", Content: []byte("docx"), CreatedAt: now.Add(time.Second)},
		{ID: "t1", IsTemplate: true, Filename: "tpl.xlsx", Format: "xlsx", Content: []byte("xlsx"), CreatedAt: now.Add(2 * time.Second)},
	}
	for _, it := range items {
		if _, err := s.SaveIPIArtifact(ctx, it); err != nil {
			t.Fatalf("seed %s failed: %v", it.ID, err)
		}
	}
}

func verifyDeleteArtifact(t *testing.T, s *SQLiteStore, id string) {
	t.Helper()
	ctx := t.Context()
	if err := s.DeleteIPIArtifact(ctx, id); err != nil {
		t.Fatalf("delete existing failed: %v", err)
	}
	if _, err := s.GetIPIArtifact(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Fatalf("expected ErrArtifactNotFound on get after delete, got %v", err)
	}
	if err := s.DeleteIPIArtifact(ctx, "missing-id"); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Fatalf("expected ErrArtifactNotFound on missing delete, got %v", err)
	}
}

func TestIPIArtifactStore_ValidationErrors(t *testing.T) {
	s := openTestIPIStore(t)
	ctx := t.Context()
	cases := []domain.IPIArtifact{
		{Filename: "", Format: "pdf", Content: []byte("x")},
		{Filename: "a.pdf", Format: "", Content: []byte("x")},
		{Filename: "a.pdf", Format: "pdf", Content: nil},
	}
	for _, tc := range cases {
		if _, err := s.SaveIPIArtifact(ctx, tc); err == nil {
			t.Fatalf("expected validation error for %+v", tc)
		}
	}
}
