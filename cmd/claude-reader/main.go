// Claude Reader shows Claude Code replies in the browser.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/geovannewashington/claude-reader/internal/server"
	"github.com/geovannewashington/claude-reader/internal/store"
)

func main() {
	replies, err := store.Open(env("DATA_FILE", "data.json"))
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:    env("ADDR", "127.0.0.1:42069"),
		Handler: server.New(replies, env("WEB_DIR", "web")),

		// No WriteTimeout: it would cut the long-lived event stream.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       time.Minute,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

// env returns the environment variable, or the fallback when it is empty.
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
