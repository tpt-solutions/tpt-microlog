package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Runs the whole worker against the native engine with the file backend, so
// the TOML it generates is checked by the real parser (unknown keys are errors).
func TestRunWorkerEndToEndFileBackend(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "app.jsonl")
	env := map[string]string{
		"TPT_LOG_BACKEND":     "file",
		"TPT_LOG_SERVICE":     "integration",
		"TPT_LOG_WAL_ENABLED": "false",
		"TPT_LOG_FILE_PATH":   out,
	}
	getenv := func(k string) string { return env[k] }

	var stderr bytes.Buffer
	in := strings.NewReader("invoice-1\nbad job!\n")
	if code := runWorker(in, &stderr, getenv); code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr: %s", code, stderr.String())
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	var failedJobs int
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry struct {
			Message  string `json:"message"`
			Metadata struct {
				JobID string `json:"job_id"`
			} `json:"metadata"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line is not JSON: %q: %v", line, err)
		}
		if entry.Message == "job failed" && entry.Metadata.JobID == "bad job!" {
			failedJobs++
		}
	}
	if failedJobs != 1 {
		t.Fatalf("expected one 'job failed' entry for the bad job, found %d in:\n%s", failedJobs, data)
	}
}

func TestRunWorkerRejectsBadConfig(t *testing.T) {
	var stderr bytes.Buffer
	code := runWorker(strings.NewReader(""), &stderr, func(k string) string {
		if k == "TPT_LOG_WAL_ENABLED" {
			return "maybe"
		}
		return ""
	})
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}
