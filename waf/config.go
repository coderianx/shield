package waf

// Config controls which WAF checks are active.
type Config struct {
	// XSS enables cross-site scripting detection on incoming requests.
	XSS bool

	// SQLI enables SQL injection detection on incoming requests.
	SQLI bool
}
