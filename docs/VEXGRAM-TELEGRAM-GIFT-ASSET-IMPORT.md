# VEXGRAM: importing Telegram gift artwork

This repository already has a gift-pack upload/preview/import workflow
(`Admin → Gifts → Gift Packs`). This helper creates a compatible ZIP from the
public `ssamy2/TelegramGiftsAssests` dataset.

## Quick start (Termux / Linux)

```bash
python tools/gifts/build_telegram_gift_pack.py --gift "Plush Pepe" --stars 100
```

To prepare the complete upgraded-gift base catalog:

```bash
python tools/gifts/build_telegram_gift_pack.py --all-upgraded --stars 100
```

The tool downloads only the selected base `.tgs` animations and writes
`vexgram-telegram-gifts.zip`. It does not download the entire upstream asset
repository. The ZIP is kept below the server's 32 MiB upload limit.

Then open the VEXGRAM admin panel:
1. Open **Gifts → Gift Packs**.
2. Upload the ZIP and preview it.
3. Import the selected gifts. Use a dry-run first if the panel offers it.

## Important data boundaries

- The `--stars` value is a VEXGRAM-local price chosen by the operator. Upstream
  TON market prices are deliberately not converted into Stars.
- This first importer adds base gift catalog entries and their TGS animations.
  It does **not** invent collectible model/pattern rarity weights or backdrop
  colors. Those pools must be added from verified source metadata before an
  upgraded collectible can be published.
- These entries are VEXGRAM catalog items. They are not Telegram-owned gifts,
  not proof of Telegram ownership, and not TON on-chain NFTs. TON minting and
  marketplace settlement require a separate contract/wallet integration.
- The upstream asset repository's README states its assets are free to use;
  verify the current upstream terms and any underlying artwork rights before
  public/commercial distribution.

Source:
- https://github.com/ssamy2/TelegramGiftsAssests
- https://github.com/ssamy2/TelegramGifts
- Server gift-pack format: `internal/app/giftpack/manifest.go`
