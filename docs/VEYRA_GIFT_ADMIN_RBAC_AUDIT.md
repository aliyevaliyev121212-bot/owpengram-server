# VEYRA gift admin authorization audit

Date: 2026-12-12
Status: source-level finding and required change; no permissions or runtime behavior changed here.

## Verified current behavior

The admin API already has scoped bearer-token RBAC in `internal/adminapi/rbac.go`.

- The master `TELESRV_ADMIN_API_TOKEN` receives wildcard permission `*`.
- Scoped tokens receive only the permissions explicitly listed in their configuration.
- `authenticated(handler)` is an alias for `authorized(PermissionAll, handler)`; it therefore requires unrestricted wildcard rights, not merely a valid token.
- Missing permission returns HTTP 403 with stable code `FORBIDDEN`.

The Star Gift routes in `internal/adminapi/server.go` currently use `authenticated(...)`, including:
- create catalog entry;
- enable/disable and sort order;
- publish collectible attributes;
- give a gift;
- upload/delete/import gift packs;
- read catalog and collectible previews.

Consequently a scoped token cannot use these routes, even if it is intended for gift operations. Only the master token (or a scoped token explicitly granted `*`) can access them.

## VEYRA RBAC extension required

Do not hand the unrestricted master token to ordinary operators or a browser panel. Introduce explicit least-privilege permissions, for example:

- `stargifts.catalog.read`: catalog, gift detail, collectible preview and animation reads.
- `stargifts.catalog.manage`: create/edit catalog entries, enable/disable, sort, upload/import/delete gift packs, publish collectible revisions.
- `stargifts.issue`: issue a gift to one recipient and execute a batch.
- `stargifts.batch.read`: inspect batch history and recipient outcomes.

The eventual batch execution route must use `authorized(PermissionStarGiftsIssue, ...)`; batch read routes must use `authorized(PermissionStarGiftsBatchRead, ...)`. Do not use `authenticated` for the new feature, because that forces wildcard access and defeats scoped SUPER ADMIN/operator roles.

For a real SUPER ADMIN role, resolve the role from trusted server-side identity/authorization state. Never accept a JSON field such as `role: "SUPER_ADMIN"` as proof of authority. A scoped token permission is the current repository's actual authorization primitive; UI visibility is not authorization.

## Important implementation detail

The current `GiveStarGift` service calls `runCommand` and records the actor/reason/command metadata. New batch items should call that existing service path with deterministic per-recipient child command IDs, while the batch endpoint independently checks `stargifts.issue`. The batch controller must not bypass the normal audit/idempotency boundary.

## Security tests required

- valid scoped token without gift permissions receives 403 on issue and manage routes;
- catalog-read token can read but cannot mutate or issue;
- catalog-manage token can publish catalog data but cannot issue gifts;
- issue permission does not grant unrelated admin access;
- master token retains existing behavior;
- caller identity and actor are audited from trusted request context, not spoofable UI fields;
- batch retries preserve per-recipient idempotency.

## Scope

This is a verified gap analysis, not a claim that VEYRA permissions or a batch endpoint are already implemented. Existing upstream behavior is intentionally unchanged until the dedicated permissions and tests are added.
