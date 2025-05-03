package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type ServerConfig struct {
	PublicHost string
	Port       string
}

func InitEnv() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("error loading env: ", err)
	}
}

func NewConfig() *ServerConfig {
	InitEnv()
	return &ServerConfig{
		PublicHost: GetEnv("PUBLICHOST", "localhost"),
		Port:       GetEnv("PORT", "8081"),
	}
}

func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
