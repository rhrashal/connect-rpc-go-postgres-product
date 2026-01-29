package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	//pb "connectRpcWithGo/internal/pb"
	//"connectRpcWithGo/internal/pb/pbconnect"

	productconnect "connectRpcWithGo/internal/pb/pbconnect" // ← adjust if your go_package is different
	"connectRpcWithGo/internal/server"
	"connectRpcWithGo/internal/storage/postgres"
)

func main() {
	// PostgreSQL connection
	ctx := context.Background()
	dsn := "postgres://postgres:abcd@localhost:5432/productdb?sslmode=disable"
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	// Create table (for demo; use migrations in production)
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS products (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			expiry_date TIMESTAMPTZ,
			price DOUBLE PRECISION,
			image TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// Set up Connect RPC server
	repo := postgres.NewProductRepository(pool)
	productServer := server.NewProductServer(repo)

	mux := http.NewServeMux()
	path, handler := productconnect.NewProductServiceHandler(productServer)
	mux.Handle(path, handler)

	// Serve with h2c for HTTP/2 without TLS
	fmt.Println("Connect RPC server listening on :8080")
	err = http.ListenAndServe(":8080", h2c.NewHandler(mux, &http2.Server{}))
	if err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
