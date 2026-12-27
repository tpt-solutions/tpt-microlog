package main

import (
	"strings"
	"testing"
)

type fakeLog struct {
	infos  []string
	errors []string
}

func (f *fakeLog) Info(msg string, _ map[string]any) error {
	f.infos = append(f.infos, msg)
	return nil
}

func (f *fakeLog) Error(msg string, _ map[string]any) error {
	f.errors = append(f.errors, msg)
	return nil
}

func TestRunCountsFailuresAndSkipsBlankLines(t *testing.T) {
	log := &fakeLog{}
	in := strings.NewReader("invoice-1\n\n  \nbad job!\ninvoice-2\n")
	failed, err := Run(log, in, func() string { return "rid" })
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if failed != 1 {
		t.Fatalf("failed = %d, want 1", failed)
	}
	if len(log.errors) != 1 || log.errors[0] != "job failed" {
		t.Fatalf("errors = %v, want one 'job failed'", log.errors)
	}
	// Three jobs: the two valid ones log started + finished; the invalid one logs
	// only started (its failure is the error entry above).
	if len(log.infos) != 5 {
		t.Fatalf("infos = %v, want 5 entries", log.infos)
	}
}

func TestProcessJobTrimsWhitespace(t *testing.T) {
	log := &fakeLog{}
	if !processJob(log, "  invoice-9  ", "rid") {
		t.Fatal("trimmed valid id should succeed")
	}
}

func TestTomlFromEnvDefaults(t *testing.T) {
	toml, err := tomlFromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`backend = "console"`, "shutdown_timeout_ms = 5000"} {
		if !strings.Contains(toml, want) {
			t.Errorf("toml missing %q:\n%s", want, toml)
		}
	}
	if strings.Contains(toml, "api_key") {
		t.Errorf("unset secret must not appear in the document:\n%s", toml)
	}
}

func TestTomlFromEnvQuotesAndTypes(t *testing.T) {
	env := map[string]string{
		"TPT_LOG_BACKEND":             "file",
		"TPT_LOG_SERVICE":             `my "quoted" service`,
		"TPT_LOG_WAL_ENABLED":         "false",
		"TPT_LOG_SHUTDOWN_TIMEOUT_MS": "2500",
	}
	toml, err := tomlFromEnv(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`backend = "file"`,
		`service = "my \"quoted\" service"`,
		"wal_enabled = false",
		"shutdown_timeout_ms = 2500",
	} {
		if !strings.Contains(toml, want) {
			t.Errorf("toml missing %q:\n%s", want, toml)
		}
	}
}

func TestTomlFromEnvRejectsBadValues(t *testing.T) {
	if _, err := tomlFromEnv(func(k string) string {
		if k == "TPT_LOG_WAL_ENABLED" {
			return "maybe"
		}
		return ""
	}); err == nil {
		t.Error("expected error for non-boolean TPT_LOG_WAL_ENABLED")
	}
	if _, err := tomlFromEnv(func(k string) string {
		if k == "TPT_LOG_SHUTDOWN_TIMEOUT_MS" {
			return "-1"
		}
		return ""
	}); err == nil {
		t.Error("expected error for negative TPT_LOG_SHUTDOWN_TIMEOUT_MS")
	}
}
