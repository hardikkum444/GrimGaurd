package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/hardikkum444/GrimGaurd/config"
	"github.com/hardikkum444/GrimGaurd/db"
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
	db, err := db.ConnectDb()
	if err != nil {
		a.Logger.Error("Error connecting to DB", "error", err)
		os.Exit(1)
	}

	sqlDB, err := db.DB()
	if err != nil {
		a.Logger.Error("Error accessing the database object", "error", err)
		os.Exit(1)
	}

	if err := sqlDB.Ping(); err != nil {
		a.Logger.Error("Error pinging the database", "error", err)
		os.Exit(1)
	}

	fmt.Println("\033[32m" + "Successfully connected to DB!" + "\033[0m")

	r := routes.SetupRoutes()

	sc := config.NewServerConfig()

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
