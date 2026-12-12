# VEYRA server feature audit — gifts, collectibles and trading

Audit date: 2026-12-12
Repository: `aliyevaliyev121212-bot/owpengram-server`
Scope: source-level inspection of the current server fork. This is not an end-to-end runtime test.

## Confirmed implemented in the inspected source

### Gift catalog and pack authoring
- Admin can create a plain StarGift catalog entry and upload/validate its Lottie/TGS animation.
- Admin can upload a ZIP gift pack containing `pack.json` and referenced assets, list stored packs, preview individual animations, delete a stored pack, and import all gifts or selected titles.
- Import validates animations and lifecycle metadata. Existing catalog titles are skipped; failed gifts are reported individually and do not stop the rest of the pack.
- The import path creates catalog bundles through the StarGift service. Optional collectible upgrade metadata in a pack includes model, pattern and backdrop pools.
- The admin web UI has a StarGift catalog page with catalog/import tabs. The inspected page explicitly excludes auction and craft authoring as a separate larger use case.

### Collectibles, resale and auctions
- Admin can publish a collectible attribute pool for an existing gift, including model/pattern animations, backdrop colors, upgrade Stars and supply total.
- Unique gifts have owner, number, model/pattern/backdrop attributes, listing/resale amount, burned/crafted state and transfer-related data in the domain model.
- The StarGift service exposes resale listing queries, setting/removing a listing, transferring a unique gift, purchasing a resale, value information, upgrade and craft operations.
- The RPC layer wires resale listing, purchase and transfer flows. The PostgreSQL lifecycle store implements resale listing and purchase paths, including transaction/locking logic.
- Auction state, active auctions, acquired auction gifts and bidding are exposed by the StarGift service; the RPC layer includes auction bid/payment-form handling. This is real underlying marketplace/auction functionality, not merely a design spec.
- Admin can grant one catalog gift to one user or channel at a time through `GiveStarGift`, from system account 777000 without charging Stars.

### Admin API security
- The admin API uses bearer-token authentication.
- The master token has unrestricted access. Scoped tokens can be restricted by permission; legacy routes require unrestricted permission.
- These are server-side checks, not merely hidden UI controls.

## Gaps versus VEYRA's requested product

1. **Bulk issue to users:** the inspected admin grant request accepts exactly one user or channel. No bulk recipient-gifting endpoint was confirmed.
2. **Batch unique minting:** pack import publishes catalog definitions and optional collectible attribute pools. It does not create 50 individually owned unique gifts. Unique instances are produced through the existing purchase/upgrade/craft lifecycle. A controlled admin batch-mint operation remains a separate requirement if VEYRA needs system-created unique items.
3. **VE YRA-branded marketplace UX:** core resale/transfer/purchase and auction mechanisms exist in server protocol/service/store code. A complete VEYRA client experience, branded marketplace pages, moderation workflow and operator controls have not been verified in this audit.
4. **Auction authoring:** the inspected admin catalog page explicitly says auction and craft authoring are outside its scope. Existing auction runtime support does not mean the SUPER ADMIN can configure and launch auctions from the admin panel.
5. **Stars/payment policy:** the source includes Stars payment forms and settlement paths. VEYRA must keep real payment providers disabled until explicitly authorized. Do not run real purchases or bids during setup/testing.
6. **SUPER ADMIN product UI:** the admin API and a catalog/import page exist, but a VEYRA-branded operator dashboard and verified SUPER ADMIN role/bootstrap flow still need to be built and tested.
7. **Atomicity and idempotency:** gift-pack import is retry-safe for existing titles, but it is not one all-or-nothing transaction across the entire pack. Per-gift failures are possible and reported. Any batch operation needs a durable operation ID and database uniqueness constraints.

## Recommended implementation order

1. Add a preview/validate endpoint for a pack that returns exact selected gift count and per-item validation before publishing.
2. Add a bulk catalog publish job with stable operation ID, per-item outcomes, progress and safe retry; retain existing duplicate protection.
3. Define and implement admin bulk issue separately for ordinary gifts versus unique collectible instances. Never conflate the two.
4. Complete the VEYRA client marketplace UI over the existing resale/listing/purchase/transfer APIs; verify cancellation, listing freeze, ownership and failure handling end-to-end.
5. Add admin auction/craft authoring only after reviewing the full existing lifecycle and authorization rules.
6. Build VEYRA-branded SUPER ADMIN controls with role checks and audit history.
7. Add integration tests for 50+ item packs, concurrent retries, partial failures, supply limits, resale races, and unauthorized callers.

## Important distinction

A pack containing 50 gift definitions can publish 50 catalog gifts. It is not the same as minting 50 unique numbered collectible instances, nor the same as gifting 50 items to 50 users. VEYRA's admin panel should present these as three separate actions so the operator cannot accidentally perform the wrong one.

## Source files inspected
- `internal/app/giftpack/import.go`
- `internal/app/giftpack/manifest.go`
- `internal/admin/star_gift_catalog.go`
- `internal/adminapi/server.go`
- `internal/app/stargifts/service.go`
- `internal/domain/star_gift.go`
- `internal/rpc/payments_star_gift_lifecycle.go`
- `internal/store/postgres/star_gift_lifecycle.go`
- `cmd/telesrv-admin/web/src/pages/StarGiftCatalogPage.tsx`
