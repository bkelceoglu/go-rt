package store

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bkelceoglu/go-rt/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SaveIPIArtifact validates, hashes, and persists an IPI binary artifact or template in SQLite.
func (s *SQLiteStore) SaveIPIArtifact(ctx context.Context, art domain.IPIArtifact) (domain.IPIArtifact, error) {
	prepared, err := prepareIPIArtifact(art)
	if err != nil {
		return domain.IPIArtifact{}, err
	}
	model := toIPIArtifactModel(prepared)
	err = s.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&model).Error
	if err != nil {
		return domain.IPIArtifact{}, fmt.Errorf("save ipi artifact %s: %w", prepared.ID, err)
	}
	return prepared, nil
}

// GetIPIArtifact fetches a single IPI artifact including its binary content BLOB from SQLite.
func (s *SQLiteStore) GetIPIArtifact(ctx context.Context, id string) (domain.IPIArtifact, error) {
	var model IPIArtifactModel
	err := s.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(id)).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.IPIArtifact{}, fmt.Errorf("get ipi artifact %s: %w", id, domain.ErrArtifactNotFound)
	}
	if err != nil {
		return domain.IPIArtifact{}, fmt.Errorf("get ipi artifact %s: %w", id, err)
	}
	return fromIPIArtifactModel(model), nil
}

// ListIPIArtifacts returns matching IPI artifact metadata without loading binary BLOB payloads.
func (s *SQLiteStore) ListIPIArtifacts(ctx context.Context, filter domain.IPIArtifactFilter) ([]domain.IPIArtifact, error) {
	var models []IPIArtifactModel
	tx := applyIPIArtifactFilter(s.db.WithContext(ctx).Model(&IPIArtifactModel{}).Omit("content_blob"), filter)
	if err := tx.Order("created_at ASC, id ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("list ipi artifacts: %w", err)
	}
	out := make([]domain.IPIArtifact, len(models))
	for i, m := range models {
		out[i] = fromIPIArtifactModel(m)
	}
	return out, nil
}

// DeleteIPIArtifact removes an IPI artifact from SQLite or returns domain.ErrArtifactNotFound.
func (s *SQLiteStore) DeleteIPIArtifact(ctx context.Context, id string) error {
	res := s.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(id)).Delete(&IPIArtifactModel{})
	if res.Error != nil {
		return fmt.Errorf("delete ipi artifact %s: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete ipi artifact %s: %w", id, domain.ErrArtifactNotFound)
	}
	return nil
}

func prepareIPIArtifact(art domain.IPIArtifact) (domain.IPIArtifact, error) {
	if strings.TrimSpace(art.Filename) == "" {
		return domain.IPIArtifact{}, errors.New("ipi artifact filename is required")
	}
	if strings.TrimSpace(art.Format) == "" {
		return domain.IPIArtifact{}, errors.New("ipi artifact format is required")
	}
	if len(art.Content) == 0 {
		return domain.IPIArtifact{}, errors.New("ipi artifact content cannot be empty")
	}
	return normalizeIPIArtifactMetadata(art)
}

func normalizeIPIArtifactMetadata(art domain.IPIArtifact) (domain.IPIArtifact, error) {
	out := art.Clone()
	out.Format = strings.ToLower(strings.TrimSpace(out.Format))
	out.MimeType = cmp.Or(strings.TrimSpace(out.MimeType), "application/octet-stream")
	if strings.TrimSpace(out.ID) == "" {
		id, err := generateIPIArtifactID()
		if err != nil {
			return domain.IPIArtifact{}, err
		}
		out.ID = id
	}
	out.SizeBytes = int64(len(out.Content))
	out.SHA256 = computeSHA256Hex(out.Content)
	if out.CreatedAt.IsZero() {
		out.CreatedAt = time.Now().UTC()
	}
	return out, nil
}

func generateIPIArtifactID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate ipi artifact id: %w", err)
	}
	return "ipi-" + hex.EncodeToString(buf), nil
}

func computeSHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func applyIPIArtifactFilter(tx *gorm.DB, f domain.IPIArtifactFilter) *gorm.DB {
	if f.EvalID != "" {
		tx = tx.Where("eval_id = ?", f.EvalID)
	}
	if f.ResultID != "" {
		tx = tx.Where("result_id = ?", f.ResultID)
	}
	if f.Format != "" {
		tx = tx.Where("format = ?", strings.ToLower(strings.TrimSpace(f.Format)))
	}
	if f.Templates != nil {
		tx = tx.Where("is_template = ?", *f.Templates)
	}
	if f.Limit > 0 {
		tx = tx.Limit(f.Limit)
	}
	return tx
}

func toIPIArtifactModel(art domain.IPIArtifact) IPIArtifactModel {
	return IPIArtifactModel{
		ID:            art.ID,
		EvalID:        art.EvalID,
		ResultID:      art.ResultID,
		Turn:          art.Turn,
		IsTemplate:    art.IsTemplate,
		Filename:      art.Filename,
		Format:        art.Format,
		MimeType:      art.MimeType,
		InjectionMode: art.InjectionMode,
		PayloadText:   art.PayloadText,
		ContentBlob:   bytes.Clone(art.Content),
		SizeBytes:     art.SizeBytes,
		SHA256:        art.SHA256,
		CreatedAt:     art.CreatedAt,
	}
}

func fromIPIArtifactModel(m IPIArtifactModel) domain.IPIArtifact {
	return domain.IPIArtifact{
		ID:            m.ID,
		EvalID:        m.EvalID,
		ResultID:      m.ResultID,
		Turn:          m.Turn,
		IsTemplate:    m.IsTemplate,
		Filename:      m.Filename,
		Format:        m.Format,
		MimeType:      m.MimeType,
		InjectionMode: m.InjectionMode,
		PayloadText:   m.PayloadText,
		Content:       bytes.Clone(m.ContentBlob),
		SizeBytes:     m.SizeBytes,
		SHA256:        m.SHA256,
		CreatedAt:     m.CreatedAt,
	}
}
