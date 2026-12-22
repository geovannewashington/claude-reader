// Package server is the HTTP layer: routes, handlers and protections.
package server

import (
	"net/http"

	"github.com/geovannewashington/claude-reader/internal/store"
)

type handler struct {
	store *store.Store
}

// New returns the whole application as one HTTP handler.
func New(s *store.Store, webDir string) http.Handler {
	h := &handler{store: s}
	mux := http.NewServeMux()

	mux.Handle("GET /", http.FileServer(http.Dir(webDir)))

	mux.HandleFunc("POST /api/hook", h.hook)
	mux.HandleFunc("POST /api/render", h.render)
	mux.HandleFunc("GET /api/events", h.events)
	mux.HandleFunc("GET /api/sessions", h.listSessions)
	mux.HandleFunc("DELETE /api/sessions/{session}", h.deleteSession)
	mux.HandleFunc("DELETE /api/sessions/{session}/replies/{reply}", h.deleteReply)

	return secure(mux)
}
