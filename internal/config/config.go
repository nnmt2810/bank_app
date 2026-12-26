package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	ServerAddress string
}

func Load() (Config, error) {
	// The .env file is optional: real environments set variables directly.
	_ = godotenv.Load()

	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		ServerAddress: os.Getenv("SERVER_ADDRESS"),
	}
	if cfg.DatabaseURL == "" || cfg.ServerAddress == "" {
		return Config{}, errors.New("DATABASE_URL and SERVER_ADDRESS are required")
	}
	return cfg, nil
}