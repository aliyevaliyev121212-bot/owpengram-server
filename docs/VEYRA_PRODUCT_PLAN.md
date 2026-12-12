# VEYRA — product scope and implementation plan

## Product identity
- Product name: VEYRA
- Android application id: com.veyra.messenger
- Publisher/author: Veyra Team
- This is a standalone messenger. Telegram is used only by the planned Telegram bot for account-number issuance and verification; chats and account data belong to VEYRA.
- Keep all BlackGram repositories and services untouched.

## Release scope
The intended product scope includes:
- One-to-one chats, groups, channels, media, contacts, message search, calls and live streams.
- Bots and Mini Apps.
- User profiles, usernames, profile music and collectible profile items where supported by the client/server.
- A gift system with catalog, limited/numbered editions, rarity, ownership, transfer, collection display and marketplace listings.
- Stars-style in-app points/credits and a marketplace.
- A SUPER ADMIN control plane for user management, moderation, gift collections, issuance, marketplace controls and audit history.

## Gift administration requirements
- Admin can create a gift collection and define title, description, artwork, supply, rarity, edition numbering and optional attributes.
- Admin can issue gifts in batches (default batch size 50; configurable quantity).
- Batch issuance must be atomic or safely resumable; never silently create duplicates after a retry.
- Every gift has a stable ID, collection ID, edition number, owner, creation timestamp and immutable issuance record.
- Admin can pause issuance, hide a collection, revoke a listing, and inspect the audit trail.
- Gift transfer and marketplace listing are separate operations with explicit confirmation.
- Payment processing remains disabled until the owner explicitly authorizes a paid provider and any associated cost. Development/testing must support free, non-monetary test credits only.

## Security and operations
- SUPER ADMIN must be protected by strong authentication, session expiry and audit logging.
- Do not expose admin UI/API or database credentials publicly.
- Do not ship development login code (including 12345) in production.
- The Telegram issuance bot must enforce one Telegram account → one VEYRA virtual number → one VEYRA account, with unique allocation and one-time verification codes. These numbers are internal VEYRA identifiers, not telephone service.
- Secrets belong in the hosting provider's secret/environment manager, never in Git.
- PostgreSQL migrations and backups are required before public launch.

## Infrastructure constraint
The server's native client transport requires inbound TCP on port 2398. A host that only exposes HTTP web services is not sufficient for the native Android client. Media persistence also requires durable disk or S3-compatible object storage. Verify all ports, persistent storage and firewall rules before declaring deployment complete.

## Delivery sequence
1. Audit the exact server, Android client and giftpack source versions; identify which gift/NFT/marketplace pieces are implemented versus experimental or absent.
2. Implement and test gift catalog, batch issuance (50+), ownership, transfers, listings and admin controls against PostgreSQL.
3. Patch/rebrand Android client as VEYRA and connect it to the VEYRA server.
4. Implement Telegram bot number issuance and one-time login-code delivery; disable development OTP for production.
5. Deploy to a TCP-capable host with durable storage, locked-down admin access and database backups.
6. Build and test signed Android APK; run end-to-end tests before public release.

## Current status
This document records the agreed product scope. It is not evidence that these features have already been implemented or deployed. Each feature must be verified in source and tested before it is marked complete.
