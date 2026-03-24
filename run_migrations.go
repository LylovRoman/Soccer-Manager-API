package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		fmt.Println("No DB_URL found")
		os.Exit(1)
	}

	b, err := os.ReadFile("db/migrations/000001_initial_schema.up.sql")
	if err != nil {
		fmt.Printf("Failed to read migration file: %v\n", err)
		os.Exit(1)
	}

	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	_, err = conn.Exec(context.Background(), string(b))
	if err != nil {
		fmt.Printf("Failed to execute migration: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Migrations executed successfully")
}
