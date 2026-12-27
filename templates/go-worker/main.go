// Entry point: read jobs from stdin, one per line, and exit with a status code.
//
//	cat jobs.txt | ./my-worker
//
// The logger is drained before the process exits, so a batch run never loses its
// last entries. Exit code 0 = all jobs succeeded, 1 = some failed, 2 = crashed.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
)

func main() {
	os.Exit(runWorker(os.Stdin, os.Stderr, os.Getenv))
}

func runWorker(in io.Reader, errw io.Writer, getenv func(string) string) (code int) {
	toml, err := tomlFromEnv(getenv)
	if err != nil {
		fmt.Fprintln(errw, "config:", err)
		return 2
	}
	lg, err := microlog.NewFromTOML(toml)
	if err != nil {
		fmt.Fprintln(errw, "tpt-microlog:", err)
		return 2
	}
	// Flush and drain, bounded by shutdown_timeout_ms, then free the native handle.
	defer func() {
		if err := lg.Shutdown(); err != nil {
			fmt.Fprintln(errw, "tpt-microlog shutdown:", err)
		}
		_ = lg.Close()
	}()

	failed, err := Run(lg, in, newRequestID)
	if err != nil {
		_ = lg.Error("worker crashed", map[string]any{"error": err.Error()})
		return 2
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func newRequestID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b[:])
}
