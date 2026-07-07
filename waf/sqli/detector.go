// Package sqli provides basic SQL injection detection
// by scanning request parameters against a known pattern list.
package sqli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Detect scans query params, POST form data, and JSON bodies
// for SQL injection patterns. It returns true if any value
// matches a known attack signature.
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

	// URL query parameters (GET)
	for _, values := range r.URL.Query() {
		for _, value := range values {
			if check(value) {
				return true
			}
		}
	}

	// Form POST (application/x-www-form-urlencoded)
	if err := r.ParseForm(); err == nil {
		for _, values := range r.PostForm {
			for _, value := range values {
				if check(value) {
					return true
				}
			}
		}
	}

	// JSON body (application/json)
	body, err := io.ReadAll(r.Body)
	if err == nil {
		r.Body = io.NopCloser(bytes.NewReader(body))

		var data any
		if json.Unmarshal(body, &data) == nil {
			if scanJSON(data, check) {
				return true
			}
		}
	}

	return false
}

// scanJSON recursively walks parsed JSON values and runs check
// against every string it encounters.
func scanJSON(data any, check func(string) bool) bool {
	switch v := data.(type) {
	case string:
		return check(v)
	case map[string]any:
		for _, val := range v {
			if scanJSON(val, check) {
				return true
			}
		}
	case []any:
		for _, val := range v {
			if scanJSON(val, check) {
				return true
			}
		}
	}
	return false
}
