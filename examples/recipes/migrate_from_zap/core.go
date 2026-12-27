// Package micrologzap is a recipe for migrating from uber/zap: a zapcore.Core
// that forwards entries to tpt-microlog, so existing `logger.Info(...)` calls
// keep working and gain batching, a WAL, redaction and the backend of your
// choice.
//
//	l, _ := microlog.NewFromTOML(`backend = "datadog"` + "\n" + `api_key = "..."`)
//	defer l.Close()
//
//	core := zapcore.NewTee(
//		zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), os.Stderr, zap.InfoLevel), // keep stderr
//		micrologzap.NewCore(l, zap.InfoLevel),                                                              // add tpt-microlog
//	)
//	logger := zap.New(core, zap.AddCaller())
//	logger.Info("order placed", zap.Int("order_id", 7))
package micrologzap

import (
	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
	"go.uber.org/zap/zapcore"
)

// Core implements zapcore.Core.
type Core struct {
	log    *microlog.MicroLog
	level  zapcore.LevelEnabler
	fields []zapcore.Field
}

// NewCore forwards entries at or above level to l. The MicroLog stays owned by
// the caller: Sync flushes it, it is never closed here.
func NewCore(l *microlog.MicroLog, level zapcore.LevelEnabler) *Core {
	return &Core{log: l, level: level}
}

// Enabled reports whether entries at level are handled.
func (c *Core) Enabled(level zapcore.Level) bool { return c.level.Enabled(level) }

// With returns a Core that always carries fields (logger.With(...)).
func (c *Core) With(fields []zapcore.Field) zapcore.Core {
	clone := *c
	clone.fields = append(append([]zapcore.Field(nil), c.fields...), fields...)
	return &clone
}

// Check registers the Core for entries it handles.
func (c *Core) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

// Write sends one entry. zap fields become metadata; the logger name, caller
// and stack trace are added when present.
func (c *Core) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	enc := zapcore.NewMapObjectEncoder()
	for _, f := range c.fields {
		f.AddTo(enc)
	}
	for _, f := range fields {
		f.AddTo(enc)
	}
	md := enc.Fields
	if ent.LoggerName != "" {
		md["logger"] = ent.LoggerName
	}
	if ent.Caller.Defined {
		md["caller"] = ent.Caller.TrimmedPath()
	}
	if ent.Stack != "" {
		md["stack"] = ent.Stack
	}
	switch ent.Level {
	case zapcore.DebugLevel:
		return c.log.Debug(ent.Message, md)
	case zapcore.InfoLevel:
		return c.log.Info(ent.Message, md)
	case zapcore.WarnLevel:
		return c.log.Warn(ent.Message, md)
	case zapcore.ErrorLevel, zapcore.DPanicLevel:
		return c.log.Error(ent.Message, md)
	default: // PanicLevel, FatalLevel
		return c.log.Fatal(ent.Message, md)
	}
}

// Sync flushes buffered entries (zap calls it on exit and via logger.Sync()).
func (c *Core) Sync() error { return c.log.Flush() }
