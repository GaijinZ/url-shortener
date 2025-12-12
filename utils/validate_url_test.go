package utils

import "testing"

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid https", "https://example.com", true},
		{"valid http with path", "http://example.com/path?x=1", true},
		{"valid with port", "http://example.com:8080", true},
		{"valid localhost", "http://localhost", true},
		{"valid ip", "https://127.0.0.1", true},
		{"missing scheme", "example.com", false},
		{"invalid scheme", "ftp://example.com", false},
		{"empty", "", false},
		{"spaces in host", "http://exa mple.com", false},
		{"leading/trailing spaces", " https://example.com ", false},
		{"no host", "http:///path", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidURL(tt.input)
			if got != tt.want {
				t.Fatalf("IsValidURL(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
