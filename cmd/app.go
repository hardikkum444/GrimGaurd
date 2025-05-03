package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/hardikkum444/GrimGaurd/config"
	"github.com/hardikkum444/GrimGaurd/routes"
)

type App struct {
	Logger *slog.Logger
}

func NewApp() *App {
	l := slog.New(slog.NewTextHandler(os.Stdout, nil))
	return &App{
		Logger: l,
	}
}

func (a App) Start() {
	r := routes.SetupRoutes()

	sc := config.NewConfig()

	s := &http.Server{
		Addr: sc.PublicHost + ":" + sc.Port,
		Handler: handlers.CORS(
			handlers.AllowedOrigins([]string{"*"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		)(r),
	}

	a.Logger.Info("starting GrimGaurd on",
		"Host", sc.PublicHost,
		"Port", sc.Port,
	)
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
