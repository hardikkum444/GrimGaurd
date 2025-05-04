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
	"github.com/hardikkum444/GrimGaurd/utils"
)

type App struct {
	TermLogger *slog.Logger
	FileLogger *slog.Logger
}

func NewApp() *App {
	file, err := os.OpenFile("GrimGaurd.json", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Panic("Error opening server logging file:", err)
	}

	l1 := slog.New(slog.NewTextHandler(os.Stdout, nil))
	l2 := slog.New(slog.NewJSONHandler(file, nil))

	return &App{
		TermLogger: l1,
		FileLogger: l2,
	}
}

func (a App) Start() {
	db, err := db.ConnectDb()
	if err != nil {
		a.TermLogger.Error("Error connecting to DB", "error", err)
		a.FileLogger.Error("Error connecting to DB", "error", err)
		os.Exit(1)
	}

	sqlDB, err := db.DB()
	if err != nil {
		a.TermLogger.Error("Error accessing the database object", "error", err)
		a.FileLogger.Error("Error accessing the database object", "error", err)
		os.Exit(1)
	}

	if err := sqlDB.Ping(); err != nil {
		a.TermLogger.Error("Error pinging the database", "error", err)
		a.FileLogger.Error("Error pinging the database", "error", err)
		os.Exit(1)
	}

	fmt.Println(utils.Green + "Successfully connected to DB!" + utils.Reset)
	a.TermLogger.Info("Successfully connected to DB!")
	a.FileLogger.Info("Successfully connected to DB!")

	r := routes.SetupRoutes()

	sc := config.NewServerConfig()

	s := &http.Server{
		Addr: sc.PublicHost + ":" + sc.Port,
		Handler: handlers.CORS(
			handlers.AllowedOrigins([]string{"*"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		)(r),
	}

	a.TermLogger.Info("Starting GrimGaurd on",
		"Host", sc.PublicHost,
		"Port", sc.Port,
	)

	a.FileLogger.Info("Starting GrimGaurd on",
		"Host", sc.PublicHost,
		"Port", sc.Port,
	)
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
