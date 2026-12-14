#!/usr/bin/env python3
"""Build an Owpengram/VEXGRAM gift-pack ZIP from TelegramGiftsAssests.

The output uses the server's existing giftpack format. It imports base gifts;
collectible model/pattern/backdrop pools are intentionally not fabricated from
market-price data and must be authored separately in the admin panel/pack.
"""
from __future__ import annotations

import argparse
import json
import re
import sys
import time
import urllib.error
import urllib.request
import zipfile
from pathlib import Path
from typing import Any

BASE = "https://raw.githubusercontent.com/ssamy2/TelegramGiftsAssests/main"
CATALOG_URL = f"{BASE}/Gifts_Details.json"
MAX_PACK_BYTES = 30 * 1024 * 1024


def get_bytes(url: str) -> bytes:
    request = urllib.request.Request(url, headers={"User-Agent": "VEXGRAM-giftpack-import/1.0"})
    last_error: Exception | None = None
    for attempt in range(4):
        try:
            with urllib.request.urlopen(request, timeout=30) as response:
                return response.read()
        except (urllib.error.URLError, TimeoutError) as exc:
            last_error = exc
            time.sleep(1.0 + attempt)
    raise RuntimeError(f"download failed: {url}: {last_error}")


def slug(value: str) -> str:
    value = re.sub(r"[^a-z0-9]+", "-", value.lower()).strip("-")
    if not value or len(value) > 64:
        raise ValueError(f"unsupported gift slug: {value!r}")
    return value


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--gift", action="append", dest="gifts",
                        help="gift title to include; repeat to add several (default: Plush Pepe)")
    parser.add_argument("--all-upgraded", action="store_true",
                        help="include every entry in the source upgraded-gifts list")
    parser.add_argument("--stars", type=int, default=100,
                        help="VEXGRAM sale price in Stars for each imported gift (default: 100)")
    parser.add_argument("--convert-stars", type=int, default=0,
                        help="VEXGRAM conversion value in Stars (default: 0)")
    parser.add_argument("--output", default="vexgram-telegram-gifts.zip",
                        help="output ZIP path")
    args = parser.parse_args()

    if args.stars <= 0 or not 0 <= args.convert_stars <= args.stars:
        parser.error("--stars must be positive and --convert-stars must be between 0 and --stars")

    catalog = json.loads(get_bytes(CATALOG_URL))
    source_items = catalog.get("upgraded", [])
    by_title = {item.get("full_name"): item for item in source_items if item.get("full_name")}

    if args.all_upgraded:
        selected = source_items
    else:
        titles = args.gifts or ["Plush Pepe"]
        missing = [title for title in titles if title not in by_title]
        if missing:
            parser.error("gift title not found in upgraded catalog: " + ", ".join(missing))
        selected = [by_title[title] for title in titles]

    manifest: dict[str, Any] = {
        "pack_name": "VEXGRAM Telegram Gift Starter Catalog",
        "author": "VEXGRAM import tool",
        "description": "Base gift animations sourced from ssamy2/TelegramGiftsAssests. Prices are set locally in VEXGRAM Stars.",
        "gifts": [],
    }
    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    total_asset_bytes = 0

    with zipfile.ZipFile(output, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as archive:
        for item in selected:
            title = str(item["full_name"]).strip()
            short_name = str(item.get("short_name") or "").strip()
            if not re.fullmatch(r"[a-z0-9_]+", short_name):
                raise RuntimeError(f"invalid short_name for {title!r}: {short_name!r}")
            asset_path = f"assets/{short_name}.tgs"
            url = f"{BASE}/tgs/by_name/{short_name}.tgs"
            print(f"Downloading {title} ...", flush=True)
            data = get_bytes(url)
            if not data.startswith(b"\x1f\x8b"):
                raise RuntimeError(f"{title}: downloaded TGS is not gzip data")
            total_asset_bytes += len(data)
            if total_asset_bytes > MAX_PACK_BYTES:
                raise RuntimeError("selected animations exceed the 30 MiB safe pack limit; split the selection")
            archive.writestr(asset_path, data)
            manifest["gifts"].append({
                "id_slug": slug(title),
                "title": title,
                "stars": args.stars,
                "convert_stars": args.convert_stars,
                "base_animation": asset_path,
            })

        archive.writestr("pack.json", json.dumps(manifest, ensure_ascii=False, indent=2) + "\n")

    print(f"Created {output} with {len(selected)} gifts ({total_asset_bytes:,} bytes of TGS assets).")
    print("Upload this ZIP in Admin → StarGift Catalog → Import Pack, preview it, then import selected gifts.")
    print("Source note: the upstream README says its assets are free to use, but this is not a formal license file. Confirm redistribution rights before publishing. This imports VEXGRAM catalog items, not on-chain TON NFTs or Telegram-owned assets.")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        raise SystemExit(1)
