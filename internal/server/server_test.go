package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geovannewashington/claude-reader/internal/store"
)

type testApp struct {
	t       *testing.T
	store   *store.Store
	handler http.Handler
	path    string
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()

	path := filepath.Join(t.TempDir(), "data.json")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}

	return &testApp{t: t, store: s, handler: New(s, t.TempDir()), path: path}
}

// request builds a valid local request. Tests change it to simulate attacks.
func request(method, target, body string) *http.Request {
	r := httptest.NewRequest(method, "http://127.0.0.1:42069"+target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")

	return r
}

// send runs the request and checks the status code.
func (a *testApp) send(r *http.Request, status int) string {
	a.t.Helper()

	w := httptest.NewRecorder()
	a.handler.ServeHTTP(w, r)

	if w.Code != status {
		a.t.Fatalf("%s %s: status %d, want %d", r.Method, r.URL.Path, w.Code, status)
	}

	return w.Body.String()
}

func (a *testApp) addReply(text string) {
	a.t.Helper()

	prompt := `{"hook_event_name":"UserPromptSubmit","session_id":"a","prompt":"hi"}`
	a.send(request("POST", "/api/hook", prompt), http.StatusNoContent)

	reply := `{"hook_event_name":"Stop","session_id":"a","last_assistant_message":"` + text + `"}`
	a.send(request("POST", "/api/hook", reply), http.StatusNoContent)
}

func TestReplyIsRenderedSafely(t *testing.T) {
	app := newTestApp(t)
	app.addReply("**bold** <script>alert(1)</script> [x](javascript:alert(1))")

	body := app.send(request("GET", "/api/sessions", ""), http.StatusOK)

	// The JSON encoder writes "<" as \u003c.
	for _, want := range []string{`"prompt":"hi"`, `\u003cstrong\u003ebold`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}

	// The raw Markdown is in "text", so only look at the rendered "html".
	_, html, _ := strings.Cut(body, `"html":`)
	for _, unwanted := range []string{`\u003cscript`, `javascript:`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("unsafe HTML: %s", html)
		}
	}
}

func TestTitleRenamesSession(t *testing.T) {
	app := newTestApp(t)
	app.addReply("hello")

	prompt := `{"hook_event_name":"UserPromptSubmit","session_id":"a","session_title":"new name"}`
	app.send(request("POST", "/api/hook", prompt), http.StatusNoContent)

	if got := app.store.Snapshot()[0].Name; got != "new name" {
		t.Fatalf("name %q, want %q", got, "new name")
	}
}

func TestRenderDocument(t *testing.T) {
	app := newTestApp(t)

	r := request("POST", "/api/render", "# Title\n\n<script>alert(1)</script>")
	r.Header.Set("Content-Type", "text/markdown")
	html := app.send(r, http.StatusOK)

	if !strings.Contains(html, "<h1>Title</h1>") || strings.Contains(html, "<script") {
		t.Fatalf("unexpected HTML: %s", html)
	}
	if got := len(app.store.Snapshot()); got != 0 {
		t.Fatalf("the document was saved")
	}

	large := request("POST", "/api/render", strings.Repeat("a", maxBody+1))
	large.Header.Set("Content-Type", "text/markdown")
	app.send(large, http.StatusRequestEntityTooLarge)
}

func TestAttacksAreRejected(t *testing.T) {
	app := newTestApp(t)

	rebinding := request("GET", "/api/sessions", "")
	rebinding.Host = "evil.example:42069"
	app.send(rebinding, http.StatusForbidden)

	csrf := request("DELETE", "/api/sessions/a", "")
	csrf.Header.Set("Sec-Fetch-Site", "cross-site")
	app.send(csrf, http.StatusForbidden)

	form := request("POST", "/api/hook", `{}`)
	form.Header.Set("Content-Type", "text/plain")
	app.send(form, http.StatusUnsupportedMediaType)

	app.send(request("POST", "/api/hook", "not json"), http.StatusBadRequest)
}

func TestDataSurvivesRestartAndCanBeDeleted(t *testing.T) {
	app := newTestApp(t)
	app.addReply("hello")

	reopened, err := store.Open(app.path)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reopened.Snapshot()); got != 1 {
		t.Fatalf("%d sessions after reload, want 1", got)
	}

	app.send(request("DELETE", "/api/sessions/a/replies/1", ""), http.StatusNoContent)
	if got := len(app.store.Snapshot()[0].Replies); got != 0 {
		t.Fatalf("%d replies left", got)
	}

	app.send(request("DELETE", "/api/sessions/a", ""), http.StatusNoContent)
	if got := len(app.store.Snapshot()); got != 0 {
		t.Fatalf("%d sessions left", got)
	}
}
