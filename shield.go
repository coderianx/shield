// Package shield provides a lightweight reverse proxy with a
// pluggable middleware pipeline. Useful for layering observability,
// security checks, or request filtering in front of any HTTP upstream.
package shield

import (
	"net/http"

	"github.com/coderianx/shield/logger"
	"github.com/coderianx/shield/proxy"
)

// Shield ties together the config, the reverse proxy, and the
// registered middleware chain into a single http.Handler.
type Shield struct {
	cfg Config

	proxy http.Handler

	middlewares []Middleware
}

// New builds a Shield from config. It creates the reverse proxy
// pointed at the upstream and, when logging is enabled, registers
// the logger middleware automatically.
func New(cfg Config) (*Shield, error) {

	p, err := proxy.New(cfg.Upstream)
	if err != nil {
		return nil, err
	}

	s := &Shield{
		cfg:   cfg,
		proxy: p,
	}

	if cfg.Logger.Enabled {
		s.Use(logger.New(cfg.Logger))
	}

	return s, nil
}

// Use appends a middleware to the pipeline. Middleware are executed
// in registration order — the first one added wraps the outermost layer.
func (s *Shield) Use(m Middleware) {
	s.middlewares = append(s.middlewares, m)
}

// handler composes the middleware chain into a single http.Handler.
// It walks the list backwards so each middleware wraps the next,
// forming an onion-like call stack.
func (s *Shield) handler() http.Handler {

	h := s.proxy

	for i := len(s.middlewares) - 1; i >= 0; i-- {

		m := s.middlewares[i]
		next := h

		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.ServeHTTP(w, r, next)
		})
	}

	return h
}
