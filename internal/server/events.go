package server

import (
	"fmt"
	"net/http"
)

// events is a Server-Sent Events stream. It tells the page to reload its data.
func (h *handler) events(w http.ResponseWriter, r *http.Request) {
	changes, stop := h.store.Watch()
	defer stop()

	w.Header().Set("Content-Type", "text/event-stream")
	response := http.NewResponseController(w)

	for {
		// Sent on connect too, so a reconnecting page catches up.
		fmt.Fprint(w, "data: changed\n\n")
		if response.Flush() != nil {
			return
		}

		select {
		case <-changes:
		case <-r.Context().Done():
			return
		}
	}
}
