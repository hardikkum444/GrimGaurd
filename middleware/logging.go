package middleware

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

/*
 The LogRequests middleware logs the request information to
 std output as well as the logging file
*/

func LogRequests(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		ep := r.URL.Path
		start := time.Now()

		file, err := os.OpenFile("GrimGaurd.json", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Panic("Error opening server logging file:", err)
		}
		defer file.Close()

		l1 := slog.New(slog.NewTextHandler(os.Stdout, nil))
		l2 := slog.New(slog.NewJSONHandler(file, nil))

		l1.Info("Received HTTP request",
			"Endpoint", ep,
			"Method", r.Method,
			"URL", r.URL.String(),
			"IP", ip,
		)

		l2.Info("Received HTTP request",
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

		l2.Info("Request processed",
			"endpoint", ep,
			"duration", duration,
			"status_code", http.StatusOK,
		)
	}
}
