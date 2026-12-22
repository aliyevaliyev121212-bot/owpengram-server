# OpryGram Owner and Admin roles

OpryGram has one separate Owner role and four named Admin levels. The
four-level policy, Stars self-grant ceilings, cumulative permissions, and
security requirements are defined in
[oprygram-four-level-admin-policy.md](oprygram-four-level-admin-policy.md).

## Owner

The built-in break-glass operator (`owpengram`) is the Owner. Configure
`TELESRV_ADMIN_UI_PERMISSIONS=*` for that login. Owner retains complete
access to the console and all current and future capabilities.

Only Owner can manage operator accounts and assign Admin levels. Owner-only
features include phone-number changes, verification badges, Premium, NFT
usernames, gift/catalog administration, unrestricted Stars, server settings,
deployment, secrets, and the complete audit log.

Keep the built-in Owner credential private. Never create named operator
accounts with wildcard access.

## Admin levels

Named operators must have an explicit level from 1 through 4. Their effective
permissions are the intersection of the level's server-side allowlist and any
narrower restrictions set by Owner. A named operator cannot gain Owner
permissions by editing a request, selecting every checkbox, or changing their
own level.

Self-grant ceilings are 2,000 / 5,000 / 10,000 / 25,000 Stars for levels 1 / 2
/ 3 / 4 respectively. Self-grants remain disabled until a verified link
between the operator login and an OpryGram user account exists. The backend,
not the UI, enforces these ceilings and audits every grant.

## Deployment status

The four-level policy is the implementation target. Do not treat this document
as proof that the database migration, route enforcement, Stars self-grant
identity link, frontend, or deployment is complete. Those components must be
implemented and tested together before enabling the feature.
