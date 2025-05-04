package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hardikkum444/GrimGaurd/controllers"
	"github.com/hardikkum444/GrimGaurd/middleware"
)

var middlewares = []func(http.HandlerFunc) http.HandlerFunc{
	middleware.Recovery,
	middleware.FilterIP,
	middleware.LogRequests,
}

func wrapHandler(c http.HandlerFunc) http.HandlerFunc {
	for _, m := range middlewares {
		c = m(c)
	}
	return c
}

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	healthController := wrapHandler(controllers.CheckHealth)

	r.HandleFunc("/health", healthController).Methods("GET")
	return r
}
