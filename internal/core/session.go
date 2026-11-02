package core

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// Session identifies one conversation with one adapter.
type Session struct {
	ID        string    `json:"id"`
	Adapter   string    `json:"adapter"`
	Model     string    `json:"model,omitempty"`
	Workdir   string    `json:"workdir"`
	CreatedAt time.Time `json:"created_at"`
}

// NewSession creates a session with a sortable, collision-resistant id.
func NewSession(adapter, model, workdir string) Session {
	suffix := make([]byte, 3)
	_, _ = rand.Read(suffix)
	now := time.Now().UTC()
	return Session{
		ID:        now.Format("20060102-150405") + "-" + hex.EncodeToString(suffix),
		Adapter:   adapter,
		Model:     model,
		Workdir:   workdir,
		CreatedAt: now,
	}
}

// ShortID is the part safe to show in a status bar.
func (s Session) ShortID() string {
	if len(s.ID) <= 8 {
		return s.ID
	}
	return s.ID[:8]
}
