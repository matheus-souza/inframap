package httputil

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// RequestID middleware injects a UUIDv7 request ID into the context and response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(RequestIDHeader)
		if reqID == "" {
			u, err := uuid.NewV7()
			if err != nil {
				reqID = uuid.New().String()
			} else {
				reqID = u.String()
			}
		}

		w.Header().Set(RequestIDHeader, reqID)
		ctx := context.WithValue(r.Context(), RequestIDContextKey, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SecurityHeaders middleware applies RFC-008 strict security headers.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// MaxBodySize limits the size of incoming request bodies to prevent memory exhaustion.
const MaxBodySize = 1 << 20 // 1 MiB

// LimitBody middleware caps request body reads at MaxBodySize bytes.
func LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, MaxBodySize)
		next.ServeHTTP(w, r)
	})
}

// Recovery middleware handles panics and returns a 500 error envelope.
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if logger != nil {
						logger.Error("HTTP handler panic recovered",
							slog.Any("panic", rec),
							slog.String("request_id", sanitizeLogValue(GetRequestID(r))),
							slog.String("path", sanitizeLogValue(r.URL.Path)),
						)
					}
					WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected server error occurred", nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// sanitizeLogValue removes CR and LF from a request value before it is logged,
// so a client cannot forge log lines (go/log-injection).
func sanitizeLogValue(v string) string {
	v = strings.ReplaceAll(v, "\n", "")
	return strings.ReplaceAll(v, "\r", "")
}
