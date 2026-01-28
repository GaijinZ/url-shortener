package config

// Security constants
const (
	// MaxURLLength prevents ReDoS attacks by limiting URL length
	// Most browsers support up to 2000 characters, limiting to 2048 for safety
	MaxURLLength = 2048

	// MaxShortPathLength limits short URL path component
	MaxShortPathLength = 128

	// RequestBodyMaxBytes limits request body size (10MB)
	RequestBodyMaxBytes = 10 * 1024 * 1024

	// RateLimitPerSecond limits requests per IP per second
	RateLimitPerSecond = 100
)
