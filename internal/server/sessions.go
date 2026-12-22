package server

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// goldmark's default is safe: it drops raw HTML and javascript: links (no XSS).
// Table alignment uses the align attribute, because the CSP blocks inline styles.
var markdown = goldmark.New(goldmark.WithExtensions(
	extension.Linkify,
	extension.Strikethrough,
	extension.TaskList,
	extension.NewTable(
		extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute),
	),
))

// listSessions returns every session, with the replies rendered as HTML.
func (h *handler) listSessions(w http.ResponseWriter, r *http.Request) {
	sessions := h.store.Snapshot()

	for _, session := range sessions {
		for i := range session.Replies {
			var html bytes.Buffer

			err := markdown.Convert([]byte(session.Replies[i].Text), &html)
			if err != nil {
				done(w, err)
				return
			}

			session.Replies[i].HTML = html.String()
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		log.Print(err)
	}
}

func (h *handler) deleteSession(w http.ResponseWriter, r *http.Request) {
	done(w, h.store.DeleteSession(r.PathValue("session")))
}

func (h *handler) deleteReply(w http.ResponseWriter, r *http.Request) {
	replyID, err := strconv.Atoi(r.PathValue("reply"))
	if err != nil {
		http.Error(w, "bad reply id", http.StatusBadRequest)
		return
	}

	done(w, h.store.DeleteReply(r.PathValue("session"), replyID))
}

// done answers a request that has no response body.
// Error details go to the log, not to the client.
func done(w http.ResponseWriter, err error) {
	if err != nil {
		log.Print(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
