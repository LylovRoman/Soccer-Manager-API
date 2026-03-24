# ADR-0003: Concurrent Transfer Purchase Protection

## Status
Accepted

## Context
When an item (player) is listed on the transfer market, multiple users might attempt to buy it simultaneously. If not protected, this race condition could lead to negative balances, duplicated players, or incorrect team assignments. 

## Decision
We implement pessimistic locking utilizing PostgreSQL's `SELECT ... FOR UPDATE` feature bounded within a single isolated database transaction (`pgx.Tx`). The operation flow is strictly sequential within the transaction:
1. `BEGIN`
2. `SELECT * FROM transfers WHERE id = X FOR UPDATE` -> lock the transfer row so no other instance can buy it simultaneously.
3. Validate that the status is 'active' and that `buyer_id != seller_id`.
4. `SELECT ID FROM teams WHERE id IN (buyer, seller) ORDER BY id FOR UPDATE` -> lock both the buyer and seller team rows. Ordered by ID monotonically to definitively prevent DEADLOCKS that occur on concurrent bidirectional transfers.
5. Validate buyer funds.
6. Exchange funds (deduct buyer, increment seller).
7. Update player records (assign to buyer, recalculate increased market value).
8. Target transfer to 'completed'.
9. `COMMIT`.

## Alternatives
- **Option A (Optimistic Locking / version column)** — rejected: While optimistic locking avoids DB level blocks, the simplicity of explicit `FOR UPDATE` strictly relies on PostgreSQL's proven native arbitration.
- **Option B (GORM Tx)** — rejected: Implicit locking logic makes explicit `ORDER BY id FOR UPDATE` cumbersome, hence using native SQL via `sqlc` is far superior here.

## Consequences
+ **Pros**: Absolute guarantee against race conditions and money dupe exploits. Deadlocks avoided via strict ID ordering.
- **Cons**: Relevant user-rows are locked for the duration of the queries, pausing other simultaneous transactions on those specific accounts, which is an acceptable tradeoff for monetary consistency.
