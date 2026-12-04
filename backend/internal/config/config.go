package config

import (
	"errors"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	AppEnv      string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	databaseUrl := os.Getenv("DATABASE_URL")
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}
	if databaseUrl == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if port == "" {
		port = "3000"
	}
	return Config{Port: port, DatabaseURL: databaseUrl, AppEnv: appEnv}, nil
}
