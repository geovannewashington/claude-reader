// Claude Reader shows Claude Code replies in the browser.
package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	store, err := openStore(env("DATA_FILE", "data.json"))
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:    env("ADDR", "127.0.0.1:42069"),
		Handler: newHandler(store, env("STATIC_DIR", "static")),
		// No WriteTimeout: it would cut the long-lived event stream.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
