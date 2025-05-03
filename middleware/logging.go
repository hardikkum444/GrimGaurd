package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

/*
 The LogRequests middleware logs the request information to
 std output
*/

func LogRequests(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		ep := r.URL.Path
		start := time.Now()

		l1 := slog.New(slog.NewTextHandler(os.Stdout, nil))

		l1.Info("Received HTTP request",
			"Endpoint", ep,
			"Method", r.Method,
			"URL", r.URL.String(),
			"IP", ip,
		)

		next(w, r)

		duration := time.Since(start)
		l1.Info("Request processed",
			"endpoint", ep,
			"duration", duration,
			"status_code", http.StatusOK,
		)
	}
}
