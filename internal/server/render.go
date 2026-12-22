package server

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
)

// render turns any Markdown text into HTML. Nothing is saved.
func (h *handler) render(w http.ResponseWriter, r *http.Request) {
	// Other websites cannot send this content type without a CORS preflight.
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if contentType != "text/markdown" {
		http.Error(w, "want text/markdown", http.StatusUnsupportedMediaType)
		return
	}

	text, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "document too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var html bytes.Buffer
	if err := markdown.Convert(text, &html); err != nil {
		done(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(html.Bytes())
}
