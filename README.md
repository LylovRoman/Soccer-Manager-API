# Soccer Manager API

A backend API for a football management game, built with Go and PostgreSQL. Players can register, manage their own soccer teams, buy players, and engage in a transfer market.

## Features
- **User Authentication**: Register and login with JWT tokens.
- **Team Management**: Manage your own soccer team, edit its details, and view your roster.
- **Player Management**: View soccer players belonging to your team, and update their names or details.
- **Transfer Market**: 
  - List your players for sale on the transfer market.
  - Buy listed players using your team's budget.
  - Cancel active transfers before they are bought.

## Tech Stack
- **Language**: Go 1.25+
- **Database**: PostgreSQL 16
- **Routing**: `go-chi/chi/v5`
- **Database Driver**: `jackc/pgx/v5`
- **Authentication**: `golang-jwt/jwt/v5`

## Setup Instructions

### 1. Requirements
Ensure you have installed:
- Go 1.25 or newer
- Docker (for spinning up the database easily) or a local PostgreSQL 16 database.

### 2. Database Setup
Start a PostgreSQL database instance. You can use Docker:
```bash
docker run --name pg_soccer_manager -p 5432:5432 -e POSTGRES_PASSWORD=password -d postgres:16
```

### 3. Configuration
Copy the default `.env` template or create a `.env` file in the project directory:

```env
DB_URL=postgres://postgres:password@localhost:5432/postgres?sslmode=disable
JWT_SECRET=super_secret_for_soccer_manager
PORT=8080
```

### 4. Running Migrations
To set up the database schema, make sure your `.env` is properly configured and run:
```bash
go run run_migrations.go
```

### 5. Start the Server
Run the HTTP API server:
```bash
go run cmd/api/main.go
```
The server will start on port `8080` (or whichever port specified in the `.env` file).

## API Documentation
The API endpoints can be explored using the provided Postman collection. You can import `soccer-manager.postman_collection.json` directly into Postman to review all endpoints, authentication headers, and request payloads.
