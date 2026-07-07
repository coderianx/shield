package shield

import "net/http"

// Middleware is the pluggable unit of the request pipeline.
// Each middleware gets a chance to inspect or modify the request,
// and must call next.ServeHTTP to pass control down the chain.
type Middleware interface {
	ServeHTTP(http.ResponseWriter, *http.Request, http.Handler)
}
