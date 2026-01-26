// Package logging provides structured logging capabilities for HTTP requests and error handling.
package logging

import (
	"net/http"
	"time"

	"hh-rail/lib/logger"

	"github.com/go-chi/chi/v5/middleware"
)

// Middleware is an HTTP middleware that logs request details.
func Middleware(l logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r)

			// Log the request details
			l.With(
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration", time.Since(start),
				"request_id", middleware.GetReqID(r.Context()),
				"remote_addr", r.RemoteAddr,
			).Info("HTTP Request")
		})
	}
}
