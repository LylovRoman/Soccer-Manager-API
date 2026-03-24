CREATE TYPE position_enum AS ENUM ('GK', 'DEF', 'MID', 'ATT');

CREATE TYPE transfer_status_enum AS ENUM ('active', 'completed', 'cancelled');

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE teams (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    country VARCHAR(255) NOT NULL,
    budget BIGINT NOT NULL DEFAULT 5000000,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE players (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    country VARCHAR(255) NOT NULL,
    age INT NOT NULL,
    position position_enum NOT NULL,
    market_value BIGINT NOT NULL DEFAULT 1000000
);

CREATE TABLE transfers (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    seller_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    buyer_id BIGINT REFERENCES teams(id) ON DELETE SET NULL,
    asking_price BIGINT NOT NULL,
    status transfer_status_enum NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    closed_at TIMESTAMP WITH TIME ZONE
);

CREATE UNIQUE INDEX idx_transfers_active_player ON transfers(player_id) WHERE status = 'active';
