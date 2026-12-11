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

func TestListLimitValidationAndBounds(t *testing.T) {
	ts := newTestServer(t)
	for i := 0; i < 105; i++ {
		resp := post(t, ts, `{"name":"ann","message":"entry"}`)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("add entry: status %d", resp.StatusCode)
		}
	}

	for _, limit := range []string{"abc", "0", "-1", ""} {
		resp, err := http.Get(ts.URL + "/api/entries?limit=" + limit)
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("limit %q: status %d, want 400", limit, resp.StatusCode)
		}
		var got map[string]string
		if err := json.Unmarshal(body, &got); err != nil || got["error"] == "" {
			t.Errorf("limit %q: body %q is not a JSON error", limit, body)
		}
	}

	for _, tc := range []struct {
		limit string
		want  int
	}{{"", 20}, {"3", 3}, {"1000000", 100}} {
		path := "/api/entries"
		if tc.limit != "" {
			path += "?limit=" + tc.limit
		}
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Entries []store.Entry `json:"entries"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&got)
		resp.Body.Close()
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		if resp.StatusCode != http.StatusOK || len(got.Entries) != tc.want {
			t.Errorf("limit %q: status %d, got %d entries, want %d", tc.limit, resp.StatusCode, len(got.Entries), tc.want)
		}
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
