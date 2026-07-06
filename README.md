# Go Shield

A lightweight Go reverse proxy library that forwards all incoming HTTP requests to a configurable backend.

```
Client          Shield          Backend
  │               │               │
  ├─── request ──►│               │
  │               ├─── forward ──►│
  │               │◄── response ─┤
  │◄── response ─┤               │
```

## Installation

```bash
go get github.com/coderianx/shield
```

## Quick Start

```go
package main

import (
	"log"

	"github.com/coderianx/shield"
)

func main() {
	s, err := shield.New(shield.Config{
		Listen:   ":3000",
		Upstream: "http://localhost:8080",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(s.ListenAndServe())
}
```

## Features

| Feature | Status |
|---------|--------|
| Reverse proxy | ✅ |
| Middleware chain | ✅ |
| XSS protection | ✅ |
| Configuration | ✅ |

## Project Structure

```
.
├── shield.go        # main library — middleware chain
├── server.go        # HTTP server
├── config.go        # Config struct
├── middleware.go    # Middleware interface
├── proxy/
│   └── proxy.go     # reverse proxy handler
├── waf/
│   ├── waf.go       # Web Application Firewall
│   ├── config.go    # WAF config
│   └── xss/         # XSS detection
└── examples/
    └── basic/       # example usage
```

## License

MIT
