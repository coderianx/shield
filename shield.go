package shield

import (
	"net/http"

	"github.com/coderianx/shield/logger"
	"github.com/coderianx/shield/proxy"
)

type Shield struct {
	cfg Config

	proxy http.Handler

	middlewares []Middleware
}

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

func (s *Shield) Use(m Middleware) {
	s.middlewares = append(s.middlewares, m)
}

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
