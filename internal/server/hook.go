package server

import (
	"encoding/json"
	"mime"
	"net/http"
	"path/filepath"
)

const maxBody = 4 << 20 // 4 MiB

// hookInput holds the fields we use from the Claude Code hook JSON.
type hookInput struct {
	Event     string `json:"hook_event_name"`
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Title     string `json:"session_title"` // set by /rename
	Prompt    string `json:"prompt"`
	Reply     string `json:"last_assistant_message"`
}

// hook receives events from Claude Code.
// An empty response adds nothing to Claude's context.
func (h *handler) hook(w http.ResponseWriter, r *http.Request) {
	// Other websites cannot send this content type without a CORS preflight.
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if contentType != "application/json" {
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
		err = h.store.AddPrompt(in.SessionID, name, in.Title, in.Prompt)
	case in.Event == "Stop" && in.Reply != "":
		err = h.store.AddReply(in.SessionID, name, in.Reply)
	}

	done(w, err)
}
