package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	ServerAddress string
	JWTSecret     string
	CookieSecure   bool
}

func Load() (Config, error) {
	// The .env file is optional: real environments set variables directly.
	_ = godotenv.Load()

	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		ServerAddress: os.Getenv("SERVER_ADDRESS"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		CookieSecure:  os.Getenv("COOKIE_SECURE") != "false",
	}
	if cfg.DatabaseURL == "" || cfg.ServerAddress == "" {
		return Config{}, errors.New("DATABASE_URL and SERVER_ADDRESS are required")
	}
	
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return cfg, nil
}