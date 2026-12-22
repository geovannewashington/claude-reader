package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

const maxBody = 4 << 20 // 4 MiB

// goldmark's default is safe: it drops raw HTML and javascript: links (no XSS).
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

type hookInput struct {
	Event     string `json:"hook_event_name"`
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Prompt    string `json:"prompt"`
	Reply     string `json:"last_assistant_message"`
}

func newHandler(store *Store, static string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServer(http.Dir(static)))

	// Claude Code calls this. An empty response adds nothing to Claude's context.
	mux.HandleFunc("POST /api/hook", func(w http.ResponseWriter, r *http.Request) {
		// Other websites cannot send this content type without a CORS preflight.
		if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
			http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
			return
		}
		var in hookInput
		body := http.MaxBytesReader(w, r.Body, maxBody)
		if err := json.NewDecoder(body).Decode(&in); err != nil || in.SessionID == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		name := filepath.Base(in.Cwd)
		var err error
		switch {
		case in.Event == "UserPromptSubmit":
			err = store.AddPrompt(in.SessionID, name, in.Prompt)
		case in.Event == "Stop" && in.Reply != "":
			err = store.AddReply(in.SessionID, name, in.Reply)
		}
		reply(w, err)
	})

	mux.HandleFunc("GET /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		sessions := store.Snapshot()
		for _, s := range sessions {
			for i := range s.Replies {
				var buf bytes.Buffer
				if err := markdown.Convert([]byte(s.Replies[i].Text), &buf); err != nil {
					reply(w, err)
					return
				}
				s.Replies[i].HTML = buf.String()
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(sessions); err != nil {
			log.Print(err)
		}
	})

	mux.HandleFunc("DELETE /api/sessions/{session}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, store.Delete(r.PathValue("session"), 0))
	})
	mux.HandleFunc("DELETE /api/sessions/{session}/replies/{reply}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("reply"))
		if err != nil || id <= 0 {
			http.Error(w, "bad reply id", http.StatusBadRequest)
			return
		}
		reply(w, store.Delete(r.PathValue("session"), id))
	})

	// Server-Sent Events: tells the page to reload its data.
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		changes, stop := store.Watch()
		defer stop()
		w.Header().Set("Content-Type", "text/event-stream")
		rc := http.NewResponseController(w)
		for {
			// Sent on connect too, so a reconnecting page catches up.
			fmt.Fprint(w, "data: changed\n\n")
			if rc.Flush() != nil {
				return
			}
			select {
			case <-changes:
			case <-r.Context().Done():
				return
			}
		}
	})

	return secure(mux)
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		log.Print(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func secure(next http.Handler) http.Handler {
	// Blocks cross-origin POST and DELETE from other websites (CSRF).
	next = http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Checking Host stops DNS rebinding: a website that points its own name at 127.0.0.1.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "localhost" && host != "127.0.0.1") {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		h := w.Header()
		// No external requests, so an image in a reply cannot leak data.
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}
