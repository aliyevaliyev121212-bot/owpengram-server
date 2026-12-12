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
