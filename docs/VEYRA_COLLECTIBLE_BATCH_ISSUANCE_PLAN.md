# VEYRA collectible issuance: implementation audit and batch plan

Date: 2026-12-12
Repository source reviewed: `internal/admin/star_gift_catalog.go`, `internal/app/stargifts/service.go`, `internal/store/postgres/star_gift_upgrade.go`, `internal/store/postgres/star_gift_collectibles.go`, and migration `0092_collectible_issuance_guard`.

## What already works in the server source

There is already a real single-recipient unique collectible grant path:

1. Admin command `GiveStarGiftRequest` accepts one `user_id`, one catalog `gift_id`, and `upgrade=true`.
2. The admin service validates that the sender is the official system account (777000), validates the published collectible pool and selected attribute IDs, and records an audited command.
3. `StarGiftUpgradeStore.GrantUniqueStarGift` runs the saved gift, unique gift row, owner service message, issuance counter, and immutable command receipt in the same database transaction.
4. The transaction locks the catalog gift and active collectible revision, checks `issued < supply_total`, allocates the next collectible number/slug, inserts the unique gift, increments `issued`, links the saved gift, and stores an idempotency receipt.
5. The database trigger from migration `0092_collectible_issuance_guard` protects published revision immutability and requires each issuance update to advance the counter exactly once.

This is stronger than a UI-only preview check: the actual supply limit is enforced again while holding the database transaction lock.

## Important current limitation

The current admin API is one recipient per command. Its command key is `admin-gift:<command_id>`; the PostgreSQL grant receipt is keyed to the recipient and command key. There is no confirmed bulk-recipient endpoint or batch job UI in the inspected source.

Do not implement a loop in the browser that reuses one command ID. Each recipient needs its own stable idempotency key and an independently recorded result. A failed recipient must not roll back successful earlier recipients, and retrying a batch must not issue duplicate unique gifts.

## VEYRA batch issuance design (50+ gifts)

Add a dedicated batch operation rather than changing the existing single-grant API:

### Request
- `batch_id`: caller-generated UUID/idempotency key.
- `gift_id`: published catalog gift with an active collectible revision.
- `recipients`: 1–50 recipient user IDs per request (larger jobs are chunked).
- Optional fixed model/pattern/backdrop IDs; otherwise let the existing grant path select defaults.
- `reason` and explicit `confirm` required by the existing audited admin command conventions.
- No payment fields; this is an admin-issued gift, not a purchase.

### Durable job and result
- Persist a batch header with creator, gift/revision, requested count, status, timestamps and request fingerprint.
- Persist one item per recipient with unique (batch_id, recipient_id), stable per-item command key, status, result unique_gift_id/saved_gift_id, and sanitized error.
- Enforce uniqueness so a recipient cannot appear twice in the same batch.
- Store no bot tokens, secrets, or payment data in job rows.
- Expose queued/running/partial/completed/failed status and per-recipient results to the SUPER ADMIN panel.

### Execution
- Validate the entire request shape before queueing.
- Process each item through the existing transactional `GrantUniqueStarGift` operation (do not duplicate its SQL).
- Derive the item command key deterministically from batch ID + recipient ID; same retry reuses the same key.
- Mark an item successful only after the grant transaction and its receipt succeed.
- Retry only transient failures; never retry validation, blocked-recipient, or sold-out errors automatically.
- If supply runs out partway through, retain earlier successful gifts and mark remaining items as sold out.
- Cap concurrency conservatively; the collectible revision row lock already serializes actual supply allocation.
- Batch header completion is derived from item statuses; do not mark complete while any item is pending/running.

### Security and safeguards
- SUPER ADMIN permission only; server-side authorization, not a hidden button.
- Mandatory reason, confirmation, audit event, creator ID, batch ID and immutable request fingerprint.
- Maximum 50 recipients per synchronous submission; larger recipient lists become bounded chunks/jobs.
- Preview shows gift, active revision, remaining supply, recipient count and expected outcome; preview is informational, not the issuance gate.
- The transaction in `GrantUniqueStarGift` remains the final supply gate.
- Never mint from an unpublished/disabled gift or an inactive revision.
- No Stars/TON debit, payment form, marketplace listing, or purchase side effect.
- Add integration tests for duplicate recipient, repeated batch request, retry after timeout, mid-batch sold-out, recipient failure, concurrent batches racing for final supply, and audit attribution.

## UI scope

SUPER ADMIN → Gifts → Collectibles → Batch issue:
- choose published collectible gift;
- paste/import recipient IDs;
- preview count and remaining supply;
- confirm with reason;
- monitor per-recipient progress and retry only failed transient items.

The existing catalog import tool publishes gift definitions and their artwork. It is separate from this operation, which grants unique collectible instances to users.

## Status

This document records an implementation plan based on inspected source. No batch endpoint, job table, UI, or new migration has been added yet. The existing single-recipient unique grant path is present in source; a batch workflow is not.
