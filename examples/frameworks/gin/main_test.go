package main

import (
	"bufio"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
)

type entry struct {
	Level    string         `json:"level"`
	Message  string         `json:"message"`
	Metadata map[string]any `json:"metadata"`
}

func harness(t *testing.T) (http.Handler, func() []entry) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.jsonl")
	l, err := microlog.NewFromTOML("backend = \"file\"\nfile_path = '" + out + "'\nwal_enabled = false\nbatch_size = 1\n")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	read := func() []entry {
		if err := l.Flush(); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var entries []entry
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var e entry
			if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
				t.Fatal(err)
			}
			entries = append(entries, e)
		}
		return entries
	}
	return Engine(slog.New(microlog.NewSlogHandler(l, nil))), read
}

func find(entries []entry, msg string) *entry {
	for i := range entries {
		if entries[i].Message == msg {
			return &entries[i]
		}
	}
	return nil
}

func TestRequestsAreLoggedWithTheRouteAndRequestId(t *testing.T) {
	h, read := harness(t)
	req := httptest.NewRequest("GET", "/hello/ada", nil)
	req.Header.Set("X-Request-Id", "req-8")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("X-Request-Id") != "req-8" {
		t.Fatalf("status %d, id %q", rec.Code, rec.Header().Get("X-Request-Id"))
	}
	entries := read()
	greeting, access := find(entries, "greeting"), find(entries, "request")
	if greeting == nil || access == nil {
		t.Fatalf("missing entries: %+v", entries)
	}
	if greeting.Metadata["request_id"] != "req-8" || access.Metadata["request_id"] != "req-8" {
		t.Fatalf("request id not shared: %+v / %+v", greeting, access)
	}
	if access.Metadata["path"] != "/hello/:name" || access.Metadata["status"] != float64(200) {
		t.Fatalf("access line should carry the route pattern: %+v", access)
	}
}

func TestPanicsAreLoggedAs500(t *testing.T) {
	h, read := harness(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != 500 {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	entries := read()
	p := find(entries, "panic in handler")
	if p == nil || p.Level != "ERROR" || !strings.Contains(p.Metadata["panic"].(string), "something broke") {
		t.Fatalf("panic not logged: %+v", entries)
	}
}
