// Package waf implements a web application firewall as a shield
// middleware. It inspects incoming requests for common attack
// patterns and can block them before they reach the upstream.
package waf

import (
	"net/http"

	"github.com/coderianx/shield/waf/sqli"
	"github.com/coderianx/shield/waf/xss"
)

// WAF wraps request inspection logic into a shield Middleware.
type WAF struct {
	cfg Config
}

// New returns a WAF with the given configuration.
func New(cfg Config) *WAF {
	return &WAF{
		cfg: cfg,
	}
}

// Default returns a WAF with sensible defaults: XSS and SQL
// injection detection both enabled.
func Default() *WAF {
	return New(Config{
		XSS:  true,
		SQLI: true,
	})
}

// ServeHTTP checks the request against the enabled WAF rules.
// If a rule matches, it responds with 403 Forbidden and stops
// the chain. Otherwise it passes control to the next handler.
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

	if w.cfg.SQLI {
		if sqli.Detect(r) {
			http.Error(
				rw,
				"SQL Injection Detected",
				http.StatusForbidden,
			)
			return
		}
	}

	next.ServeHTTP(rw, r)
}
