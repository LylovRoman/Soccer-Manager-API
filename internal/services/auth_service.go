package services

import (
	"context"
	"errors"
	"soccer-manager/internal/db"
	"soccer-manager/pkg/utils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthService struct {
	pool          *pgxpool.Pool
	queries       *db.Queries
	teamGenerator *TeamGenerator
	jwtSecret     string
}

func NewAuthService(pool *pgxpool.Pool, queries *db.Queries, secret string) *AuthService {
	return &AuthService{
		pool:          pool,
		queries:       queries,
		teamGenerator: NewTeamGenerator(),
		jwtSecret:     secret,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (string, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return "", err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	user, err := qtx.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
	})
	if err != nil {
		// Basic check for unique constraint violation in Postgres
		if err.Error() == "ERROR: duplicate key value violates unique constraint \"users_email_key\" (SQLSTATE 23505)" {
			return "", ErrUserAlreadyExists
		}
		// PGX doesn't always expose SQLSTATE easily without driver type assertion, so relying on generalized err pass for now
		return "", err
	}

	team, err := qtx.CreateTeam(ctx, db.CreateTeamParams{
		UserID:  user.ID,
		Name:    "FC " + email,
		Country: "Unknown",
		Budget:  5000000,
	})
	if err != nil {
		return "", err
	}

	players := s.teamGenerator.GeneratePlayers(team.ID)
	_, err = qtx.CreatePlayersBatch(ctx, players)
	if err != nil {
		return "", err
	}

	if err = tx.Commit(ctx); err != nil {
		return "", err
	}

	return utils.GenerateToken(user.ID, s.jwtSecret)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		return "", ErrInvalidCredentials
	}

	return utils.GenerateToken(user.ID, s.jwtSecret)
}
