package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiter implements a simple token bucket rate limiter per IP
type RateLimiter struct {
	mu       sync.RWMutex
	visitors map[string]*Visitor
	requests int // requests per window
	window   time.Duration
}

// Visitor tracks rate limit info per IP
type Visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewRateLimiter creates a new rate limiter
// requestsPerSecond: max requests per IP per second
func NewRateLimiter(requestsPerSecond int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
		requests: requestsPerSecond,
		window:   time.Second,
	}

	// Cleanup stale entries every 5 minutes
	go rl.cleanupVisitors()

	return rl
}

// getVisitor returns or creates a rate limiter for an IP
func (rl *RateLimiter) getVisitor(ip string) *Visitor {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]
	if !exists {
		// Using token bucket: allow `requests` tokens, refill at `requests` per second
		limiter := rate.NewLimiter(
			rate.Limit(float64(rl.requests)),
			rl.requests,
		)
		v = &Visitor{limiter, time.Now()}
		rl.visitors[ip] = v
	}

	v.lastSeen = time.Now()
	return v
}

// cleanupVisitors removes stale entries
func (rl *RateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastSeen) > 10*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// RateLimit is middleware that limits requests per IP
func (rl *RateLimiter) RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)
		v := rl.getVisitor(ip)

		if !v.limiter.Allow() {
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			w.Header().Set("Retry-After", "60")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For may contain a comma-separated list; take the first
		if i := strings.Index(xff, ","); i != -1 {
			xff = strings.TrimSpace(xff[:i])
		} else {
			xff = strings.TrimSpace(xff)
		}

		// If the entry contains host:port, split it
		if ip, _, err := net.SplitHostPort(xff); err == nil {
			return ip
		}
		return xff
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)

	return ip
}
