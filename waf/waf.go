package waf

import (
	"net/http"

	"github.com/coderianx/shield/waf/xss"
)

type WAF struct {
	cfg Config
}

func New(cfg Config) *WAF {
	return &WAF{
		cfg: cfg,
	}
}

func Default() *WAF {
	return New(Config{
		XSS: true,
	})
}

func (w *WAF) ServeHTTP(
	rw http.ResponseWriter,
	r *http.Request,
	next http.Handler,
) {

	if w.cfg.XSS {
		if xss.Detect(r) {
			http.Error(
				rw,
				"XSS Detected",
				http.StatusForbidden,
			)
			return
		}
	}

	next.ServeHTTP(rw, r)
}
