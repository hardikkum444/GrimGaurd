package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

/*
 The Recovery middleware captures and logs the stack trace of unexpected errors
 before the server terminates.
*/

func Recovery(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				msg := "Caught panic: %v, stack trace: %s"
				log.Printf(msg, err, string(debug.Stack()))

				er := http.StatusInternalServerError
				http.Error(w, "Internal Server Error", er)
			}
		}()

		next(w, r)
	}
}
