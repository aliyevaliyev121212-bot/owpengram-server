# VEYRA Android branding and dependency audit

Date: 2026-12-12
Source inspected: upstream `owpengram/owpengram-android-client`.
This is a source review only; no build or runtime validation was performed.

## Branding that must be replaced

The default Android string resources still identify the product as OwpenGram. The base resource file contains the app name, beta name, login/code copy, welcome text, contact permission copy, notification text, invite/share copy and many other visible references. Replacing only the launcher label is insufficient.

The resource file also contains references to Telegram domains, Telegram Premium, Telegram translation links and Telegram-specific feature names. These need a deliberate product-by-product decision: remove/replace where they expose the upstream identity, but do not blindly rewrite protocol or compatibility strings that may be required by the upstream network stack.

## Release manifest and Google dependencies

The inspected release manifest still declares Firebase Messaging receiver/service and Google measurement components, and contains an upstream Google Maps API key. These must be reviewed before shipping VEYRA:
- remove Firebase/measurement declarations if those dependencies are not used by the VEYRA build;
- do not reuse upstream API keys; provision a VEYRA-owned key with Android package and signing-certificate restrictions if Maps is retained;
- check every manifest flavor (debug, release, standalone, Huawei) rather than editing only the main manifest;
- inspect all checked-in `google-services.json` files and remove them from VEYRA if Firebase is not part of the chosen push design.

## Push notification decision

The source comments state that the upstream fork does not operate its own FCM push infrastructure and keeps MTProto alive in the background. VEYRA should not assume FCM push is ready. For production, choose and test one supported push design (self-hosted push gateway/FCM, or a documented persistent connection strategy with Android background restrictions understood). This choice must match the VEYRA server and hosting capabilities.

## Build and signing

- Base app ID is configured by `APP_PACKAGE` in Gradle properties; use `com.veyra.messenger` in the VEYRA Android fork.
- Debug and standalone variants append suffixes; validate the final package IDs for all build variants.
- The upstream build configuration contains default/example signing values. Generate a new VEYRA upload/release keystore, keep it outside Git, and store its password only in protected CI secrets or local untracked configuration.
- The default string resources include many upstream brand mentions; create a systematic resource audit before APK release.

## Not done

No upstream repository was modified. No Android fork was created. No credentials, API keys or signing keys were copied into the VEYRA repository. No APK was built or tested.
