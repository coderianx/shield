package xss

import (
	"net/http"
	"net/url"
	"strings"
)

func Detect(r *http.Request) bool {

	check := func(value string) bool {

		value, _ = url.QueryUnescape(value)
		value = strings.ToLower(value)

		for _, pattern := range Patterns {
			if strings.Contains(value, pattern) {
				return true
			}
		}

		return false
	}

	// Query Parametreleri
	for _, values := range r.URL.Query() {
		for _, value := range values {
			if check(value) {
				return true
			}
		}
	}

	return false
}
