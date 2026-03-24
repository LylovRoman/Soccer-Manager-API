# ADR-0002: Transactional Registration and Team Generation

## Status
Accepted

## Context
When a user registers, the system must automatically create an associated team with an initial market budget and randomly generate exactly 20 players (3 GK, 6 DEF, 6 MID, 5 ATT) with randomized ages but fixed starting market values. If any of these steps fail (e.g. valid DB constraints are violated, or a network failure limits query execution), the user might be left in an inconsistent state (a user without a team, or a team with 15 players instead of 20). 

## Decision
We will execute the entire registration process inside a single atomic Database Transaction (`pgx.Tx`). The `AuthService` will rely on `pgxpool.Pool` to `Begin` a transaction. It will then pass this transaction down to the generated `db.Queries` by using `queries.WithTx(tx)`.

The team generator logic will be isolated into a stateless `TeamGenerator` service that solely returns a list of player creation parameters. This ensures testing random generation logic is strictly localized and the database transaction logic merely executes a `db.CreatePlayersBatch` operation.

## Alternatives
- **Option A (Event-Driven / Async)** — rejected: Publishing a `UserRegistered` event to generate the team asynchronously. It adds messaging overhead (Kafka, RabbitMQ) for a monolithic API, and creates a delay where the user can retrieve an empty team immediately after signup.
- **Option B (Separate DB Inserts outside Tx)** — rejected: Can lead to orphaned users or teams with partial player lists if the application panics mid-process.

## Consequences
+ **Pros**: Absolute consistency. Users are strictly prevented from entering the game without a correctly structured team. Isolated generator logic makes Unit Testing simple.
- **Cons**: Slightly longer registration latency, as 1 user, 1 team, and 20 player rows must be inserted sequentially (or batched) before HTTP response writing. This is generally negligible for standard app usage.
