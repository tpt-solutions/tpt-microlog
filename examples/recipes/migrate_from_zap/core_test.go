package micrologzap

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type entry struct {
	Level    string         `json:"level"`
	Message  string         `json:"message"`
	Metadata map[string]any `json:"metadata"`
}

func TestExistingZapCallsBecomeStructuredEntries(t *testing.T) {
	out := filepath.Join(t.TempDir(), "zap.jsonl")
	l, err := microlog.NewFromTOML("backend = \"file\"\nfile_path = '" + out + "'\nwal_enabled = false\nbatch_size = 1\nmin_level = \"TRACE\"\nredact_keys = [\"password\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	logger := zap.New(NewCore(l, zap.DebugLevel), zap.AddCaller()).Named("billing")
	defer logger.Sync()

	logger.Info("order placed", zap.Int("order_id", 7), zap.String("password", "hunter2"))
	logger.With(zap.String("service", "api")).Warn("slow payment",
		zap.Duration("took", 1500*time.Millisecond), zap.Error(errors.New("upstream timeout")))
	logger.Debug("detail")
	logger.Sugar().Errorw("charge failed", "attempt", 3)
	logger.Error("with stack", zap.Stack("stack"))

	if err := logger.Sync(); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	byMsg := map[string]entry{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		byMsg[e.Message] = e
	}

	order := byMsg["order placed"]
	if order.Level != "INFO" || order.Metadata["order_id"] != float64(7) {
		t.Fatalf("order entry: %+v", order)
	}
	if order.Metadata["password"] != "[REDACTED]" {
		t.Fatalf("redaction did not apply to zap fields: %+v", order.Metadata)
	}
	if order.Metadata["logger"] != "billing" || order.Metadata["caller"] == nil {
		t.Fatalf("logger name / caller missing: %+v", order.Metadata)
	}
	slow := byMsg["slow payment"]
	if slow.Level != "WARN" || slow.Metadata["service"] != "api" || slow.Metadata["error"] != "upstream timeout" {
		t.Fatalf("slow entry: %+v", slow)
	}
	if byMsg["detail"].Level != "DEBUG" {
		t.Fatalf("debug level: %+v", byMsg["detail"])
	}
	if e := byMsg["charge failed"]; e.Level != "ERROR" || e.Metadata["attempt"] != float64(3) {
		t.Fatalf("sugared entry: %+v", e)
	}
	if byMsg["with stack"].Metadata["stack"] == nil {
		t.Fatalf("stack trace missing")
	}
}

func TestLevelsBelowTheCoreThresholdAreSkipped(t *testing.T) {
	core := NewCore(nil, zap.WarnLevel) // never writes: Enabled gates it
	if core.Enabled(zapcore.InfoLevel) || !core.Enabled(zapcore.ErrorLevel) {
		t.Fatal("Enabled must follow the level enabler")
	}
}
