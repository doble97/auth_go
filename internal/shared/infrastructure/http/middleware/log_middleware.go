package sharedmiddleware

import (
	"net/http"
	"time"

	sharedlogger "github.com/doble97/auth_go/internal/shared/platform/logger"
)

func LoggerMiddleware(l *sharedlogger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Pasamos al siguiente handler
			next.ServeHTTP(w, r)

			// Al terminar, logueamos
			l.Printf(
				"Method: %s | Path: %s | Duration: %v",
				r.Method,
				r.URL.Path,
				time.Since(start),
			)
		})
	}
}
