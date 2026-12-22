package main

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
const maxSessions, maxReplies = 50, 200

type Reply struct {
	ID     int       `json:"id"`
	Time   time.Time `json:"time"`
	Prompt string    `json:"prompt"`
	Text   string    `json:"text"`           // Markdown, as received
	HTML   string    `json:"html,omitempty"` // filled only in API responses
}

type Session struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Pending string  `json:"pending,omitempty"` // prompt still waiting for its reply
	Replies []Reply `json:"replies"`
}

// Store keeps everything in memory and saves it to one JSON file.
// The mutex protects it, because each HTTP request runs in its own goroutine.
type Store struct {
	mu       sync.Mutex
	path     string
	NextID   int        `json:"nextId"`
	Sessions []*Session `json:"sessions"` // most recent first
	watchers map[chan struct{}]bool
}

func openStore(path string) (*Store, error) {
	s := &Store{path: path, watchers: map[chan struct{}]bool{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, s)
}

func (s *Store) find(id string) int {
	return slices.IndexFunc(s.Sessions, func(x *Session) bool { return x.ID == id })
}

// session returns the session, creating it if needed, and moves it to the top.
func (s *Store) session(id, name string) *Session {
	var sess *Session
	if i := s.find(id); i >= 0 {
		sess = s.Sessions[i]
		s.Sessions = slices.Delete(s.Sessions, i, i+1)
	} else {
		sess = &Session{ID: id, Name: name, Replies: []Reply{}}
	}
	s.Sessions = slices.Insert(s.Sessions, 0, sess)
	if len(s.Sessions) > maxSessions {
		s.Sessions = s.Sessions[:maxSessions]
	}
	return sess
}

func (s *Store) AddPrompt(id, name, prompt string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.session(id, name).Pending = prompt
	return s.save()
}

func (s *Store) AddReply(id, name, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := s.session(id, name)
	s.NextID++
	sess.Replies = append(sess.Replies, Reply{ID: s.NextID, Time: time.Now(), Prompt: sess.Pending, Text: text})
	sess.Pending = ""
	if extra := len(sess.Replies) - maxReplies; extra > 0 {
		sess.Replies = sess.Replies[extra:]
	}
	return s.save()
}

// Delete removes one reply, or the whole session when replyID is 0.
func (s *Store) Delete(sessionID string, replyID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(sessionID)
	if i < 0 {
		return nil
	}
	if replyID == 0 {
		s.Sessions = slices.Delete(s.Sessions, i, i+1)
	} else {
		sess := s.Sessions[i]
		sess.Replies = slices.DeleteFunc(sess.Replies, func(r Reply) bool { return r.ID == replyID })
	}
	return s.save()
}

// Snapshot returns a copy, so the caller can use it without holding the lock.
func (s *Store) Snapshot() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Session{}
	for _, sess := range s.Sessions {
		c := *sess
		c.Replies = append([]Reply{}, sess.Replies...)
		out = append(out, c)
	}
	return out
}

// Watch returns a channel that gets a signal after every change.
func (s *Store) Watch() (<-chan struct{}, func()) {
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

// save writes to a temporary file and renames it, so a crash cannot leave half a file.
// The caller must hold the lock.
func (s *Store) save() error {
	for ch := range s.watchers {
		select {
		case ch <- struct{}{}:
		default: // a signal is already waiting
		}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "data-*.tmp") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
