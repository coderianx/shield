package logger

// Level represents the severity of a log entry.
type Level int

const (
	INFO Level = iota
	WARN
	ERROR
)
