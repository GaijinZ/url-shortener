package utils

import (
	"net/url"
	"strings"

	"url-shortener/internal/api/config"
)

func IsValidURL(u string) bool {
	if strings.TrimSpace(u) == "" {
		return false
	}

	// Prevent ReDoS attacks by limiting URL length
	if len(u) > config.MaxURLLength {
		return false
	}

	parsed, err := url.ParseRequestURI(u)
	if err != nil {
		return false
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}

	if parsed.Host == "" {
		return false
	}

	host := parsed.Hostname()
	if host == "" {
		return false
	}

	if strings.Contains(host, " ") {
		return false
	}

	return true
}

// IsSafeRedirectURL returns true if the URL is allowed as a redirect target
// It rejects localhost and private/internal network addresses to prevent SSRF/open-redirect abuse
func IsSafeRedirectURL(u string) bool {
	if strings.TrimSpace(u) == "" {
		return false
	}

	parsed, err := url.ParseRequestURI(u)
	if err != nil {
		return false
	}

	host := parsed.Hostname()
	if host == "" {
		return false
	}

	if isRestrictedHost(host) {
		return false
	}

	return true
}

// isRestrictedHost prevents redirects to internal addresses
func isRestrictedHost(host string) bool {
	restrictedPatterns := []string{
		"localhost",
		"127.",
		"192.168.",
		"10.",
		"172.16.",
		"::1",
		"fc00:",
		"fe80:",
	}

	for _, pattern := range restrictedPatterns {
		if strings.HasPrefix(host, pattern) {
			return true
		}
	}

	return false
}
