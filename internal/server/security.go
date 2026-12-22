package server

import (
	"net"
	"net/http"
)

// secure adds the protections that apply to every request.
func secure(next http.Handler) http.Handler {
	// Blocks cross-origin POST and DELETE from other websites (CSRF).
	next = http.NewCrossOriginProtection().Handler(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Checking Host stops DNS rebinding: a website that points its own
		// domain name at 127.0.0.1.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "localhost" && host != "127.0.0.1") {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}

		headers := w.Header()

		// No external requests, so an image in a reply cannot leak data.
		headers.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("Referrer-Policy", "no-referrer")
		headers.Set("Cache-Control", "no-cache")

		next.ServeHTTP(w, r)
	})
}
