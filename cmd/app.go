package main

import (
	"log"
	"net/http"

	"github.com/hardikkum444/GrimGaurd/routes"
)

type App struct {
	Port string
}

func NewApp(Port string) *App {
	return &App{
		Port: Port,
	}
}

func (a App) Start() {
	r := routes.SetupRoutes()

	s := &http.Server{
		Addr:    "localhost:" + a.Port,
		Handler: r,
	}

	log.Println("starting GrimGaurd on " + a.Port)
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
