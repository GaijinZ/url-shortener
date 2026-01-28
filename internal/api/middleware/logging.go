package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// SecurityLogger logs security events with audit trail
type SecurityLogger struct {
	logger *log.Logger
}

// NewSecurityLogger creates a new security logger
func NewSecurityLogger(logger *log.Logger) *SecurityLogger {
	return &SecurityLogger{logger: logger}
}

// Middleware wraps the handler and logs security events
func (sl *SecurityLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status
		customWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Log request
		sl.logRequest(r)

		// Call next handler
		next.ServeHTTP(customWriter, r)

		// Log response
		duration := time.Since(start)
		sl.logResponse(r, customWriter.statusCode, duration)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// logRequest logs incoming request details
func (sl *SecurityLogger) logRequest(r *http.Request) {
	sl.logger.Printf(
		"[AUDIT] REQUEST | Method=%s | Path=%s | IP=%s | UserAgent=%s",
		r.Method,
		r.RequestURI,
		getClientIP(r),
		r.Header.Get("User-Agent"),
	)
}

// logResponse logs response and security events
func (sl *SecurityLogger) logResponse(r *http.Request, statusCode int, duration time.Duration) {
	level := "INFO"

	// Flag security-relevant status codes
	if statusCode == http.StatusForbidden {
		level = "SECURITY"
	} else if statusCode == http.StatusTooManyRequests {
		level = "SECURITY"
	} else if statusCode >= 400 {
		level = "WARN"
	}

	sl.logger.Printf(
		"[%s] RESPONSE | Method=%s | Path=%s | Status=%d | Duration=%dms | IP=%s",
		level,
		r.Method,
		r.RequestURI,
		statusCode,
		duration.Milliseconds(),
		getClientIP(r),
	)
}

// LogSecurityEvent logs a custom security event
func (sl *SecurityLogger) LogSecurityEvent(event string, details map[string]string) {
	msg := fmt.Sprintf("[SECURITY] %s |", event)
	for k, v := range details {
		msg += fmt.Sprintf(" %s=%s |", k, v)
	}

	sl.logger.Println(msg)
}
