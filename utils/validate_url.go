package utils

import (
	"net/url"
	"strings"
)

func IsValidURL(u string) bool {
	if strings.TrimSpace(u) == "" {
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
