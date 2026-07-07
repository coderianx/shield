// Package logger implements a simple request-logging middleware
// for shield. It records status code, method, path, client address,
// response time, and body size for every request.
package logger

import (
	"fmt"
	"net/http"
	"time"
)

// Logger is a shield Middleware that logs HTTP request details.
type Logger struct {
	cfg Config
}

// New returns a Logger with the given config.
func New(cfg Config) *Logger {
	return &Logger{
		cfg: cfg,
	}
}

// Default returns a Logger with logging enabled.
func Default() *Logger {
	return New(Config{
		Enabled: true,
	})
}

// ServeHTTP captures response metadata and logs a line after the
// downstream handler has finished processing the request.
func (l *Logger) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
	next http.Handler,
) {

	if !l.cfg.Enabled {
		next.ServeHTTP(w, r)
		return
	}

	rw := NewResponseWriter(w)

	start := time.Now()

	next.ServeHTTP(rw, r)

	duration := time.Since(start)

	fmt.Printf(
		"[%d] %s %s %s %v %dB\n",
		rw.Status,
		r.Method,
		r.URL.Path,
		r.RemoteAddr,
		duration,
		rw.Size,
	)
}
