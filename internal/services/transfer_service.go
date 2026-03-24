package services

import (
	"context"
	"errors"
	"math/rand"
	"soccer-manager/internal/db"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTransferNotActive     = errors.New("transfer is not active")
	ErrSelfPurchase          = errors.New("cannot buy your own player")
	ErrInsufficientFunds     = errors.New("insufficient funds")
	ErrTransferAlreadyExists = errors.New("player is already on the transfer list")
	ErrUnauthorized          = errors.New("unauthorized action")
)

type TransferService struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewTransferService(pool *pgxpool.Pool, queries *db.Queries) *TransferService {
	return &TransferService{
		pool:    pool,
		queries: queries,
	}
}

func (s *TransferService) ListActiveTransfers(ctx context.Context, limit, offset int32) ([]db.Transfer, error) {
	return s.queries.ListActiveTransfers(ctx, db.ListActiveTransfersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (s *TransferService) CreateTransfer(ctx context.Context, sellerTeamID, playerID, askingPrice int64) (*db.Transfer, error) {
	// Verify ownership
	player, err := s.queries.GetPlayerByID(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if player.TeamID != sellerTeamID {
		return nil, ErrUnauthorized
	}

	tr, err := s.queries.CreateTransfer(ctx, db.CreateTransferParams{
		PlayerID:    playerID,
		SellerID:    sellerTeamID,
		AskingPrice: askingPrice,
	})
	if err != nil {
		// Unique index constraint handling `idx_transfers_active_player`
		return nil, ErrTransferAlreadyExists
	}
	return &tr, nil
}

func (s *TransferService) BuyPlayer(ctx context.Context, transferID, buyerTeamID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// 1. Lock Transfer row
	transfer, err := qtx.GetTransferByIDForUpdate(ctx, transferID)
	if err != nil {
		return err
	}

	if transfer.Status != db.TransferStatusEnumActive {
		return ErrTransferNotActive
	}

	if transfer.SellerID == buyerTeamID {
		return ErrSelfPurchase
	}

	// 2. Lock Buyer and Seller Teams ordered by ID to prevent deadlocks
	var teamIDs []int64
	if buyerTeamID < transfer.SellerID {
		teamIDs = []int64{buyerTeamID, transfer.SellerID}
	} else {
		teamIDs = []int64{transfer.SellerID, buyerTeamID}
	}

	teams, err := qtx.GetTeamsForUpdate(ctx, teamIDs)
	if err != nil || len(teams) != 2 {
		return errors.New("failed to lock teams")
	}

	var buyer, seller db.Team
	for _, t := range teams {
		if t.ID == buyerTeamID {
			buyer = t
		}
		if t.ID == transfer.SellerID {
			seller = t
		}
	}

	// 3. Verify funds
	if buyer.Budget < transfer.AskingPrice {
		return ErrInsufficientFunds
	}

	// 4. Exchange funds
	// Seller gets money
	err = qtx.UpdateTeamBudget(ctx, db.UpdateTeamBudgetParams{
		ID:     seller.ID,
		Budget: transfer.AskingPrice, // Adding positive value
	})
	if err != nil {
		return err
	}

	// Buyer loses money
	err = qtx.UpdateTeamBudget(ctx, db.UpdateTeamBudgetParams{
		ID:     buyer.ID,
		Budget: -transfer.AskingPrice, // Negative to subtract
	})
	if err != nil {
		return err
	}

	// 5. Update Player logic
	player, err := qtx.GetPlayerByID(ctx, transfer.PlayerID)
	if err != nil {
		return err
	}

	// Calculate new value (+ 10 to + 100 percentage)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	percentage := 10 + r.Intn(91) // 10 to 100
	newValue := player.MarketValue + (player.MarketValue * int64(percentage) / 100)

	err = qtx.UpdatePlayerTeamAndValue(ctx, db.UpdatePlayerTeamAndValueParams{
		ID:          player.ID,
		TeamID:      buyer.ID,
		MarketValue: newValue,
	})
	if err != nil {
		return err
	}

	// 6. Complete Transfer
	err = qtx.CompleteTransfer(ctx, db.CompleteTransferParams{
		ID: transfer.ID,
		BuyerID: pgtype.Int8{
			Int64: buyer.ID,
			Valid: true,
		},
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *TransferService) CancelTransfer(ctx context.Context, transferID, teamID int64) error {
	return s.queries.CancelTransfer(ctx, db.CancelTransferParams{
		ID:       transferID,
		SellerID: teamID,
	})
}
