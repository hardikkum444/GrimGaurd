package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/hardikkum444/GrimGaurd/routes"
)

type App struct {
	Port   string
	Logger *slog.Logger
}

func NewApp(Port string) *App {
	l := slog.New(slog.NewTextHandler(os.Stdout, nil))
	return &App{
		Port:   Port,
		Logger: l,
	}
}

func (a App) Start() {
	r := routes.SetupRoutes()

	s := &http.Server{
		Addr:    "localhost:" + a.Port,
		Handler: r,
	}

	a.Logger.Info("starting GrimGaurd on 8081")
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
