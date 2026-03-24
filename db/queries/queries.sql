-- users
-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, created_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, created_at
FROM users
WHERE email = $1;

-- teams
-- name: CreateTeam :one
INSERT INTO teams (user_id, name, country, budget)
VALUES ($1, $2, $3, $4)
RETURNING id, user_id, name, country, budget, created_at;

-- name: GetTeamByUserID :one
SELECT id, user_id, name, country, budget, created_at
FROM teams
WHERE user_id = $1;

-- name: GetTeamsForUpdate :many
SELECT id, user_id, name, country, budget, created_at
FROM teams
WHERE id = ANY($1::bigint[])
ORDER BY id
FOR UPDATE;

-- name: UpdateTeam :one
UPDATE teams
SET name = $2, country = $3
WHERE id = $1
RETURNING id, user_id, name, country, budget, created_at;

-- name: UpdateTeamBudget :exec
UPDATE teams
SET budget = budget + $2
WHERE id = $1;

-- players
-- name: CreatePlayer :one
INSERT INTO players (team_id, first_name, last_name, country, age, position, market_value)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, team_id, first_name, last_name, country, age, position, market_value;

-- name: CreatePlayersBatch :copyfrom
INSERT INTO players (team_id, first_name, last_name, country, age, position, market_value)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetPlayerByID :one
SELECT id, team_id, first_name, last_name, country, age, position, market_value
FROM players
WHERE id = $1;

-- name: GetPlayersByTeamID :many
SELECT id, team_id, first_name, last_name, country, age, position, market_value
FROM players
WHERE team_id = $1;

-- name: UpdatePlayerInfo :one
UPDATE players
SET first_name = $2, last_name = $3, country = $4
WHERE id = $1 AND team_id = $5
RETURNING id, team_id, first_name, last_name, country, age, position, market_value;

-- name: UpdatePlayerTeamAndValue :exec
UPDATE players
SET team_id = $2, market_value = $3
WHERE id = $1;

-- transfers
-- name: CreateTransfer :one
INSERT INTO transfers (player_id, seller_id, asking_price)
VALUES ($1, $2, $3)
RETURNING id, player_id, seller_id, buyer_id, asking_price, status, created_at, closed_at;

-- name: GetTransferByID :one
SELECT id, player_id, seller_id, buyer_id, asking_price, status, created_at, closed_at
FROM transfers
WHERE id = $1;

-- name: GetTransferByIDForUpdate :one
SELECT id, player_id, seller_id, buyer_id, asking_price, status, created_at, closed_at
FROM transfers
WHERE id = $1 FOR UPDATE;

-- name: ListActiveTransfers :many
SELECT id, player_id, seller_id, buyer_id, asking_price, status, created_at, closed_at
FROM transfers
WHERE status = 'active'
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CancelTransfer :exec
UPDATE transfers
SET status = 'cancelled', closed_at = NOW()
WHERE id = $1 AND seller_id = $2 AND status = 'active';

-- name: CompleteTransfer :exec
UPDATE transfers
SET status = 'completed', closed_at = NOW(), buyer_id = $2
WHERE id = $1;
