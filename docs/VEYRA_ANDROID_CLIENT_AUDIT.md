# VEYRA Android client source audit

Audit date: 2026-12-12
Upstream inspected: `owpengram/owpengram-android-client`
Target fork for future changes: `aliyevaliyev121212-bot/owpengram-android-client` (not yet confirmed to exist)
This is a source inspection, not a successful Android build or device test.

## Confirmed project structure

- Android app module: `TMessagesProj_App`; shared application code: `TMessagesProj`.
- Current upstream Gradle properties identify the app as `com.owpengram.messenger`, version 13.2.1 / code 7291.
- The application module sets `applicationId = APP_PACKAGE`; the build plugin reads this from Gradle properties, so VEYRA can use `com.veyra.messenger` without renaming every Java package.
- Debug adds `.beta` to the application ID; standalone adds `.web`. The ordinary release variant uses the base package.
- Minimum Android SDK is 23; target SDK is 36; compile SDK is 36.
- The app has a large native build (JNI/NDK, CMake and WebRTC/VoIP components), so a successful APK build needs the matching Android SDK, NDK and CMake toolchain and substantial build resources.

## Confirmed reusable gift UI/code

- The upstream client already contains a substantial gift presentation and interaction surface: `GiftSheet.java`, gift profile components and `GiftAuctionController.java`.
- This is a useful starting point for the VEYRA gifts and collectible screens; it is not proof that every VEYRA server endpoint or marketplace workflow is already connected.
- The server-side source audit separately confirmed resale listing, resale purchase, transfer and auction RPC/store paths. Client-to-server compatibility still needs end-to-end verification.

## Branding/build changes required

1. Change `APP_PACKAGE` to `com.veyra.messenger` in the VEYRA Android fork's Gradle properties.
2. Set app display name, launcher icon and notification branding to VEYRA.
3. Keep internal Java namespace/package names unchanged initially to minimize risky mass refactoring.
4. Verify debug/release/standalone application IDs after the change; avoid shipping a `.beta` or `.web` ID accidentally.
5. Replace the upstream example release signing credentials/keystore with a newly generated VEYRA signing key stored outside GitHub. Never publish a release signed with a publicly known/default key.
6. Set VEYRA server endpoints and Telegram-number bridge configuration through a controlled build configuration; do not hardcode secrets in the APK.
7. Audit push delivery, media storage, deep links, OAuth/login remnants and all Telegram-branded links before calling the client independent.

## Current blocker and next steps

- No user-owned Android fork has been confirmed. Do not write to the upstream `owpengram` repository.
- Once the user-owned fork exists, port the package/branding changes there, then build the release variant and test install/registration/chat/gifts against the VEYRA server.
- The server's marketplace and auction APIs need client integration and explicit disabled-payment behavior until payments are authorized.
- No APK has been built or tested as part of this audit.
