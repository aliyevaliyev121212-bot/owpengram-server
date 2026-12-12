# VEYRA batch collectible issuance: server integration contract

Date: 2026-12-12
Status: contract plus initial persistence migration and dedicated batch permission scaffold; batch HTTP handlers and execution service are not yet implemented.

## Verified source seams

The existing one-recipient path is implemented by `admin.Service.GiveStarGift` in `internal/admin/star_gift_catalog.go`. It validates exactly one user/channel recipient, requires the official system sender (777000), checks that the gift exists, validates collectible revision and optional attribute IDs, then calls `s.starGifts.GrantUnique`.

The underlying command key is currently `admin-gift:` + `CommandID`. Therefore a batch must assign a distinct deterministic CommandID to every recipient. Reusing the batch's CommandID for all recipients would collide at the existing idempotency boundary.

The admin HTTP layer exposes gift operations through the `adminapi.Service` interface and route handlers in `internal/adminapi/server.go`. The admin web client lives under `cmd/telesrv-admin/web`. The actual transactional supply enforcement is below the service layer in the collectible grant store and must remain the only authority for final allocation.

## Proposed request contract

`POST /admin/star-gifts/collectibles/batches`

```json
{
  "command_id": "operator-command-uuid",
  "actor": "authenticated-admin-identity",
  "dry_run": true,
  "batch_id": "stable-batch-uuid",
  "gift_id": "123",
  "recipients": ["10001", "10002"],
  "hide_name": false,
  "message": "A gift from VEYRA",
  "upgrade": true,
  "reason": "launch allocation",
  "confirm": false
}
```

The final confirmation request must use the same batch ID and exactly the same normalized payload. A server-computed fingerprint binds batch ID to gift, recipient order/set, options, reason and creator. A repeated batch ID with a different fingerprint is a conflict, not a new issuance.

- Accept 1–50 unique positive user IDs per request. Channel recipients are excluded from collectible batch issuance.
- Require explicit `confirm=true` and a non-empty reason for execution; dry-run never issues.
- Require the dedicated `stargifts.batch.issue` permission checked server-side; grant it only to the trusted SUPER ADMIN principal. A UI-only hidden control is not authorization.
- Keep `stargifts.batch.read` separate from `stargifts.batch.issue`; neither implies the other.
- Do not accept sender ID from the client; use the official system account.
- No Stars debit, purchase, payment form, marketplace listing, or TON operation is part of this endpoint.

## Idempotency and execution

1. Normalize and validate the complete request before any write.
2. Create or load the durable batch by unique `batch_id`; compare its immutable request fingerprint.
3. Create one durable item per recipient, unique on `(batch_id, recipient_id)`.
4. Derive each child CommandID deterministically from batch ID and recipient ID (for example UUIDv5). Pass that child ID to the existing `GiveStarGift` service path so its `admin-gift:<child-command-id>` receipt is stable across retries.
5. Process recipients independently. Persist each result only after the existing grant operation returns success. A recipient failure must not undo earlier successful recipients.
6. On retry, skip succeeded items and retry only explicitly retryable failures. Never issue a second gift for a successful item.
7. If supply is exhausted during execution, preserve successful grants and mark remaining items `sold_out`.
8. Compute batch status from item states: `queued`, `running`, `partial`, `completed`, or `failed`.

A durable worker/claim lease is preferred over holding an HTTP request open for a long batch. If the first implementation is synchronous, it must still persist each item result and use a strict concurrency bound.

## Persistence requirements

Suggested tables (names subject to repository conventions):

- `admin_star_gift_batches`: batch UUID primary key, creator, gift/revision snapshot, normalized request fingerprint, reason, status, counts, created/started/completed timestamps.
- `admin_star_gift_batch_items`: batch UUID, recipient user ID, child command UUID, status, unique/saved gift IDs, sanitized error code, attempt count, timestamps.

