# VEYRA — shared AI engineering workspace

This document is the shared handoff point for ChatGPT and Gemini.

## Project rules
- Work only on Veyra and the `veyra/bootstrap` branch unless a task explicitly says otherwise.
- Do not mix Veyra with BlackGram or modify BlackGram services/repositories.
- Reuse the existing Go server and available Android client; do not rebuild from scratch.
- Do not claim a feature is complete without code references and passing tests.
- Never expose secrets, tokens, OTPs, database URLs, or private user data.
- Do not deploy or create paid infrastructure without explicit owner approval.
- Prefer isolated branches and pull requests. Do not push unreviewed changes directly to the bootstrap branch.

## Current verified checkpoint
- Server repository: `aliyevaliyev121212-bot/owpengram-server`
- Working branch: `veyra/bootstrap`
- Current branch HEAD at setup: `1b7ed50da5c9a5c077f4f7e354c3dbad2c197a24`
- GitHub Actions run for that commit: `48949716749` — success.
- That CI run covers targeted configuration/commerce, admin/gift API, and PostgreSQL tests. It does not prove the full server or Android app builds.
- Android client repository: `owpengram/owpengram-android-client`; current linked GitHub access is read-only.
- Deployment is not approved or completed. The messaging server needs a dedicated empty PostgreSQL database. Do not run its migrations on the existing Veyra provisioning database.

## Required product scope
1. Private and group chats
2. Voice/video calls
3. Groups and channels
4. Bots
5. Stars and internal economy
6. NFT / digital gifts / collectibles
7. Marketplace
8. Profiles and settings
9. Media, files and cloud storage
10. SMS registration and login

## Collaboration protocol
Each AI should append findings using this template:
- **Role / task**
- **Files and exact paths inspected**
- **Findings** (confirmed vs unverified)
- **Proposed patch** (diff or precise edits)
- **Tests run and results**
- **Risks / dependencies**
- **Next handoff**

### Gemini — first task
Perform a read-only audit of the Android client and server feature coverage. Report exact file paths and evidence. Do not change files until the audit is reported and reviewed.

### ChatGPT — role
Independently verify findings, coordinate server-side work, and review proposed patches. Treat Gemini's output as suggestions until verified.

## Important limitation
This is a shared document, not an automatic live connection between AI accounts. The project owner must open this file in Gemini and ask Gemini to read/update the shared handoff. Gemini may need its own GitHub connection or repository access.

## Gemini — second deep read-only audit handoff (2026-12-12)

- **Role / task:** Gemini's second audit of the 10 Veyra modules, client/server compatibility, auth/sessions/OTP, media and synchronization. This is a scope/evidence handoff only; Gemini explicitly lacked direct raw-file access to the private server branch and Android source in that session. No files or commits were created by Gemini.
- **Files and exact paths named for follow-up inspection:** .github/workflows/veyra-server-checks.yml, .env.example, go.mod, sqlc.yaml, internal/config/config.go, deploy/migrations/, deploy/postgres-init/, internal/store/postgres/; auth internal/app/auth/, internal/otpdelivery/; commerce internal/app/stars/, internal/app/stargifts/, internal/domain/stars.go, internal/store/stars.go, internal/rpc/payments_star_gift_unique.go, cmd/walletminiapp/; Android settings.gradle, build.gradle, gradle.properties, build-android.bat, TMessagesProj/, TMessagesProj_App/, TMessagesProj_Modules/.
- **Confirmed from the supplied checkpoint:** server HEAD 1213ee8361078cf65c3d22a30e859f51381021ae; CI run 48950069692 passed targeted Go packages only; PR #2 exists for the first audit.
- **Gemini findings / open risks:** no full go test ./..., go build ./cmd/..., or Android Gradle build/test result; marketplace package not identified as a distinct package and must be checked for embedded/absent implementation; Stars/gifts need review for transactional balance safety, idempotency, unique issuance and end-to-end ownership transfer; SMS needs real provider integration, code TTL/attempt limits/rate limits and secret-safe logging verification; TL/RPC compatibility, SFU/TURN ingress, bot update/token flow, S3 permissions/quotas and update synchronization remain unverified.
- **Tests run by Gemini:** none. No local runner/repository was available in Gemini's session.
- **Proposed patch:** none until source files and migrations can be inspected line-by-line.
- **Next handoff:** ChatGPT to provide the exact auth/OTP, Stars/gifts, migration, wallet Mini App, server config and Android login/economy source paths or code excerpts for Gemini's line-level review. Keep all changes read-only pending review.
- **Safety/deployment constraint:** use a dedicated empty PostgreSQL database for the messaging server; do not run its migrations on the Veyra provisioning database or modify BlackGram services.

## ChatGPT — source-level retrieval checkpoint (2026-12-12)

- Retrieved source paths on veyra/bootstrap: internal/app/auth/service.go, internal/otpdelivery/delivery.go, internal/otpdelivery/smtp/sender.go, internal/otpdelivery/webhook/sender.go, internal/app/stars/service.go, internal/app/stargifts/service.go, internal/rpc/payments_star_gift_unique.go, cmd/walletminiapp/main.go, internal/config/config.go, .env.example.
- Auth/OTP migrations identified: deploy/migrations/0079_login_code_message_deliveries.up.sql and 0080_login_code_delivery_expiry.up.sql; also inspect 0017_login_email.up.sql, 0058_login_email_unique.up.sql, and later 20260714003099_auth_delivery_reports.up.sql.
- Stars/gifts/collectibles migrations identified: 0009_stars_ledger.up.sql, 0011_star_gifts.up.sql, 0089_star_gift_catalog.up.sql, 0090_star_gift_collectibles.up.sql, 0091_star_gift_prepaid_upgrade.up.sql, 0092_collectible_issuance_guard.up.sql, plus later 20260714003053 through 20260714003065 star-gift lifecycle/ledger/purchase/craft migrations.
- Key verified schema observations: migration 0009 creates per-user Stars balance and transaction ledger with non-negative balance check; its comments describe transactional debit with row locking in store layer. Migration 0011 creates received-gift instances with unique (owner_user_id, msg_id). Migration 0079 stores SHA-256 delivery key and HMAC-SHA-256 code fingerprint, not raw phone_code_hash; migration 0080 adds expiry and a pruning index. Migration 0090 explicitly says marketplace/transfer/auction/craft/TON state is intentionally absent from that schema. Migration 0092 guards published collectible revisions against edits/deletes and requires issuance to advance exactly once.
- Android paths verified in repository owpengram/owpengram-android-client: TMessagesProj/src/main/java/org/telegram/ui/LoginActivity.java, TMessagesProj/src/main/java/org/telegram/messenger/BuildVars.java, TMessagesProj/src/main/java/org/telegram/ui/Stars/StarsController.java, TMessagesProj/src/main/java/org/telegram/ui/Gifts/ResaleGiftsFragment.java, plus TMessagesProj/src/main/java/org/telegram/ui/Wallet/ and TMessagesProj/jni/gram-wallet/src/. Presence indicates UI/client source, not proof of successful compatibility with this server branch.
- cmd/walletminiapp/main.go describes itself as a bot-developer Mini App demo, does not write directly to telesrv stores, and constructs a process-local newWalletStore(); do not count it as the Veyra server-side marketplace or durable wallet ledger.
- No local checkout was available through the GitHub connector, so ChatGPT did not run git status, go test ./..., go build ./cmd/..., or Gradle. The latest remote CI remains the targeted successful run recorded above.