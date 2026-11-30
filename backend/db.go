package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pool *pgxpool.Pool
	ctx  = context.Background()
)

func connectDB() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL is not set in .env or environment variables")
	}

	var err error
	pool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}

	if err = pool.Ping(ctx); err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	log.Println("connected to online postgresql database successfully!")
}
