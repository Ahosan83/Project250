package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	pool *pgxpool.Pool
	ctx  = context.Background()
)

func connectDB() {
	// ahosan@123#% কে URL-encode করে ahosan%40123%23%25 লেখা হয়েছে
	defaultURI := "postgresql://postgres.dlwckzpyqeyhkgplbxqt:ahosan%40123%23%25@aws-0-ap-southeast-1.pooler.supabase.com:5432/postgres?sslmode=require"
	connStr := env("DATABASE_URL", defaultURI)

	var err error
	pool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}

	if err = pool.Ping(ctx); err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	log.Println("connected to supabase postgresql database successfully!")
}