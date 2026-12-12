# VEYRA gift admin authorization audit

Date: 2026-12-12
Status: gift RBAC extension and synchronous batch-issue endpoint implemented on the feature branch; not merged or deployed.

## Permissions

The admin API supports scoped bearer-token RBAC in `internal/adminapi/rbac.go`.

- `stargifts.catalog.read`
- `stargifts.catalog.manage`
- `stargifts.issue`
- `stargifts.batch.issue`
- `stargifts.batch.read`

The master `TELESRV_ADMIN_API_TOKEN` retains wildcard access. Scoped tokens receive only explicitly configured permissions. Missing permission returns HTTP 403. The batch issue endpoint uses `authorized(PermissionStarGiftsBatchIssue, ...)`; ordinary single-gift issue remains a separate permission path.

## Batch issue endpoint

`POST /v1/star-gift-catalog/give-batch`

The endpoint:
- accepts between 1 and 50 unique positive recipient user IDs;
- requires a valid gift ID and command metadata;
- derives the actor from the authenticated server principal rather than trusting a caller-supplied actor;
- checks the dedicated `stargifts.batch.issue` permission;
- executes each recipient through the existing `GiveStarGift` service path;
- derives deterministic child command IDs from the parent command ID and recipient ID, preserving per-recipient audit and idempotency;
- returns a result for each recipient and continues processing when an individual recipient fails.

The admin gateway exposes the batch action behind its existing gift-management permission. The web admin has a single/batch mode, dry-run, confirmation, audit reason, and per-recipient results.

## Tests and CI

The feature branch includes a route test proving that the batch permission is required, that a single-gift permission alone is insufficient, and that actor spoofing is ignored. Service tests cover the 50-recipient bound and replay with the same parent command ID.

The GitHub Actions workflow now runs:
- `go test ./internal/admin ./internal/adminapi`
- `go test ./internal/store/postgres`
- `npm ci && npm run build` in `cmd/telesrv-admin/web`

## Known limitations — not yet implemented

- Batch execution is synchronous and sequential; there is no background queue/worker.
- The existing `admin_star_gift_batches` migration is not yet wired into the batch service. There is no durable batch-level history or recovery screen.
- The parent command ID is held in the web form's component state; reloading the page loses it. Per-recipient idempotency applies when retrying with the same parent ID.
- The UI does not yet offer a dedicated retry-failed-recipients action.
- The web build check was added to CI and is pending its first result on this branch.

## Release status

This work is on the draft feature PR and has not been merged, deployed, or validated in a production environment. No APK has been built from this change.
