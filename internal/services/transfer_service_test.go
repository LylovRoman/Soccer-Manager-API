package services_test

import (
	"context"
	"os"
	"soccer-manager/internal/db"
	"soccer-manager/internal/services"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// To run this test:
// DB_URL="postgres://user:pass@localhost:5432/soccermanager?sslmode=disable" go test -v ./internal/services
func TestTransferService_ConcurrentBuy(t *testing.T) {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		t.Skip("Skipping Transfer concurrency test because DB_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to DB: %v", err)
	}
	defer pool.Close()

	queries := db.New(pool)
	authService := services.NewAuthService(pool, queries, "test_secret_key")
	transferService := services.NewTransferService(pool, queries)

	// Clean DB
	_, _ = pool.Exec(ctx, "DELETE FROM users")

	// Create Seller
	_, err = authService.Register(ctx, "seller@example.com", "pass")
	if err != nil {
		t.Fatalf("Failed to register seller: %v", err)
	}
	sellerUser, _ := queries.GetUserByEmail(ctx, "seller@example.com")
	sellerTeam, _ := queries.GetTeamByUserID(ctx, sellerUser.ID)
	sellerPlayers, _ := queries.GetPlayersByTeamID(ctx, sellerTeam.ID)
	
	if len(sellerPlayers) == 0 {
		t.Fatalf("Expected seller to have players")	
	}
	playerToSell := sellerPlayers[0]

	// Create Transfer
	transfer, err := transferService.CreateTransfer(ctx, sellerTeam.ID, playerToSell.ID, 2000000)
	if err != nil {
		t.Fatalf("Failed to list player: %v", err)
	}

	// Create 10 Buyers attempting to buy exactly the same player concurrently
	var buyerTeamIDs []int64
	for i := 0; i < 10; i++ {
		email := "buyer" + string(rune(i+65)) + "@example.com"
		_, err := authService.Register(ctx, email, "pass")
		if err != nil {
			t.Fatalf("Failed to register buyer: %v", err)
		}
		buyerUser, _ := queries.GetUserByEmail(ctx, email)
		buyerTeam, _ := queries.GetTeamByUserID(ctx, buyerUser.ID)
		buyerTeamIDs = append(buyerTeamIDs, buyerTeam.ID)
	}

	var wg sync.WaitGroup
	results := make(chan error, 10)

	// Unleash concurrent buys
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(buyerID int64) {
			defer wg.Done()
			// Tiny random sleep to simulate network jitter and trigger race condition scenario
			time.Sleep(time.Duration(i*2) * time.Millisecond)
			err := transferService.BuyPlayer(context.Background(), transfer.ID, buyerID)
			results <- err
		}(buyerTeamIDs[i])
	}

	wg.Wait()
	close(results)

	successCount := 0
	for err := range results {
		if err == nil {
			successCount++
		}
	}

	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful purchase, got %d", successCount)
	}

	// Verify target owner changed properly
	buyerOfRecord, _ := queries.GetPlayerByID(ctx, playerToSell.ID)
	if buyerOfRecord.TeamID == sellerTeam.ID {
		t.Errorf("Expected player team ownership to change, but remained seller")
	}

	if buyerOfRecord.MarketValue <= playerToSell.MarketValue {
		t.Errorf("Expected player market value to increase by 10-100%%, was %d -> returned %d", playerToSell.MarketValue, buyerOfRecord.MarketValue)
	}
}
