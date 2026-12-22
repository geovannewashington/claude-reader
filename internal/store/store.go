// Package store keeps sessions and replies, and saves them to a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Old entries are dropped so the data file cannot grow forever.
const (
	maxSessions = 50
	maxReplies  = 200
)

// Reply is one prompt and the answer to it.
type Reply struct {
	ID     int       `json:"id"`
	Time   time.Time `json:"time"`
	Prompt string    `json:"prompt"`
	Text   string    `json:"text"`           // Markdown, as received
	HTML   string    `json:"html,omitempty"` // filled only in API responses
}

// Session is one Claude Code conversation.
type Session struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Pending string  `json:"pending,omitempty"` // prompt waiting for its reply
	Replies []Reply `json:"replies"`
}

// Store keeps everything in memory and saves it to one file.
// The mutex protects it, because each HTTP request runs in its own goroutine.
type Store struct {
	mu       sync.Mutex
	path     string
	watchers map[chan struct{}]bool
	data     data
}

// data is the content of the JSON file.
type data struct {
	NextID   int        `json:"nextId"`
	Sessions []*Session `json:"sessions"` // most recent first
}

// Open loads the file at path. A missing file gives an empty store.
func Open(path string) (*Store, error) {
	s := &Store{
		path:     path,
		watchers: map[chan struct{}]bool{},
	}

	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}

	return s, json.Unmarshal(content, &s.data)
}

// AddPrompt remembers a prompt until its reply arrives.
// A non-empty title renames the session.
func (s *Store) AddPrompt(sessionID, name, title, prompt string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := s.touch(sessionID, name)
	session.Pending = prompt

	if title != "" {
		session.Name = title
	}

	return s.save()
}

// AddReply stores a reply together with the pending prompt.
func (s *Store) AddReply(sessionID, name, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := s.touch(sessionID, name)
	s.data.NextID++

	session.Replies = append(session.Replies, Reply{
		ID:     s.data.NextID,
		Time:   time.Now(),
		Prompt: session.Pending,
		Text:   text,
	})
	session.Pending = ""

	if extra := len(session.Replies) - maxReplies; extra > 0 {
		session.Replies = session.Replies[extra:]
	}

	return s.save()
}

// DeleteSession removes a session and all its replies.
func (s *Store) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.Sessions = slices.DeleteFunc(s.data.Sessions, func(x *Session) bool {
		return x.ID == sessionID
	})

	return s.save()
}

// DeleteReply removes one reply from a session.
func (s *Store) DeleteReply(sessionID string, replyID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(sessionID)
	if i < 0 {
		return nil
	}

	session := s.data.Sessions[i]
	session.Replies = slices.DeleteFunc(session.Replies, func(r Reply) bool {
		return r.ID == replyID
	})

	return s.save()
}

// Snapshot returns a copy, so the caller can use it without holding the lock.
func (s *Store) Snapshot() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessions := []Session{}
	for _, session := range s.data.Sessions {
		clone := *session
		clone.Replies = append([]Reply{}, session.Replies...)
		sessions = append(sessions, clone)
	}

	return sessions
}

// Watch returns a channel that gets a signal after every change.
// The caller must call stop when it is done.
func (s *Store) Watch() (changes <-chan struct{}, stop func()) {
	ch := make(chan struct{}, 1)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.watchers[ch] = true

	return ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.watchers, ch)
	}
}

// find returns the index of a session, or -1. The caller must hold the lock.
func (s *Store) find(sessionID string) int {
	return slices.IndexFunc(s.data.Sessions, func(x *Session) bool {
		return x.ID == sessionID
	})
}

// touch returns the session, creating it if needed, and moves it to the top.
// The caller must hold the lock.
func (s *Store) touch(sessionID, name string) *Session {
	session := &Session{ID: sessionID, Name: name, Replies: []Reply{}}

	if i := s.find(sessionID); i >= 0 {
		session = s.data.Sessions[i]
		s.data.Sessions = slices.Delete(s.data.Sessions, i, i+1)
	}

	s.data.Sessions = slices.Insert(s.data.Sessions, 0, session)
	if len(s.data.Sessions) > maxSessions {
		s.data.Sessions = s.data.Sessions[:maxSessions]
	}

	return session
}

// notify signals every watcher without blocking. The caller must hold the lock.
func (s *Store) notify() {
	for ch := range s.watchers {
		select {
		case ch <- struct{}{}:
		default: // a signal is already waiting
		}
	}
}

// save writes a temporary file and renames it, so a crash cannot leave half a
// file. The caller must hold the lock.
func (s *Store) save() error {
	s.notify()

	content, err := json.Marshal(s.data)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), "data-*.tmp") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	_, writeErr := tmp.Write(content)

	// Sync before the rename, or a power loss could leave an empty file.
	syncErr := tmp.Sync()

	if err := errors.Join(writeErr, syncErr, tmp.Close()); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), s.path)
}