Constraints:
- unique `(batch_id, recipient_user_id)`;
- unique `child_command_id`;
- foreign key from item to batch;
- no credentials, bot tokens, raw payment data, or OTPs in either table.

Use migrations and the repository's transaction/store conventions. Do not create a second implementation of collectible issuance SQL: delegate every actual grant to the existing unique-grant path, which owns the catalog revision lock and supply counter.

## API and admin UI

Read endpoints:
- `GET /admin/star-gifts/collectibles/batches/{batch_id}`: batch summary and paginated item results.
- `GET /admin/star-gifts/collectibles/batches?limit=...`: recent batch history.

The SUPER ADMIN page should provide: gift/revision and remaining-supply preview; paste/import of recipient IDs; duplicate/invalid-ID feedback; dry-run; reason + explicit confirmation; progress and per-recipient outcome; retry of eligible failed items. Never expose child command secrets or internal stack traces.

## Required tests before enabling

- malformed IDs, empty list, >50 recipients, duplicate recipients;
- dry-run causes no writes or gifts;
- same batch ID + same fingerprint is idempotent;
- same batch ID + changed fingerprint is rejected;
- retry after process crash / HTTP timeout does not duplicate a successful gift;
- one invalid/blocked recipient does not roll back successful recipients;
- supply exhaustion midway leaves prior successes intact;
- two concurrent batches competing for the final supply cannot over-issue;
- only SUPER ADMIN can execute; read permission does not imply issue permission;
- audit includes actor, reason, batch ID, gift ID, recipient count and child outcomes.

## Explicit implementation boundary

This contract does not claim that a batch endpoint, job tables, worker, or SUPER ADMIN screen already exist. It is the concrete integration design for adding them without weakening the existing per-gift transactional and idempotency guarantees.


## Implementation progress (2026-12-12)

Committed initial PostgreSQL persistence migration:
- `deploy/migrations/20261212120000_admin_star_gift_batches.up.sql`
- `deploy/migrations/20261212120000_admin_star_gift_batches.down.sql`

The migration creates durable batch and per-recipient item tables, unique child command IDs, status constraints, counts, timestamps, and recent-history indexes. It does not issue gifts.

Added the separate admin permission constant `stargifts.batch.issue`; existing `stargifts.batch.read` remains independent. RBAC unit coverage verifies that single-gift issue permission does not imply batch issue, and batch issue does not imply history read.

Still required before activation: migration execution/verification, admin service and store interfaces, request normalization/fingerprinting, durable item processing with child command IDs, GET history endpoints, route-level authorization tests, and the SUPER ADMIN UI. No batch gift has been issued by this work.

## Additional grant-path hardening (2026-12-12)

The existing one-recipient collectible grant path was inspected before batch wiring:
- PostgreSQL performs the saved gift, unique collectible, ownership, supply counter, and replay receipt in one transaction.
- Its grant store requires a positive server timestamp. The admin service previously omitted that timestamp; it now supplies the server clock when creating the grant.
- For scoped admin tokens, the gift-grant HTTP handler now overwrites any caller-provided `actor` with the authenticated scoped-token name. The master token retains its existing explicit actor field.
- Added an API test that submits a forged actor field and asserts that the scoped-token identity is recorded instead.

These changes harden single-recipient grants; they do not yet implement batch execution or batch history.

## Scoped operator attribution coverage

The admin HTTP layer now resolves the actor from the authenticated scoped-token principal for every gift mutation route: catalog create/enable/sort, collectible revision publish, one-off gift grant, and gift-pack upload/delete/import. Caller-supplied JSON or multipart metadata cannot override that actor for scoped tokens. The unrestricted master token keeps its existing explicit actor workflow.

Regression tests cover the one-off grant, catalog enable/sort, and gift-pack delete/import JSON routes. Multipart create/publish/upload paths receive the same actor override in their handlers; full integration tests for those upload paths remain to be added.
