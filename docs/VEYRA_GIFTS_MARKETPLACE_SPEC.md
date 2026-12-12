# VEYRA Gifts, Collectibles & Marketplace — implementation specification

Status: implementation contract; not yet wired into runtime code.

## Core model
A gift is a unique collectible instance minted from a gift definition. A definition belongs to a collection and contains immutable metadata and artwork references. A minted instance has a stable ID and sequential edition number within its definition.

Required entities:
- gift_collections: name, slug, description, cover asset, visibility, status, creator, timestamps.
- gift_definitions: collection, name, description, artwork/animation asset, rarity, max_supply, transferable flag, metadata JSON, status.
- gifts: definition, edition_number, owner_user_id, minted_at, state, metadata snapshot.
- gift_mint_batches: definition, requested_quantity, minted_quantity, idempotency_key, status, requested_by, timestamps.
- gift_transfers: gift, from_user, to_user, status, created_at, accepted_at.
- marketplace_listings: gift, seller, asking_amount, currency, status, created_at, closed_at.
- marketplace_events: listing, actor, event_type, structured details, timestamp.
- star_wallets and star_ledger: append-only credit/debit ledger; never store a mutable balance as the sole source of truth.

## Batch minting
Admin selects a definition and quantity (minimum 1; common preset 50). Server transaction:
1. Lock the definition row.
2. Validate status and remaining supply.
3. Insert one batch row with a unique idempotency key.
4. Allocate the next contiguous edition numbers.
5. Insert exactly N gift instances and mint audit events.
6. Commit and return batch ID plus minted range.
If the request is retried with the same idempotency key, return the existing batch rather than minting duplicates. Reject quantity above remaining supply. For large batches, support resumable jobs with explicit progress and a terminal state.

## Marketplace rules
- A gift can be listed only by its current owner and only once while an active listing exists.
- Listing locks transfers until sale/cancel.
- Sale, ownership transfer and ledger entries must commit atomically.
- Cancellation returns the gift to the owner's collection.
- Marketplace fees default to zero until explicitly configured by the owner.
- Payment rails remain disabled. Use test-only ledger credits for development; no real-money checkout, subscriptions or payment credentials.

## Stars ledger
- All balance changes are immutable ledger entries with a reason, actor, reference and idempotency key.
- No negative balance.
- Admin adjustments require a reason and are audit logged.
- Keep Stars as an internal points unit until a real payment provider is separately approved.

## Admin panel
SUPER ADMIN sections:
1. Overview: users, gifts minted, active listings, recent actions.
2. Gift studio: create/edit definitions, upload artwork, preview, set supply and rarity.
3. Batch mint: quantity input, 50-item preset, progress, idempotent retry, downloadable result list.
4. Collections: publish, hide, archive.
5. Ownership: inspect gifts and transfer history; any forced reassignment requires a reason.
6. Marketplace: search listings, pause trading, cancel fraudulent listings, configure zero-fee policy.
7. Stars: inspect ledger, make reasoned test-credit adjustments, freeze spending.
8. Users and moderation: suspend, restore, report review.
9. Operators and audit: role-based access, immutable action log.

## Security and integrity
- Every write endpoint enforces authorization server-side; hiding UI controls is not authorization.
- SUPER ADMIN uses MFA/passkeys where available, short-lived sessions and CSRF protection.
- Every admin mutation records actor, action, target, before/after values and request ID.
- Use database transactions and unique constraints for minting, listings and ledger idempotency.
- Do not expose internal object-storage paths or private metadata.
- Keep artwork uploads size-limited and validate file types.
- Public marketplace endpoints are rate limited; report/block and moderation paths exist before public launch.

## API outline
- POST /admin/gifts/collections
- POST /admin/gifts/definitions
- POST /admin/gifts/definitions/{id}/mint-batches
- GET /admin/gifts/mint-batches/{id}
- GET /gifts/catalog
- GET /users/{id}/gifts
- POST /gifts/{id}/transfer
- POST /marketplace/listings
- GET /marketplace/listings
- POST /marketplace/listings/{id}/cancel
- POST /marketplace/listings/{id}/purchase (disabled until payment/credit policy is explicitly enabled)

## Acceptance tests
- Mint 50 gifts: exactly 50 unique IDs and edition numbers.
- Retry same idempotency key: no additional gifts.
- Concurrent mint requests cannot exceed max_supply or duplicate edition numbers.
- Transfer cannot occur while actively listed.
- Two simultaneous purchases cannot both succeed.
- Ledger cannot go negative and duplicate requests cannot double-charge.
- Non-admin cannot call admin endpoints even with crafted requests.
- Every admin action appears in audit history.
- With payments disabled, no checkout can charge money or invoke a payment provider.
