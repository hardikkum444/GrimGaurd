package routes

import (
	"github.com/gorilla/mux"
	"github.com/hardikkum444/GrimGaurd/controllers"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", controllers.CheckHealth)

	return r
}
