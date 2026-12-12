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


## Gemini — first read-only audit report (2026-12-12)

- **Role / task:** Initial read-only feature-coverage audit of the Veyra server and Android client. Gemini reported that it had no authenticated direct checkout/API access to the private Veyra server branch or Android repository during this first pass. No files were modified by Gemini.
- **Files and exact paths inspected/referenced by Gemini:** Shared protocol: `docs/AI-COLLABORATION.md`. Server references were upstream/project entry points `cmd/telesrv`, `cmd/owpengram-ctl`, `.env.example`, and `owpengram-td`; Gemini could not verify these against the private `veyra/bootstrap` checkout. Android references: `settings.gradle`, modules `:TMessagesProj`, `:TMessagesProj_App`, `:TMessagesProj_AppHuawei`, `:TMessagesProj_AppHockeyApp`, `:TMessagesProj_AppStandalone`, `:TMessagesProj_AppTests`, `:jlatexmath`, and `build-android.bat`.
- **Findings (Gemini's evidence level):** No Veyra module was confirmed complete by Gemini in this first pass. Private/group chats — unverified; voice/video calls — unverified; groups/channels — unverified; bots — unverified; Stars/internal economy — unverified; NFT/gifts/collectibles — unverified; marketplace — unverified; profiles/settings — unverified; media/files/cloud — unverified; SMS registration/login — unverified. This means “not verified by Gemini”, not proof that the code is absent.
- **Tests run and results:** Gemini did not run `go test`, CI, or Gradle builds in that read-only audit. No full server or Android build result was supplied.
- **Risks / dependencies:** Exact implementation coverage requires authenticated inspection of the Veyra server branch and Android repository, code-path evidence, and tests. Do not infer production readiness from directory names or upstream Telegram functionality.
- **Next handoff:** Gemini should repeat the audit with authenticated read access, list exact Veyra-branch file paths for each of the 10 modules, distinguish UI/client wiring from backend implementation, and propose patches only after reporting evidence. Keep this audit read-only until reviewed.

## ChatGPT — independently refreshed repository checkpoint (2026-12-12)

- **Server branch:** `veyra/bootstrap`; current GitHub branch HEAD: `1213ee8361078cf65c3d22a30e859f51381021ae` (`docs: add shared Veyra AI collaboration handoff`). Previous commits include `1b7ed50`, `1305573`, `cf41534`, `2d97d7d`.
- **Working-tree status:** GitHub's repository API exposes committed refs and files, not an uncommitted local working tree. Therefore `git status` cannot be truthfully reported from this remote inspection; run `git status --short --branch` in the actual checkout.
- **Latest CI:** GitHub Actions run `48950069692` on HEAD `1213ee8` — success. It ran `go test ./internal/config`, `go test ./internal/app/stars`, `go test ./internal/app/stargifts`, `go test ./internal/app/premium`, `go test ./internal/admin ./internal/adminapi`, and `go test ./internal/store/postgres`. This is targeted CI, not `go test ./...` and not a full application build. Previous run `48949716749` also succeeded on `1b7ed50`.
- **Android:** Repository `owpengram/owpengram-android-client` was readable. Its `settings.gradle` includes `:TMessagesProj`, `:TMessagesProj_App`, `:TMessagesProj_AppHuawei`, `:TMessagesProj_AppHockeyApp`, `:TMessagesProj_AppStandalone`, `:TMessagesProj_AppTests`, and `:jlatexmath`; no Gradle build was run in this inspection.
- **Server code-path inventory (presence is not proof of completeness):** messages `internal/app/messages`; dialogs `internal/app/dialogs`; communities `internal/app/communities`; calls `internal/app/groupcalls`, `internal/rpc/phone_calls.go`, `internal/sfu`; bots `internal/app/bots`, `internal/botapi`, `internal/rpc/bots.go`; Stars `internal/app/stars`, `internal/domain/stars.go`, `internal/store/stars.go`; gifts `internal/app/stargifts`, giftpack and `internal/rpc/payments_star_gift_unique.go`; profiles/settings `internal/app/users`, `internal/app/privacy`, `internal/rpc/users.go`; media/storage `internal/app/files`, `internal/store/media.go` and S3 configuration; auth/OTP `internal/app/auth`, `internal/otpdelivery`, `internal/config/config.go`. Marketplace full buy/sell/trade lifecycle remains unverified.
- **Current 10-module status (conservative):** chats — server foundations present, end-to-end client integration unverified; calls — code paths present, end-to-end operation unverified; groups/channels — communities/dialog foundations present, completeness unverified; bots — server components present, complete bot platform unverified; Stars — service/domain/store and targeted tests present, product flow unverified; NFT/gifts — gift components and admin/API tests present, collectible ownership/transfer flow unverified; marketplace — not confirmed end-to-end; profiles/settings — server components present, Android wiring unverified; media/cloud — file/media and S3 components present, production cloud flow unverified; SMS auth — auth/OTP components present, SMS provider delivery and complete registration flow unverified.
- **Deployment constraint:** Deployment is not approved or completed. Messaging server requires a dedicated empty PostgreSQL database; do not run messaging-server migrations against the existing Veyra provisioning database.
