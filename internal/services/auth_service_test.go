package services_test

import (
	"context"
	"os"
	"soccer-manager/internal/db"
	"soccer-manager/internal/services"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// To run this test:
// DB_URL="postgres://user:pass@localhost:5432/soccermanager?sslmode=disable" go test -v ./internal/services
func TestAuthService_Integration(t *testing.T) {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		t.Skip("Skipping Auth integration test because DB_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to DB: %v", err)
	}
	defer pool.Close()

	queries := db.New(pool)
	authService := services.NewAuthService(pool, queries, "test_secret_key")

	email := "testuser@example.com"
	password := "securepassword123"

	// Cleanup before test
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = $1", email)

	// Test Registration
	token, err := authService.Register(ctx, email, password)
	if err != nil {
		t.Fatalf("Failed to register: %v", err)
	}
	if token == "" {
		t.Errorf("Expected token string to be not empty")
	}

	// Test Login
	loginToken, err := authService.Login(ctx, email, password)
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}
	if loginToken == "" {
		t.Errorf("Expected login token string to be not empty")
	}

	// Verify Team Generation
	user, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatalf("Failed to fetch user: %v", err)
	}

	team, err := queries.GetTeamByUserID(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to fetch team: %v", err)
	}

	players, err := queries.GetPlayersByTeamID(ctx, team.ID)
	if err != nil {
		t.Fatalf("Failed to fetch players: %v", err)
	}

	if len(players) != 20 {
		t.Errorf("Expected exactly 20 players generated, got %d", len(players))
	}
}
