package main

import (
	"bufio"
	"io"
	"regexp"
	"strings"

	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
)

// Logger is the part of *microlog.MicroLog the worker uses. Tests substitute a
// fake; production passes the real logger.
type Logger interface {
	Info(message string, md map[string]any) error
	Error(message string, md map[string]any) error
}

// jobID is an example validation rule: letters, digits, '-' and '_'.
var jobID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// processJob handles one job line. It returns true on success, false on failure.
// Every log call carries the job's job_id and request_id.
func processJob(log Logger, job string, requestID string) bool {
	jobID := strings.TrimSpace(job)
	md := map[string]any{"job_id": jobID, "request_id": requestID}
	// A logging error must never fail the job, so the returned error is ignored.
	_ = log.Info("job started", md)
	if err := doWork(jobID); err != nil {
		errMD := map[string]any{"job_id": jobID, "request_id": requestID, "error": err.Error()}
		_ = log.Error("job failed", errMD)
		return false
	}
	_ = log.Info("job finished", md)
	return true
}

// doWork is where your work goes. Return an error to mark the job as failed.
func doWork(id string) error {
	if !jobID.MatchString(id) {
		return &invalidJobError{id: id}
	}
	return nil
}

type invalidJobError struct{ id string }

func (e *invalidJobError) Error() string { return "invalid job id: " + e.id }

// Run processes every non-blank line of in and returns the number of failed
// jobs. It stops early only if reading the input fails.
func Run(log Logger, in io.Reader, newRequestID func() string) (failed int, err error) {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !processJob(log, line, newRequestID()) {
			failed++
		}
	}
	return failed, scanner.Err()
}

// Ensure the real logger satisfies Logger at compile time.
var _ Logger = (*microlog.MicroLog)(nil)
