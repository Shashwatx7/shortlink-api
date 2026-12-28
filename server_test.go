package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(s *Server, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.Routes().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestCreateAndFollow(t *testing.T) {
	s := &Server{store: NewStore()}
	w := do(s, "POST", "/links", `{"url":"https://go.dev/doc/"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: got %d", w.Code)
	}
	var out struct{ Code string }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	w = do(s, "GET", "/"+out.Code, "")
	if w.Code != http.StatusFound || w.Header().Get("Location") != "https://go.dev/doc/" {
		t.Errorf("follow: got %d to %q", w.Code, w.Header().Get("Location"))
	}
}

func TestRejectsBadInput(t *testing.T) {
	s := &Server{store: NewStore()}
	for _, body := range []string{``, `{}`, `{"url":"go.dev"}`, `{"url":"javascript:alert(1)"}`} {
		if w := do(s, "POST", "/links", body); w.Code != http.StatusBadRequest {
			t.Errorf("body %q: got %d, want 400", body, w.Code)
		}
	}
}

func TestProbes(t *testing.T) {
	s := &Server{store: NewStore()}
	if w := do(s, "GET", "/healthz", ""); w.Code != 200 {
		t.Errorf("healthz: got %d", w.Code)
	}
	if w := do(s, "GET", "/readyz", ""); w.Code != 503 {
		t.Errorf("readyz before start: got %d, want 503", w.Code)
	}
	s.ready.Store(true)
	if w := do(s, "GET", "/readyz", ""); w.Code != 200 {
		t.Errorf("readyz after start: got %d", w.Code)
	}
	if w := do(s, "GET", "/missing", ""); w.Code != 404 {
		t.Errorf("unknown code: got %d, want 404", w.Code)
	}
}
