package handlers

import (
	"net/http"
	"net/url"
)

// isLocalOrigin returns true for http(s)://localhost:* and http(s)://127.0.0.1:*
func isLocalOrigin(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// SecurityHeaders sets defensive HTTP response headers on every request.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// script-src 'unsafe-inline' required: all JS lives inline in the template.
		// style-src 'unsafe-inline' required: color picker uses inline styles.
		h.Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline'; "+
				"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; "+
				"font-src https://fonts.gstatic.com; "+
				"img-src 'self' data:; "+
				"connect-src 'self'; "+
				"frame-ancestors 'none'",
		)
		next.ServeHTTP(w, r)
	})
}

// CSRF rejects state-changing requests whose Origin or Referer is present and
// does not match a localhost origin. Absent headers are allowed — same-origin
// browser fetch requests may omit both on some configurations, and blocking them
// would break the frontend. The protection here covers the primary attack vector:
// a foreign site embedding a form or fetch that sends a forged Origin/Referer.
func CSRF(next http.Handler) http.Handler {
	safe := map[string]bool{
		http.MethodGet:     true,
		http.MethodHead:    true,
		http.MethodOptions: true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !safe[r.Method] {
			origin := r.Header.Get("Origin")
			referer := r.Header.Get("Referer")

			if origin != "" && !isLocalOrigin(origin) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			if origin == "" && referer != "" && !isLocalOrigin(referer) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// CORS sets permissive headers for localhost origins and handles preflight.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && isLocalOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Chain wraps h with middleware in order (first = outermost).
func Chain(h http.Handler, mw ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}
