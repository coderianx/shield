package shield

import "net/http"

type Middleware interface {
	ServeHTTP(http.ResponseWriter, *http.Request, http.Handler)
}
