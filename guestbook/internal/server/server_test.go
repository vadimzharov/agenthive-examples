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

func TestAddValidation(t *testing.T) {
	ts := newTestServer(t)
	for _, body := range []string{`{`, `{"name":"ann"}`, `{"name":" ","message":"hi"}`} {
		if resp := post(t, ts, body); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("body %q: status %d, want 400", body, resp.StatusCode)
		}
	}
}

func TestDeleteEntry(t *testing.T) {
	ts := newTestServer(t)
	added := post(t, ts, `{"name":"ann","message":"hello"}`)
	if added.StatusCode != http.StatusCreated {
		t.Fatalf("add status %d", added.StatusCode)
	}
	added.Body.Close()
	resp, err := http.NewRequest(http.MethodDelete, ts.URL+"/api/entries/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := http.DefaultClient.Do(resp)
	if err != nil {
		t.Fatal(err)
	}
	deleted.Body.Close()
	if deleted.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status %d, want 204", deleted.StatusCode)
	}
	missing, err := http.Get(ts.URL + "/api/entries")
	if err != nil {
		t.Fatal(err)
	}
	defer missing.Body.Close()
	var got struct{ Entries []store.Entry }
	if err := json.NewDecoder(missing.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 0 {
		t.Fatalf("entries after delete = %+v", got.Entries)
	}
}

func TestDeleteEntryErrors(t *testing.T) {
	ts := newTestServer(t)
	for _, tc := range []struct {
		path string
		want int
	}{
		{"not-an-id", http.StatusBadRequest}, {"0", http.StatusBadRequest}, {"-1", http.StatusBadRequest}, {"9223372036854775808", http.StatusBadRequest}, {"99", http.StatusNotFound},
	} {
		req, err := http.NewRequest(http.MethodDelete, ts.URL+"/api/entries/"+tc.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Errorf("%s response not JSON: %v", tc.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("DELETE %s status %d, want %d", tc.path, resp.StatusCode, tc.want)
		}
		if body["error"] == "" {
			t.Errorf("DELETE %s missing JSON error", tc.path)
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
