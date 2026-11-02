// Package store persists sessions as append-only JSONL event logs.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"rig/internal/core"
)

// Store owns the root directory of all sessions.
type Store struct {
	Root string
}

// DefaultRoot resolves $XDG_DATA_HOME/rig/sessions.
func DefaultRoot() (string, error) {
	if dir := os.Getenv("RIG_DATA_DIR"); dir != "" {
		return filepath.Join(dir, "sessions"), nil
	}
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "rig", "sessions"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "rig", "sessions"), nil
}

func Open(root string) Store {
	return Store{Root: root}
}

// Session is an open log file.
type Session struct {
	Dir  string
	base string
	file *os.File
	enc  *json.Encoder
}

// Create makes the session directory, writes meta.json and opens events.jsonl.
func (s Store) Create(sess core.Session) (*Session, error) {
	dir := filepath.Join(s.Root, sess.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create session dir: %w", err)
	}
	meta, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), append(meta, '\n'), 0o644); err != nil {
		return nil, fmt.Errorf("write session meta: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "events.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open event log: %w", err)
	}
	return &Session{Dir: dir, base: filepath.Base(dir), file: f, enc: json.NewEncoder(f)}, nil
}

// Append writes one event as a single line.
func (s *Session) Append(ev core.Event) error {
	if s == nil || s.enc == nil {
		return nil
	}
	return s.enc.Encode(ev)
}

func (s *Session) Close() error {
	if s == nil || s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

// List returns session ids, newest first by directory name.
func (s Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.Root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].IsDir() {
			out = append(out, entries[i].Name())
		}
	}
	return out, nil
}
