package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vadimzharov/agenthive-examples/guestbook/internal/store"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	page := fstest.MapFS{"index.html": {Data: []byte("<h1>Guestbook</h1>")}}
	srv := New(store.NewMemory(), page, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func post(t *testing.T, ts *httptest.Server, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(ts.URL+"/api/entries", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestAddAndList(t *testing.T) {
	ts := newTestServer(t)
	for _, m := range []string{"first", "second"} {
		if resp := post(t, ts, `{"name":"ann","message":"`+m+`"}`); resp.StatusCode != http.StatusCreated {
			t.Fatalf("add %s: status %d", m, resp.StatusCode)
		}
	}
	resp, err := http.Get(ts.URL + "/api/entries")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got struct{ Entries []store.Entry }
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 || got.Entries[0].Message != "second" || got.Entries[0].ID != 2 {
		t.Fatalf("entries = %+v, want newest first", got.Entries)
	}
}

func TestListLimitValidation(t *testing.T) {
	ts := newTestServer(t)
	for _, limit := range []string{"abc", "0", "-1", ""} {
		resp, err := http.Get(ts.URL + "/api/entries?limit=" + limit)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]string
		err = json.NewDecoder(resp.Body).Decode(&got)
		resp.Body.Close()
		if err != nil {
			t.Errorf("limit %q: decode error response: %v", limit, err)
			continue
		}
		if resp.StatusCode != http.StatusBadRequest || got["error"] == "" {
			t.Errorf("limit %q: status/body = %d/%v, want 400 with JSON error", limit, resp.StatusCode, got)
		}
	}
}

func TestListLimitClampsAt100(t *testing.T) {
	ts := newTestServer(t)
	for i := 0; i < 101; i++ {
		if resp := post(t, ts, `{"name":"ann","message":"entry"}`); resp.StatusCode != http.StatusCreated {
			t.Fatalf("add entry %d: status %d", i, resp.StatusCode)
		}
	}
	resp, err := http.Get(ts.URL + "/api/entries?limit=1000000")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got struct{ Entries []store.Entry }
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 100 {
		t.Fatalf("got %d entries, want limit clamped to 100", len(got.Entries))
	}
}

func TestAddValidation(t *testing.T) {
	ts := newTestServer(t)
	for _, body := range []string{`{`, `{"name":"ann"}`, `{"name":" ","message":"hi"}`} {
		if resp := post(t, ts, body); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("body %q: status %d, want 400", body, resp.StatusCode)
		}
	}
}

func TestHealthAndPage(t *testing.T) {
	ts := newTestServer(t)
	for _, path := range []string{"/healthz", "/readyz", "/"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", path, resp.StatusCode)
		}
	}
}
