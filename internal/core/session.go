package core

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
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

// ShortID is the part safe to show in a status bar. Session ids start with a
// timestamp that is identical for every session opened on the same day, so the
// random suffix is the only distinguishing part.
func (s Session) ShortID() string {
	if i := strings.LastIndexByte(s.ID, '-'); i >= 0 && i+1 < len(s.ID) {
		return s.ID[i+1:]
	}
	if len(s.ID) <= 8 {
		return s.ID
	}
	return s.ID[:8]
}
