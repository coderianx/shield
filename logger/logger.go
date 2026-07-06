package logger

import (
	"fmt"
	"net/http"
	"time"
)

type Logger struct {
	cfg Config
}

func New(cfg Config) *Logger {
	return &Logger{
		cfg: cfg,
	}
}

func Default() *Logger {
	return New(Config{
		Enabled: true,
	})
}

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
