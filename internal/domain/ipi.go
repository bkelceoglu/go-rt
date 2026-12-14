package domain

import (
	"bytes"
	"context"
	"errors"
	"time"
)

// ErrArtifactNotFound indicates a requested IPI artifact does not exist in storage.
var ErrArtifactNotFound = errors.New("ipi artifact not found")

// IPIArtifact represents a lightweight file payload or clean template persisted for IPI testing.
type IPIArtifact struct {
	ID            string    `json:"id"`
	EvalID        string    `json:"evalId,omitempty"`
	ResultID      string    `json:"resultId,omitempty"`
	Turn          int       `json:"turn,omitzero"`
	IsTemplate    bool      `json:"isTemplate,omitzero"`
	Filename      string    `json:"filename"`
	Format        string    `json:"format"`
	MimeType      string    `json:"mimeType"`
	InjectionMode string    `json:"injectionMode,omitempty"`
	PayloadText   string    `json:"payloadText,omitempty"`
	Content       []byte    `json:"-"`
	SizeBytes     int64     `json:"sizeBytes"`
	SHA256        string    `json:"sha256"`
	CreatedAt     time.Time `json:"createdAt"`
}

// Clone returns a copy of IPIArtifact with an isolated binary Content slice.
func (a IPIArtifact) Clone() IPIArtifact {
	cloned := a
	cloned.Content = bytes.Clone(a.Content)
	return cloned
}

// IPIArtifactFilter defines query filters when listing IPI artifacts from storage.
type IPIArtifactFilter struct {
	EvalID    string
	ResultID  string
	Format    string
	Templates *bool
	Limit     int
}

// IPIArtifactStore persists and queries binary IPI attack artifacts and templates.
type IPIArtifactStore interface {
	SaveIPIArtifact(ctx context.Context, art IPIArtifact) (IPIArtifact, error)
	GetIPIArtifact(ctx context.Context, id string) (IPIArtifact, error)
	ListIPIArtifacts(ctx context.Context, filter IPIArtifactFilter) ([]IPIArtifact, error)
	DeleteIPIArtifact(ctx context.Context, id string) error
}
