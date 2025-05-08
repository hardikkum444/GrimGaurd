package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/handlers"
	"github.com/hardikkum444/GrimGaurd/config"
	"github.com/hardikkum444/GrimGaurd/models"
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
	db, err := models.ConnectDb()
	if err != nil {
		utils.LogError(a.TermLogger, a.FileLogger, "Error connecting to DB", err)
		os.Exit(1)
	}

	sqlDB, err := db.DB()
	if err != nil {
		utils.LogError(a.TermLogger, a.FileLogger, "Error accessing the database object", err)
		os.Exit(1)
	}

	if err := sqlDB.Ping(); err != nil {
		utils.LogError(a.TermLogger, a.FileLogger, "Error pinging the database", err)
		os.Exit(1)
	}

	fmt.Println(utils.Green + "Successfully connected to DB!" + utils.Reset)
	utils.LogInfo(a.TermLogger, a.FileLogger, "Successfully connected to DB!")

	r := routes.SetupRoutes()

	sc := config.NewServerConfig()

	s := &http.Server{
		Addr: sc.PublicHost + ":" + sc.Port,
		Handler: handlers.CORS(
			handlers.AllowedOrigins([]string{"*"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		)(r),
	}

	go func() {
		utils.LogInfoWithContext(a.TermLogger, a.FileLogger, "Starting GrimGaurd on",
			"Host", sc.PublicHost,
			"Port", sc.Port)
		if err = s.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()

	sigChan := make(chan os.Signal)
	signal.Notify(sigChan, os.Interrupt)
	signal.Notify(sigChan, os.Kill)

	sig := <-sigChan

	utils.LogWarn(a.TermLogger, a.FileLogger, "recieved terminate signal, server graceful shutdown", "signal", sig)

	tc, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	utils.LogInfo(a.TermLogger, a.FileLogger, "shutting server gracefully")
	err = s.Shutdown(tc)
	if err != nil {
		utils.LogError(a.TermLogger, a.FileLogger, "shutting server forcefully", err)
	}
}
