package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hardikkum444/GrimGaurd/controllers"
	"github.com/hardikkum444/GrimGaurd/middleware"
)

var middlewares = []func(http.HandlerFunc) http.HandlerFunc{
	middleware.Recovery,
	middleware.LogRequests,
}

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	c := controllers.CheckHealth

	for _, m := range middlewares {
		c = m(c)
	}

	r.HandleFunc("/health", c)
	return r
}
