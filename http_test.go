package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(store, "static")

	do := func(method, target, body string, header ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:42069"+target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		for i := 0; i+1 < len(header); i += 2 {
			if header[i] == "Host" {
				r.Host = header[i+1]
			} else {
				r.Header.Set(header[i], header[i+1])
			}
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	expect := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
		}
	}

	expect(do("POST", "/api/hook", `{"hook_event_name":"UserPromptSubmit","session_id":"a","cwd":"/x/app","prompt":"hi"}`), 204)
	expect(do("POST", "/api/hook", `{"hook_event_name":"Stop","session_id":"a","last_assistant_message":"**bold** <script>alert(1)</script> [x](javascript:alert(1))"}`), 204)

	got := do("GET", "/api/sessions", "").Body.String()
	if !strings.Contains(got, `"prompt":"hi"`) || !strings.Contains(got, `strong`) {
		t.Fatalf("missing prompt or markdown: %s", got)
	}
	html := store.Snapshot()[0].Replies[0]
	var out strings.Builder
	if err := markdown.Convert([]byte(html.Text), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script") || strings.Contains(out.String(), "javascript:") {
		t.Fatalf("unsafe HTML: %s", out.String())
	}

	// Attacks
	expect(do("GET", "/api/sessions", "", "Host", "evil.example:42069"), 403)
	expect(do("DELETE", "/api/sessions/a", "", "Sec-Fetch-Site", "cross-site"), 403)
	expect(do("POST", "/api/hook", `{}`, "Content-Type", "text/plain"), 415)
	expect(do("POST", "/api/hook", `not json`), 400)

	// Data survives a restart, then can be deleted
	reopened, err := openStore(path)
	if err != nil || len(reopened.Snapshot()) != 1 {
		t.Fatalf("reload failed: %v", err)
	}
	expect(do("DELETE", "/api/sessions/a/replies/1", ""), 204)
	if n := len(store.Snapshot()[0].Replies); n != 0 {
		t.Fatalf("%d replies left", n)
	}
	expect(do("DELETE", "/api/sessions/a", "", "Sec-Fetch-Site", "same-origin"), http.StatusNoContent)
	if n := len(store.Snapshot()); n != 0 {
		t.Fatalf("%d sessions left", n)
	}
}
