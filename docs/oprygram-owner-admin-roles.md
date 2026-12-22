# OpryGram Owner and Admin roles

This fork keeps OwpenGram's existing admin console. OpryGram uses a strict two-tier policy:

## Owner

The built-in break-glass operator (owpengram) is the Owner. Configure
TELESRV_ADMIN_UI_PERMISSIONS=* for that login. Owner retains the complete
console, including operator management, server settings, audit history,
Premium, NFT usernames, catalog management, gifts, Stars, and all future
permissions.

Keep the built-in Owner credential private. Do not create named operator
accounts with wildcard access.

## Admin

Named operator accounts are limited to this exact allowlist:

- dashboard.read — dashboard overview.
- accounts.read — find and view accounts.
- accounts.freeze — ban/unban (freeze/unfreeze) accounts only; no profile, phone, credential, or account-setting edits.
- moderation.review — review reports and moderation cases.
- stars.grant — grant Stars without Premium management.
- stargifts.read — view the gift catalog.
- stargifts.issue — issue an existing Star Gift without editing/importing the catalog.

New named operators start with this Admin preset. Owner may narrow it further.
The server filters named-account permissions on every request, so legacy
accounts cannot retain old broad grants after this policy is deployed.
Owner-only permissions and wildcard access are not assignable to named
operators. The browser also omits the Full access switch.

## Explicitly Owner-only

Named Admin accounts cannot manage operators, server settings, global audit
logs, Premium plans/refunds, NFT usernames, StarGift catalog contents or packs,
bots, channels, arbitrary account/profile fields, messages, storage purges,
broadcast sending, verification configuration, ratings adjustments, or future
permissions not added to the Admin allowlist.

This is enforced by the server, not just by hiding menu entries.
