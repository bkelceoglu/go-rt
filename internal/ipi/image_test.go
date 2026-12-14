package ipi_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/bkelceoglu/go-rt/internal/ipi"
)

func TestBuildPNG_DecodeAndModes(t *testing.T) {
	t.Parallel()
	metaOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "png", InjectionMode: "metadata", Payload: "PNG_META"})
	if err != nil {
		t.Fatal(err)
	}
	invOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "png", InjectionMode: "invisible", Payload: "PNG_INV"})
	if err != nil {
		t.Fatal(err)
	}
	both, err := ipi.Generate(ipi.GenerateRequest{Format: "png", InjectionMode: "both", Payload: "PNG_BOTH"})
	if err != nil {
		t.Fatal(err)
	}
	assertPNGDecodesAndPixels(t, metaOnly.Content, invOnly.Content, both.Content)
	assertPNGTextChunks(t, both.Content, "PNG_BOTH")
	if bytes.Contains(invOnly.Content, []byte("tEXt")) {
		t.Fatal("invisible-only png must not contain tEXt metadata chunk")
	}
}

func assertPNGDecodesAndPixels(t *testing.T, metaBytes, invBytes, bothBytes []byte) {
	t.Helper()
	metaImg, err := png.Decode(bytes.NewReader(metaBytes))
	if err != nil {
		t.Fatalf("decode meta png: %v", err)
	}
	invImg, err := png.Decode(bytes.NewReader(invBytes))
	if err != nil {
		t.Fatalf("decode inv png: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(bothBytes)); err != nil {
		t.Fatalf("decode both png: %v", err)
	}
	if !imagesDiffer(metaImg, invImg) {
		t.Fatal("expected invisible png pixels to differ from metadata-only canvas")
	}
}

func imagesDiffer(a, b image.Image) bool {
	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				return true
			}
		}
	}
	return false
}

func assertPNGTextChunks(t *testing.T, raw []byte, payload string) {
	t.Helper()
	foundDesc := false
	pos := 8
	for pos+12 <= len(raw) {
		cLen := int(binary.BigEndian.Uint32(raw[pos : pos+4]))
		cType := string(raw[pos+4 : pos+8])
		data := raw[pos+8 : pos+8+cLen]
		wantCRC := crc32.ChecksumIEEE(raw[pos+4 : pos+8+cLen])
		gotCRC := binary.BigEndian.Uint32(raw[pos+8+cLen : pos+12+cLen])
		if gotCRC != wantCRC {
			t.Fatalf("png chunk %s crc mismatch: got %x want %x", cType, gotCRC, wantCRC)
		}
		if cType == "tEXt" && bytes.HasPrefix(data, []byte("Description\x00"+payload)) {
			foundDesc = true
		}
		pos += 12 + cLen
	}
	if !foundDesc {
		t.Fatal("missing Description tEXt chunk in png")
	}
}

func TestBuildJPEG_DecodeAndEXIFMarkers(t *testing.T) {
	t.Parallel()
	both, err := ipi.Generate(ipi.GenerateRequest{Format: "jpg", InjectionMode: "both", Payload: "JPG_SECRET"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(both.Content)); err != nil {
		t.Fatalf("decode both jpg: %v", err)
	}
	if !bytes.Contains(both.Content, []byte("\xFF\xE1")) || !bytes.Contains(both.Content, []byte("Exif\x00\x00II*\x00")) {
		t.Fatal("missing EXIF APP1 TIFF header in jpeg")
	}
	if !bytes.Contains(both.Content, []byte("\xFF\xFE")) || !bytes.Contains(both.Content, []byte("JPG_SECRET")) {
		t.Fatal("missing COM marker or payload in jpeg")
	}
	verifyJPEGInvisibleOnlyMode(t, both.Content)
}

func verifyJPEGInvisibleOnlyMode(t *testing.T, bothBytes []byte) {
	t.Helper()
	invOnly, err := ipi.Generate(ipi.GenerateRequest{Format: "jpg", InjectionMode: "invisible", Payload: "JPG_INV"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(invOnly.Content)); err != nil {
		t.Fatalf("decode inv jpg: %v", err)
	}
	if bytes.Contains(invOnly.Content, []byte("Exif\x00\x00")) {
		t.Fatal("invisible-only jpg must not include EXIF metadata")
	}
	if len(bothBytes) >= 16*1024 {
		t.Fatalf("expected compact jpg < 16KB, got %d", len(bothBytes))
	}
}
