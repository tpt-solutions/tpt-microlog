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

func newLogger(t *testing.T) (*slog.Logger, *microlog.MicroLog, func() []entry) {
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
	return slog.New(microlog.NewSlogHandler(l, nil)), l, read
}

func find(entries []entry, msg string) *entry {
	for i := range entries {
		if entries[i].Message == msg {
			return &entries[i]
		}
	}
	return nil
}

func TestAccessLogAddsRequestIdAndSharesItWithHandlers(t *testing.T) {
	logger, _, read := newLogger(t)
	srv := httptest.NewServer(AccessLog(logger, Routes()))
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/hello/ada", nil)
	req.Header.Set("X-Request-Id", "req-5")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("X-Request-Id") != "req-5" {
		t.Fatalf("status %d, id %q", resp.StatusCode, resp.Header.Get("X-Request-Id"))
	}

	entries := read()
	greeting, access := find(entries, "greeting"), find(entries, "request")
	if greeting == nil || access == nil {
		t.Fatalf("missing entries: %+v", entries)
	}
	if greeting.Metadata["request_id"] != "req-5" || access.Metadata["request_id"] != "req-5" {
		t.Fatalf("request id not shared: %+v / %+v", greeting, access)
	}
	if access.Metadata["status"] != float64(200) || access.Metadata["path"] != "/hello/ada" {
		t.Fatalf("access line wrong: %+v", access)
	}
}

func TestPanicsAreLoggedAndAnswered(t *testing.T) {
	logger, _, read := newLogger(t)
	srv := httptest.NewServer(AccessLog(logger, Routes()))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/boom")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 500 {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
	entries := read()
	p := find(entries, "panic in handler")
	if p == nil || p.Level != "ERROR" || !strings.Contains(p.Metadata["panic"].(string), "something broke") {
		t.Fatalf("panic not logged: %+v", entries)
	}
	if a := find(entries, "request"); a == nil || a.Level != "ERROR" {
		t.Fatalf("a 500 access line should be ERROR: %+v", a)
	}
}
