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
	resp := post(t, ts, `{"name":"ann","message":"remove me"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add: status %d", resp.StatusCode)
	}
	var entry store.Entry
	if err := json.NewDecoder(resp.Body).Decode(&entry); err != nil {
		t.Fatal(err)
	}

	deleteEntry := func(id string) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodDelete, ts.URL+"/api/entries/"+id, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}

	if resp := deleteEntry("0"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("zero ID: status %d, want 400", resp.StatusCode)
	}
	if resp := deleteEntry("nope"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid ID: status %d, want 400", resp.StatusCode)
	}
	if resp := deleteEntry("999"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing ID: status %d, want 404", resp.StatusCode)
	} else {
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body["error"] == "" {
			t.Errorf("missing ID error body = %v, decode error = %v", body, err)
		}
	}
	if resp := deleteEntry("1"); resp.StatusCode != http.StatusNoContent {
		t.Errorf("existing ID: status %d, want 204", resp.StatusCode)
	}
	if resp := deleteEntry("1"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("deleted ID: status %d, want 404", resp.StatusCode)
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
	if len(got.Entries) != 0 {
		t.Errorf("entries after delete = %+v, want empty", got.Entries)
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
