# VEYRA server feature audit — gifts, collectibles and trading

Audit date: 2026-12-12
Repository: `aliyevaliyev121212-bot/owpengram-server`
Scope: source-level inspection of the current server fork. This is not an end-to-end runtime test.

## Confirmed implemented in the inspected source

### Gift catalog and pack authoring
- Admin can create a plain StarGift catalog entry and upload/validate its Lottie/TGS animation.
- Admin can upload a ZIP gift pack containing `pack.json` and referenced assets, list stored packs, preview individual animations, delete a stored pack, and import all gifts or selected titles.
- Import validates animations and lifecycle metadata. Existing catalog titles are skipped; failed gifts are reported individually and do not stop the rest of the pack.
- The import path creates catalog bundles through the same StarGift service used by the rest of the server. Optional collectible upgrade metadata in a pack includes model, pattern and backdrop pools.
- The server exposes authenticated admin routes for pack upload/list/preview/delete/import and for gift administration.

### Collectibles and administration
- Admin can publish a collectible attribute pool for an existing gift, including model/pattern animations, backdrop colors, upgrade Stars and supply total.
- Admin can grant one catalog gift to one user or channel at a time through the existing `GiveStarGift` operation. The operation grants from system account 777000 without charging Stars.
- The regular StarGift service exposes collectible upgrade/craft and auction-state methods. This confirms some collectible/auction protocol support exists, but does not establish a complete VEYRA-owned NFT marketplace UI or a bulk-mint studio.

### Admin API security
- The admin API uses bearer-token authentication.
- The master token has unrestricted access. Scoped tokens can be restricted by permission; legacy routes require unrestricted permission.
- These are server-side checks, not merely hidden UI controls.

## Gaps versus VEYRA's requested product

1. **Bulk issue to users:** the inspected admin grant request accepts exactly one user or channel. There is no confirmed bulk recipient-gifting endpoint in this audit.
2. **Batch collectible minting:** pack import publishes catalog definitions and their optional attribute pools; it does not itself mint 50 individually owned collectible instances. Actual unique collectibles are created through the product's upgrade/craft lifecycle. A separate safe bulk-mint operation is still needed if VEYRA wants admin-issued numbered items.
3. **Marketplace:** auction-related methods and protocol support exist, but this audit has not verified a complete standalone marketplace covering listings, purchase settlement, cancellation, ownership ledger, moderation and admin controls. Do not label this complete yet.
4. **Stars policy:** the server has Stars functionality and admin grant paths. VEYRA must keep real payment providers disabled; any internal test-credit behavior must be separately configured and audited.
5. **SUPER ADMIN product UI:** the admin API is present, but a VEYRA-branded operator dashboard and a verified SUPER ADMIN role/bootstrap flow still need to be built and tested.
6. **Atomicity and idempotency:** gift-pack import is retry-safe for existing titles, but it is not a single all-or-nothing transaction across the entire pack. Per-gift failures are possible and surfaced in the result. A batch-mint endpoint needs a durable operation ID and unique constraints.

## Recommended implementation order

1. Add a preview/validate endpoint for a pack that returns exact selected gift count and per-item validation before publish.
2. Add a bulk catalog publish job with stable operation ID, per-item outcomes, progress, and safe retry; retain the existing title duplicate protection.
3. Add a distinct admin bulk-issue operation only after defining whether it grants ordinary gifts to users or mints unique collectible instances. These are different operations and must not be conflated.
4. Audit the exact resale/auction RPC handlers and persistence constraints, then expose only verified capabilities in the VEYRA marketplace.
5. Build the VEYRA admin UI with explicit role checks and audit history.
6. Add integration tests for 50+ item packs, concurrent retries, partial failures, supply limits, and unauthorized callers.

## Important distinction

A pack containing 50 gift definitions can publish 50 catalog gifts. It is not the same as minting 50 unique numbered NFT instances, nor the same as gifting 50 items to 50 users. VEYRA's admin panel should present these as three separate actions so the operator cannot accidentally perform the wrong one.
