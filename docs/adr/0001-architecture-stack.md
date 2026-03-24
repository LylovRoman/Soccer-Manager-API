# ADR-0001: Architecture and Tech Stack

## Status
Accepted

## Context
We are implementing the Soccer Manager API which handles user registration, team generation, and complex market transactions (transfers) that involve concurrency and monetary value updates. This requires explicit handling of database constraints, locks, and transactions to prevent race conditions.

## Decision
- **Web Router**: `go-chi/chi/v5`
- **Database Driver**: `jackc/pgx/v5`
- **Database Library**: `sqlc`
- **Migrations**: `golang-migrate`

## Alternatives
- **Option A (GORM)** — rejected: GORM abstracts away too much SQL logic which makes complex transactions (e.g., `SELECT ... FOR UPDATE`, required for market purchases to prevent race conditions) harder to meticulously control. It often introduces unwanted side-effects with relation loading.
- **Option B (net/http default mux)** — rejected: `chi` provides a very clean, `net/http` compatible middleware layer that makes routing, URL parameter extraction, and authorization scoping simpler without reinventing the wheel.

## Consequences
+ **Pros**: Full control over SQL execution, high performance (near raw SQL), strict compile-time typing of DB queries from `sqlc`, explicit handling of transactions.
- **Cons**: Requires writing raw SQL for all queries instead of using Go structs, resulting in more boilerplate for simple CRUD operations.
