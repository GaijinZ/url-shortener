# Security Implementation Guide

This document outlines the security features implemented in the URL Shortener project.

## Security Features Implemented

### 1. **Rate Limiting Middleware** 
**File:** `internal/api/middleware/ratelimit.go`
- Token bucket rate limiter per IP address
- Configurable requests per second (default: 100 req/s per IP)
- Automatic cleanup of stale visitor entries every 5 minutes
- Supports proxied requests (X-Forwarded-For, X-Real-IP headers)
- Returns `429 Too Many Requests` when limit exceeded

**How it works:**
```
Client makes request → Rate limiter checks IP → Allow/Deny → Response
```

### 2. **CSRF Protection Middleware**
**File:** `internal/api/middleware/csrf.go`
- Cross-Site Request Forgery token validation
- Tokens stored in secure HTTP-only cookies with SameSite=Strict
- Token verification required for POST, PUT, DELETE requests
- GET requests receive a new token in response header
- Returns `403 Forbidden` when token validation fails

**Implementation:**
- Secure cookies: `HttpOnly=true`, `SameSite=Strict`, `Secure=true` (HTTPS)
- Token generation: 32 bytes of random data, base64 encoded
- Token lifetime: 1 hour

### 3. **Security Event Logging**
**File:** `internal/api/middleware/logging.go`
- Comprehensive audit trail of all requests/responses
- Security-relevant events flagged as `[SECURITY]` level
- Logs include:
  - Method, path, status code
  - Client IP address
  - User-Agent
  - Request/response duration
  - Forbidden (403) and rate limit (429) events

**Log Format:**
```
[AUDIT] REQUEST | Method=POST | Path=/v1/urls | IP=192.168.1.1 | UserAgent=curl/7.68.0
[SECURITY] RESPONSE | Method=POST | Path=/v1/urls | Status=403 | Duration=5ms | IP=192.168.1.1
```

### 4. **URL Length Validation (ReDoS Prevention)**
**File:** `utils/validate_url.go`, `internal/api/config/constants.go`
- Maximum URL length: 2048 characters (prevents ReDoS attacks)
- Maximum short URL path: 128 characters
- Prevents algorithmic complexity attacks on URL parsing
- Rejects overly long paths in Add/Update/Delete operations

**Constants:**
```go
MaxURLLength = 2048
MaxShortPathLength = 128
```

### 5. **Request Timeout Configuration**
**File:** `internal/api/server/server.go`
- ReadTimeout: 15 seconds (max time to read request)
- WriteTimeout: 15 seconds (max time to write response)
- IdleTimeout: 60 seconds (max idle connection time)
- ReadHeaderTimeout: 5 seconds (max time to read headers)
- MaxHeaderBytes: 1MB (prevents header-based DoS)

**Timeline for request handling:**
```
Request arrives → ReadHeaderTimeout (5s) → ReadTimeout (15s) → WriteTimeout (15s)
```

### 6. **Request Body Size Limits**
**File:** `internal/api/handler/handler.go`
- Maximum request body: 10MB
- Protects against large payload DoS attacks
- Applied to POST (Add) and PUT (Update) operations
- Uses `http.MaxBytesReader()` for strict enforcement

### 7. **Open Redirect Prevention**
**File:** `utils/validate_url.go`
- Validates URLs before redirects
- Rejects requests to internal IPs/localhost:
  - Localhost: `127.x.x.x`, `::1`
  - Private networks: `192.168.x.x`, `10.x.x.x`, `172.16.x.x`
  - Link-local: `fe80:x`, IPv6 ULA: `fc00:x`
- Prevents SSRF and internal network scanning

### 8. **XSS Protection**
**File:** `internal/api/handler/handler.go`
- HTML output escaped using `template.HTMLEscapeString()`
- Prevents script injection in preview endpoint
- Applied to all user-controlled data in HTML responses
- UTF-8 charset specified in Content-Type header

## Security Configuration Constants

**File:** `internal/api/config/constants.go`

```go
const (
    MaxURLLength        = 2048              // Prevent ReDoS
    MaxShortPathLength  = 128               // Limit path size
    RequestBodyMaxBytes = 10 * 1024 * 1024  // 10MB limit
    RateLimitPerSecond  = 100               // Requests per IP/sec
)
```

## Middleware Application Order

Middleware is applied in this order (outermost to innermost):

1. **Rate Limiting** - First line of defense against DoS
2. **Security Logging** - Captures all requests for audit trail
3. **CSRF Protection** - Validates state-changing operations
4. **Handler** - Process the actual request

## Testing Security Features

### Rate Limiting
```bash
# Should succeed
curl -X POST http://localhost:9000/v1/urls -d '{"original":"https://example.com"}'

# Rapid requests will fail with 429
for i in {1..150}; do curl -X POST http://localhost:9000/v1/urls; done
```

### CSRF Protection
```bash
# Get CSRF token from response headers
curl -X GET http://localhost:9000/!xyz

# Use token in subsequent requests
curl -X POST http://localhost:9000/v1/urls \
  -H "X-CSRF-Token: <token>" \
  -H "Cookie: csrf-token=<token>" \
  -d '{"original":"https://example.com"}'
```

### URL Length Validation
```bash
# This should fail (URL > 2048 chars)
curl -X POST http://localhost:9000/v1/urls \
  -d "{\"original\":\"https://example.com/$(printf 'a%.0s' {1..2100})\"}"
```

### Request Body Size
```bash
# This should fail (payload > 10MB)
# Generate 11MB of data and POST it
dd if=/dev/zero bs=1M count=11 | curl -X POST \
  http://localhost:9000/v1/urls --data-binary @-
```

## Best Practices

### For Production
1. Set `secureCookie=true` for CSRF middleware (requires HTTPS)
2. Use a reverse proxy (nginx/Apache) for additional security
3. Enable HTTPS/TLS certificates
4. Monitor security logs for suspicious patterns
5. Rotate CSRF tokens regularly
6. Consider adding IP whitelisting for admin endpoints
7. Use a Web Application Firewall (WAF)

### For Development
1. Set `secureCookie=false` for CSRF in development
2. Review security logs regularly
3. Test rate limiting with load testing tools
4. Validate all edge cases with long/short URLs

## Vulnerability Prevention Summary

| Vulnerability | Prevention | Implementation |
|---|---|---|
| XSS | HTML escaping | `template.HTMLEscapeString()` |
| CSRF | Token validation | CSRF middleware |
| Open Redirect | URL validation | `isRestrictedHost()` check |
| DoS (Rate) | Rate limiting | Token bucket limiter |
| DoS (Body) | Size limits | `http.MaxBytesReader()` |
| DoS (ReDoS) | Length limits | URL length validation |
| DoS (Slow) | Request timeout | HTTP server timeouts |
| Information Disclosure | Security logging | Audit trail for monitoring |

## Future Security Enhancements

1. **WAF Integration** - Add ModSecurity or similar
2. **API Key Authentication** - Implement API key validation
3. **IP Whitelisting** - Add support for trusted IP lists
4. **Rate Limiting Improvements** - Add per-endpoint limits
5. **Database Encryption** - Encrypt sensitive data at rest
6. **Request Signing** - HMAC signing for API requests
7. **Metrics Collection** - Prometheus metrics for security events
8. **Distributed Rate Limiting** - Redis-based rate limiting for distributed systems
