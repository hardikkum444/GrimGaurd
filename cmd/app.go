package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/hardikkum444/GrimGaurd/config"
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

	sc := config.NewConfig()

	s := &http.Server{
		Addr:    sc.PublicHost + ":" + sc.Port,
		Handler: r,
	}

	a.Logger.Info("starting GrimGaurd on",
		"Host", sc.PublicHost,
		"Port", sc.Port,
	)
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
