package logger

import "net/http"

// ResponseWriter wraps http.ResponseWriter to capture the status
// code and response size as the downstream handler writes back.
type ResponseWriter struct {
	http.ResponseWriter

	Status int
	Size   int
}

// NewResponseWriter creates a wrapper that defaults the status to 200 OK.
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{
		ResponseWriter: w,
		Status:         http.StatusOK,
	}
}

// WriteHeader intercepts the status code so we can record it.
func (w *ResponseWriter) WriteHeader(status int) {
	w.Status = status
	w.ResponseWriter.WriteHeader(status)
}

// Write passes through to the underlying writer and tallies bytes.
func (w *ResponseWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)

	w.Size += n

	return n, err
}
