package shield

import "net/http"

func (s *Shield) ListenAndServe() error {
	return http.ListenAndServe(
		s.cfg.Listen,
		s.handler(),
	)
}
