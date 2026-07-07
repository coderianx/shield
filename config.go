package shield

import "github.com/coderianx/shield/logger"

// Config holds the top-level settings for the shield reverse proxy.
// You tell it where to listen and where to forward requests,
// plus optional sub-configs like the logger.
type Config struct {
	// Listen is the address the proxy server binds to (e.g. ":3000").
	Listen string

	// Upstream is the base URL of the backend service (e.g. "http://localhost:8080").
	Upstream string

	// Logger optionally enables request logging.
	Logger logger.Config
}
