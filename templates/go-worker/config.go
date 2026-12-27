package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// stringKeys maps each plain-string TPT_LOG_* variable to the tpt-log.toml key it
// sets. The backend is handled separately because it has a default. The engine
// rejects unknown keys, so a typo here fails at start-up instead of being
// silently ignored.
var stringKeys = []struct{ env, key string }{
	{"TPT_LOG_ENDPOINT", "endpoint"},
	{"TPT_LOG_API_KEY", "api_key"},
	{"TPT_LOG_SERVICE", "service"},
	{"TPT_LOG_MIN_LEVEL", "min_level"},
	{"TPT_LOG_FILE_PATH", "file_path"},
	{"TPT_LOG_WAL_DIR", "wal_dir"},
}

// tomlFromEnv builds a tpt-log.toml document from TPT_LOG_* variables. The
// batch worker's defaults are a console backend and a short shutdown budget, so
// a run that is not configured still prints its logs and exits promptly.
func tomlFromEnv(getenv func(string) string) (string, error) {
	var b strings.Builder
	set := func(key, value string) {
		// JSON strings are valid TOML basic strings for every character we accept.
		quoted, _ := json.Marshal(value)
		fmt.Fprintf(&b, "%s = %s\n", key, quoted)
	}

	backend := getenv("TPT_LOG_BACKEND")
	if backend == "" {
		backend = "console"
	}
	set("backend", backend)

	for _, kv := range stringKeys {
		if v := getenv(kv.env); v != "" {
			set(kv.key, v)
		}
	}

	// Booleans and integers are written unquoted.
	if v := getenv("TPT_LOG_WAL_ENABLED"); v != "" {
		on, err := strconv.ParseBool(v)
		if err != nil {
			return "", fmt.Errorf("TPT_LOG_WAL_ENABLED: %w", err)
		}
		fmt.Fprintf(&b, "wal_enabled = %t\n", on)
	}
	timeout := "5000"
	if v := getenv("TPT_LOG_SHUTDOWN_TIMEOUT_MS"); v != "" {
		if _, err := strconv.ParseUint(v, 10, 64); err != nil {
			return "", fmt.Errorf("TPT_LOG_SHUTDOWN_TIMEOUT_MS: %w", err)
		}
		timeout = v
	}
	fmt.Fprintf(&b, "shutdown_timeout_ms = %s\n", timeout)
	return b.String(), nil
}
