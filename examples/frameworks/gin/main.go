// tpt-microlog with Gin: request-id + access-log middleware and panic recovery.
//
// Gin writes its own access log to stdout by default; here a middleware sends
// structured entries to tpt-microlog instead (through the slog handler), so
// request fields are queryable in your backend rather than parsed from text.
//
//	go run .    (needs the native library: see tpt-log-go/README.md)
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	microlog "github.com/tpt-solutions/tpt-microlog/tpt-log-go"
)

const loggerKey = "logger"

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Log returns the request-scoped logger set by Middleware.
func Log(c *gin.Context) *slog.Logger {
	if v, ok := c.Get(loggerKey); ok {
		return v.(*slog.Logger)
	}
	return slog.Default()
}

// Middleware assigns request ids, logs each request and logs recovered panics.
func Middleware(base *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			id = newID()
		}
		c.Header("X-Request-Id", id)
		logger := base.With("request_id", id)
		c.Set(loggerKey, logger)
		started := time.Now()

		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic in handler", "panic", fmt.Sprint(rec), "path", c.Request.URL.Path)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
			status := c.Writer.Status()
			level := slog.LevelInfo
			if status >= 500 {
				level = slog.LevelError
			}
			logger.Log(c.Request.Context(), level, "request",
				"method", c.Request.Method, "path", c.FullPath(), "status", status,
				"bytes", c.Writer.Size(), "ms", float64(time.Since(started).Microseconds())/1000)
		}()
		c.Next()
	}
}

// Engine builds the application (kept separate for tests).
func Engine(base *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New() // no default logger/recovery: ours replace them
	r.Use(Middleware(base))
	r.GET("/hello/:name", func(c *gin.Context) {
		Log(c).Info("greeting", "name", c.Param("name"))
		c.JSON(http.StatusOK, gin.H{"hello": c.Param("name")})
	})
	r.GET("/boom", func(c *gin.Context) { panic("something broke") })
	return r
}

func main() {
	l, err := microlog.New(microlog.Config{Backend: os.Getenv("TPT_LOG_BACKEND"), Service: "gin-demo"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger:", err)
		os.Exit(1)
	}
	defer l.Close()
	logger := slog.New(microlog.NewSlogHandler(l, nil))
	if err := Engine(logger).Run(":8080"); err != nil {
		logger.Error("server failed", "error", err.Error())
	}
}
