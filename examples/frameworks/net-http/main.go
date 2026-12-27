// tpt-microlog with the standard library's net/http: an access-log middleware.
//
// The middleware gives each request an id (honoring an incoming X-Request-Id),
// logs one line when the handler returns (status, bytes, duration) and logs
// panics before turning them into a 500. Handlers get a request-scoped
// *slog.Logger from the context, so their lines carry the same request id.
//
//	go run .    (needs the native library: see tpt-log-go/README.md)
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
)

type ctxKey struct{}

// Logger returns the request-scoped logger installed by AccessLog.
func Logger(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// AccessLog wraps next with request ids, access logging and panic recovery.
func AccessLog(base *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = newID()
		}
		w.Header().Set("X-Request-Id", id)
		logger := base.With("request_id", id)
		sw := &statusWriter{ResponseWriter: w}
		started := time.Now()

		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic in handler", "panic", fmt.Sprint(rec), "path", r.URL.Path)
				if sw.status == 0 {
					http.Error(sw, "internal error", http.StatusInternalServerError)
				}
			}
			status := sw.status
			if status == 0 {
				status = http.StatusOK
			}
			level := slog.LevelInfo
			if status >= 500 {
				level = slog.LevelError
			}
			logger.Log(r.Context(), level, "request",
				"method", r.Method, "path", r.URL.Path, "status", status,
				"bytes", sw.bytes, "ms", float64(time.Since(started).Microseconds())/1000)
		}()

		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), ctxKey{}, logger)))
	})
}

// Routes is the application: kept separate so tests can mount it.
func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		Logger(r.Context()).Info("greeting", "name", name)
		fmt.Fprintf(w, "hello %s\n", name)
	})
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) {
		panic("something broke")
	})
	return mux
}

func main() {
	l, err := microlog.New(microlog.Config{Backend: os.Getenv("TPT_LOG_BACKEND"), Service: "nethttp-demo"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger:", err)
		os.Exit(1)
	}
	defer l.Close() // flush and free the native handle on the way out
	microlog.SetErrorHandler(func(kind, msg string) { fmt.Fprintf(os.Stderr, "[tpt-microlog:%s] %s\n", kind, msg) })

	logger := slog.New(microlog.NewSlogHandler(l, nil))
	srv := &http.Server{Addr: ":8080", Handler: AccessLog(logger, Routes())}

	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	logger.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		logger.Error("server failed", "error", err.Error())
	}
}
