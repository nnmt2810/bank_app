package main

import (
	"context"
	"log"

	"bank/internal/api"
	"bank/internal/config"
	"bank/internal/token"
	"bank/internal/store"
	sqlc "bank/internal/db/sqlc"


	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()

		if err := api.NewRouter(pool, sqlc.New(pool), token.NewMaker(cfg.JWTSecret), store.New(pool)).Run(cfg.ServerAddress); err != nil {
		log.Fatalf("run server: %v", err)
	}
}