// Package proxy wraps Go's built-in httputil.ReverseProxy so that
// it can be used as the terminal handler in the shield middleware chain.
package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// Proxy forwards incoming requests to a single upstream backend.
type Proxy struct {
	handler *httputil.ReverseProxy
}

// New creates a reverse proxy that sends all traffic to the given
// upstream URL (e.g. "http://localhost:8080").
func New(upstream string) (*Proxy, error) {
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}

	return &Proxy{
		handler: httputil.NewSingleHostReverseProxy(u),
	}, nil
}

// ServeHTTP delegates to the standard library's reverse proxy.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.handler.ServeHTTP(w, r)
}
