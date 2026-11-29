package main

import (
	"context"
	"log"
	"time"

	"finsense-api/internal/config"
	"finsense-api/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log.Println("==================================================")
	log.Println("  FinSense Database Migration Runner              ")
	log.Println("==================================================")

	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("[FATAL] Unable to parse DATABASE_URL: %v", err)
	}
	poolConfig.MaxConns = 2
	poolConfig.MinConns = 1

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("[FATAL] Unable to create database pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("[FATAL] Unable to reach PostgreSQL: %v", err)
	}

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("[FATAL] Database migration failed: %v", err)
	}

	log.Println("[DB MIGRATION] Completed successfully.")
}
