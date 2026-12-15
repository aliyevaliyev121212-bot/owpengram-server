# DeltaGram integration audit (2026-12-15)

Scope: compare DeltaGram `spivakkrytoi/deltagram` (branch `main`) with Veyra server `veyra/bootstrap`. This is an audit note only; no DeltaGram code has been copied.

## Verified overlap

Both projects already implement a substantial Star Gifts service: catalog loading and caching, catalog revisions, collectible previews, unique gifts, upgrades, purchases, resale/transfer, offers, auctions, withdrawals, saved gifts, and collections. Veyra's existing service is not a stub and should remain the source of truth.

Both projects also have a Stars ledger. Veyra's `internal/app/stars/service.go` explicitly includes device+IP anti-farm checks for starting grants and monthly claims, configurable thresholds, and withholding notifications. Preserve this protection; do not replace Veyra's Stars service with DeltaGram's.

## DeltaGram-only service methods found

- `CatalogAll(ctx)`: delegates to `store.CatalogAll`. This is a read-only all-catalog accessor. It is a possible low-risk candidate only if Veyra has a concrete caller requiring disabled/hidden catalog entries and the underlying store can implement the same semantics.
- `UpgradeAllOwned(ctx, userID, date)`: loops through up to 100 pages of a user's saved gifts, computes upgrade previews, and invokes a separately charged upgrade for each eligible gift. It stops on insufficient Stars and returns aggregate counts/spend. This is NOT a safe blind port: it can trigger many paid upgrades in one request, has per-item partial completion, and needs explicit confirmation/preview UX, rate limits, idempotency, and transaction/retry review before enabling.

## Client-side findings carried forward

The DeltaGram Android PR #1 contains music, chat statistics, and a plugin mechanism. Veyra already has `MusicPlayerService`, `MusicBrowserService`, and `ProfileMusicView`; adapt providers/lyrics into the existing player rather than transplanting a duplicate player stack. The plugin mechanism executes DEX/Python with ART hooks and must not be ported without a real sandbox and threat model. Chat statistics should be reviewed against Veyra's newer Telegram base before any file copy.

## Build and access status

- The Veyra Android repository is not included in the currently selected GitHub App repository access, so Android source edits and an APK build cannot be performed through this connection.
- The Veyra server repository is accessible; this audit branch was created from `veyra/bootstrap`.
- No APK has been built or tested as part of this audit.
- Never copy DeltaGram's `release.keystore`, secrets, bot tokens, or environment files.

## Next safe steps

1. Compare the exact store interfaces and migrations before considering `CatalogAll`.
2. Add tests before any new server behavior.
3. Keep Veyra's Stars anti-farm implementation unchanged.
4. Once Android repository access is available, adapt music/lyrics and chat statistics incrementally against Veyra's base; do not port the plugin runtime.
