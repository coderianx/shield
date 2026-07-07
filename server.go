package shield

import "net/http"

// ListenAndServe starts the HTTP server on the configured address
// and serves requests through the assembled middleware chain.
func (s *Shield) ListenAndServe() error {
	return http.ListenAndServe(
		s.cfg.Listen,
		s.handler(),
	)
}