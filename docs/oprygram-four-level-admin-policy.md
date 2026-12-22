# OpryGram four-level Admin policy

This document supersedes the earlier two-tier named-operator policy for the
four-level Admin design. Owner remains a separate, non-assignable role.

## Role hierarchy

- Owner: built-in break-glass operator. Full access to every current and future
  panel capability. Only Owner can create, disable, reset, promote, demote, or
  assign a level to operators.
- Admin Level 1: entry-level moderation and read access.
- Admin Level 2: regular moderation and gift-issuing access.
- Admin Level 3: advanced moderation and operational visibility.
- Admin Level 4: highest Admin tier, but still not Owner and never a route to
  Owner-only capabilities.

An Admin's effective permissions are the intersection of the selected level's
allowlist and any narrower per-operator restrictions set by Owner. A manually
submitted permission list must never widen the level's allowlist.

## Self-issued Stars limits

These are maximum amounts per individual self-grant operation, not balances,
purchase packages, or permission levels:

| Admin level | Maximum Stars in one self-grant |
| --- | ---: |
| Level 1 | 2,000 |
| Level 2 | 5,000 |
| Level 3 | 10,000 |
| Level 4 | 25,000 |

The backend must enforce the limit on every grant request. The UI limit is
informational only. A request above the operator's level limit is rejected.
Self-grants must be attributed to the authenticated operator and written to the
audit trail. The implementation must not infer an OpryGram user identity from
an operator username: a verified operator-to-user account link is required
before self-grant is enabled. Until that identity link exists, self-grant is
disabled rather than silently granting Stars to an arbitrary account.

## Permission progression

The levels are cumulative, with Owner able to narrow any individual operator:

### Level 1 — basic
- Read dashboard summary.
- Search and view accounts.
- Review reports and moderation cases.
- Freeze/unfreeze accounts with an audit reason.
- Self-grant Stars up to 2,000 per operation, once a verified account link exists.
- No operator management, profile/phone/credential edits, private message
  history, Premium, NFT, catalog editing, server settings, or global audit log.

### Level 2 — standard
Everything in Level 1, plus:
- Issue existing gifts from the approved gift catalog.
- View gift catalog and gift-pack contents.
- Expanded moderation actions that do not edit account identity or credentials.
- Self-grant Stars up to 5,000 per operation.

### Level 3 — advanced
Everything in Level 2, plus:
- Read operational statistics and moderation workload.
- Review account history needed for moderation, with sensitive/private content
  still separately gated.
- Handle escalated moderation cases and appeals.
- Self-grant Stars up to 10,000 per operation.

### Level 4 — senior Admin
Everything in Level 3, plus:
- Broad moderation queue access and review of Admin-level activity relevant
  to their own cases.
- Manage moderation assignments and resolve escalated cases.
- Self-grant Stars up to 25,000 per operation.

Level 4 does not manage other operators, change levels, grant permissions,
change server configuration, access secrets, alter verification configuration,
edit the Stars/gift catalog, issue verification marks, manage Premium or NFT,
change phone numbers, or grant itself Owner-only powers.

## Owner-only capabilities

Owner alone can:
- Change a user's phone number or assign a number.
- Grant/revoke the verified badge and manage verification settings.
- Grant/revoke Premium.
- Create, mint, transfer, or revoke NFT/collectible usernames.
- Create/edit/delete gift and Stars catalogs or packs.
- Grant unrestricted Stars, including self-grants.
- Create, disable, reset, promote, demote, and assign levels to Admins.
- Change server settings, environment secrets, deployment, and database
  configuration.
- Read the complete global audit log and manage all accounts and operators.

## Security and implementation requirements

1. Persist an explicit Admin level (1–4) on every named operator. Missing or
   invalid levels fail closed to Level 1 or deny access; never default to Owner.
2. Resolve effective permissions from the level on every authenticated API
   request, not only at login. Owner restrictions and demotions take effect on
   the next request.
3. The server must enforce both route permissions and the self-grant amount
   ceiling. Hiding controls in React is not authorization.
4. Reject wildcard permissions and all Owner-only permissions for named
   operators, including direct API requests.
5. Only Owner may create or edit operator records and levels. No Admin level,
   including Level 4, receives `admins.manage`.
6. Record actor, linked OpryGram account, amount, level, target, reason, and
   command ID for every Stars grant. Prevent duplicate command replay.
7. Add migration, API validation, session tests, route tests, Stars boundary
   tests (2,000/2,001; 5,000/5,001; 10,000/10,001; 25,000/25,001), and UI
   tests for level labels and hidden Owner-only sections.
8. Keep the Owner break-glass login separate from named Admin accounts.

## Current implementation status

This is the target policy, not a claim that the four-level feature is already
implemented or deployed. The existing two-tier allowlist and preset Stars
logic must be replaced together with the database model, operator API, Stars
grant handler, and frontend. Do not enable self-grants until verified operator
identity linking is implemented.
