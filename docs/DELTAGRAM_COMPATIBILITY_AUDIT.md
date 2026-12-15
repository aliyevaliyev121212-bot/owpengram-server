# DeltaGram compatibility audit for Veyra

Audit date: 2026-12-15

## Scope and safety

Reviewed the public repository `spivakkrytoi/deltagram` (default branch `main`) against the Veyra server repository `aliyevaliyev121212-bot/owpengram-server`, branch `feature/veyra-admin-gift-batches` at commit `f757b2ad30c95021797571262457ad95db1ddf22`.

This is a source-tree and documentation audit through GitHub. It is not a local build, runtime test, security certification, or APK build. No files from the third-party DeltaGram repository were changed.

## Findings

### 1. DeltaGram is a monorepo, not a drop-in Veyra module

DeltaGram README describes:
- Android client based on Telegram Android 13.1.2 / MTProto layer 232, flavor `afat`.
- Go backend, admin panel, Deltament market/wallet API, casino, bots, migrations and Docker deployment.
- Android package IDs `org.deltagram.android` and `org.deltagram.android2`.

Its Android application identity, build flavor and server-specific configuration are not a direct match for Veyra. Do not replace the Veyra Android client with DeltaGram's client.

### 2. Veyra already contains the central Stars/Gifts implementation

The audited Veyra branch already contains:
- `internal/app/stars`
- `internal/app/stargifts`
- `internal/domain/stars.go` and `internal/domain/star_gift.go`
- `internal/store/postgres/stars.go` and extensive `star_gift_*.go` storage code
- `internal/rpc/payments_star_gifts*.go`
- gift-pack import/library code
- admin gift catalog and admin gift-batch work

Therefore DeltaGram's matching Stars/Gifts server packages are not a missing feature set that should be copied wholesale. A path/SHA comparison of 74 DeltaGram server files in these Stars/Gifts-related areas found 16 exact blob matches in Veyra; the remaining paths are changed or absent. The differing implementations need a semantic diff and targeted tests before any individual change is considered.

### 3. Deltament is a separate marketplace service with DeltaGram-specific coupling

DeltaGram's `server/cmd/deltament` README describes a separate Go HTTP service with React frontend, PostgreSQL tables prefixed `deltament_market_*`, bearer sessions, and an operator/admin API.

Its integration assumes a DeltaGram Admin API:
- account resolution by phone,
- login-code delivery by broadcast,
- Stars debit/grant operations,
- collectible username, number and gift operations.

The README explicitly describes automatic binding to a DeltaGram server and reuse of the DeltaGram admin token. This is not a drop-in service for Veyra. Its GRAM-denominated marketplace ledger is also distinct from Veyra's Stars ledger.

**Recommendation:** reuse the product requirements and selected UI/marketplace concepts only. If Veyra needs a marketplace, implement it as a Veyra-native bounded module using Veyra user IDs, Veyra authorization/RBAC, Veyra transaction conventions and Veyra's existing Stars/gift inventory. Do not import Deltament's DB schema or wire its DeltaGram Admin API directly into production.

### 4. Wallet and TON code requires separate review

DeltaGram contains TON card/domain and wallet code, including TON payout concepts and an off-chain ledger. These features introduce external-chain, custody, signing, payout and accounting risks. They are not needed to complete Veyra's basic messenger MVP and must not be enabled merely by copying files.

Keep TON support out of the MVP until its trust boundary, key custody, accounting, idempotency, withdrawal approvals and legal/compliance requirements are independently designed and tested.

### 5. Bot code is selectively reusable only at the protocol/design level

DeltaGram contains several bots, including a number/OTP store bot and casino bots. Veyra already has bot-related server code. Bot handlers that depend on DeltaGram-specific tables, admin endpoints, environment variables or token formats cannot be copied as-is.

Only consider isolated, tested behavior (for example, UX flows or message templates) after mapping it to Veyra's own bot API and authorization model. Do not reuse any real token or secret from an example configuration.

## Recommended integration decision

| Area | Decision |
|---|---|
| Core MTProto server | Keep Veyra/Gramsrv as the single server |
| Android client | Keep the existing Veyra/Owpengram client |
| Stars and Star Gifts | Keep Veyra's implementation; compare DeltaGram diffs only for specific bug fixes |
| Admin gift batches | Preserve Veyra's existing batch implementation and retry fix |
| Deltament marketplace | Do not transplant; design a Veyra-native marketplace if still required |
| TON wallet/cards/domains | Defer; separate security and accounting review required |
| Bots | Selective behavior reuse only after adapting to Veyra APIs |
| Casino | Separate optional product; not part of messenger MVP |

## Next engineering steps

1. Run the Veyra branch's targeted Go tests and full `go test ./...` in CI; record actual results rather than inferring build status from source presence.
2. Review the semantic differences in Stars/Gifts files, starting with domain validation, lifecycle transitions, Postgres transaction/locking behavior, idempotency and admin batch retries.
3. Add only a narrowly scoped fix when it demonstrably improves Veyra and has a regression test.
4. Keep marketplace work behind a separate Veyra-native design/spec and isolated database migrations.
5. Build the Android client only after the server/API contract and MTProto/RSA configuration are confirmed.

## Sources

- DeltaGram repository: https://github.com/spivakkrytoi/deltagram
- DeltaGram architecture: https://github.com/spivakkrytoi/deltagram/blob/main/docs/ARCHITECTURE.md
- Deltament README: https://github.com/spivakkrytoi/deltagram/blob/main/server/cmd/deltament/README.md
- Veyra repository: https://github.com/aliyevaliyev121212-bot/owpengram-server
- Veyra collaboration handoff: https://github.com/aliyevaliyev121212-bot/owpengram-server/blob/veyra/bootstrap/docs/AI-COLLABORATION.md
