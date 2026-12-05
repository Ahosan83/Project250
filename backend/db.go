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
	runSchema()
}

func runSchema() {
	sqlBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		sqlBytes, err = os.ReadFile("backend/schema.sql")
	}
	if err != nil {
		log.Printf("warning: could not read schema.sql: %v", err)
		return
	}

	if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
		log.Fatalf("schema execution failed: %v", err)
	}
	log.Println("database schema verified/applied successfully!")
}
