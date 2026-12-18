#!/usr/bin/env bash
# audit_oprygram.sh - READ-ONLY repository audit. Does not change Git remotes or fetch.
# Usage:  ./audit_oprygram.sh /path/to/owpengram-server [/path/to/owpengram-android-client] [/path/to/exteraGram]
# Output: ./audit_out/*.txt  (every hit is file:line:text). Send the folder back to update AUDIT_OPRYGRAM.md.
set -u
SRV="${1:?path to server repo}"
AND="${2:-}"
EXT="${3:-}"
OUT="$(pwd)/audit_out"
mkdir -p "$OUT"

EXCL=(--exclude-dir=.git --exclude-dir=node_modules --exclude-dir=build --exclude-dir=.gradle \
      --exclude=go.sum --exclude=*.png --exclude=*.jpg --exclude=*.webp --exclude=*.tgs --exclude=*.so --exclude=*.zip)
g() { grep -rnIiE "${EXCL[@]}" "$@" 2>/dev/null; }

echo "== repo state ==" | tee "$OUT/00_state.txt"
for R in "$SRV" "$AND" "$EXT"; do
  [ -n "$R" ] && [ -d "$R/.git" ] && {
    echo "--- $R" ; git -C "$R" log -1 --format='%H %cd %s' ; git -C "$R" status --short | head -20
    echo "Git remotes (names only; URLs omitted to avoid exposing embedded credentials):" ; git -C "$R" remote ; } >> "$OUT/00_state.txt" 2>&1
done
# Strictly read-only: compare only an upstream remote/ref that already exists locally.
# Do not add remotes or fetch, because those operations modify the user's local Git metadata.
if git -C "$SRV" remote | grep -qx upstream && git -C "$SRV" show-ref --verify --quiet refs/remotes/upstream/main; then
  { echo "--- fork vs existing local upstream/main (ahead/behind; no fetch performed)"
    git -C "$SRV" rev-list --left-right --count HEAD...upstream/main
    git -C "$SRV" diff --stat HEAD...upstream/main | tail -30; } >> "$OUT/00_state.txt" 2>&1
else
  echo "Upstream comparison skipped: no pre-existing local upstream/main ref. No remote was added and no fetch was run." >> "$OUT/00_state.txt"
fi

echo "== branding ==" 
for R in "$SRV" "$AND"; do
  [ -z "$R" ] && continue
  n=$(basename "$R")
  g 'veyra'                 "$R" > "$OUT/10_veyra_$n.txt"
  g 'owpengram|owpen'       "$R" > "$OUT/11_owpengram_$n.txt"
  wc -l "$OUT/10_veyra_$n.txt" "$OUT/11_owpengram_$n.txt"
done
# Android identifiers that must NOT be blindly renamed
[ -n "$AND" ] && { g 'applicationId|app_name|<string name="AppName"' "$AND" --include=*.gradle --include=strings.xml --include=AndroidManifest.xml > "$OUT/12_android_ids.txt"; }

echo "== features (server) =="
cd "$SRV" || exit 1
g '\b(owner)\b'                                   . --include=*.go --include=*.sql --include=*.ts --include=*.tsx > "$OUT/20_owner.txt"
g '\b(admin|operator)s?\b.*(role|perm)'           . --include=*.go --include=*.sql > "$OUT/21_admin_rbac.txt"
g 'stars?_?(balance|transaction|ledger)|star_?balance|stars_status' . --include=*.go --include=*.sql > "$OUT/22_stars.txt"
g 'star_?gift|stargift|saved_?gift'               . --include=*.go --include=*.sql > "$OUT/23_gifts.txt"
g 'collectible|nft|unique_?gift|upgrade'          . --include=*.go --include=*.sql > "$OUT/24_nft.txt"
g 'marketplace|resale|market_?offer|craft'        . --include=*.go --include=*.sql > "$OUT/25_marketplace.txt"
g '\b(ban|banned|unban|freeze|frozen)\b'          . --include=*.go --include=*.sql > "$OUT/26_ban_freeze.txt"
g 'audit_?log|admin_?action|operator_?action|audit' . --include=*.go --include=*.sql > "$OUT/27_audit.txt"
g 'idempoten|on conflict|for update|isolation'    . --include=*.go --include=*.sql > "$OUT/28_idempotency_tx.txt"
g 'check *\(.*(>=|>) *0'                          . --include=*.sql > "$OUT/29_nonnegative_checks.txt"
wc -l "$OUT"/2?_*.txt

echo "== migrations / tests / sqlc =="
find . -name '*.sql' -not -path './.git/*' | sort > "$OUT/30_sql_files.txt"
find . -name '*_test.go' -not -path './.git/*' | sort > "$OUT/31_test_files.txt"
wc -l "$OUT/30_sql_files.txt" "$OUT/31_test_files.txt"
ls docs > "$OUT/32_docs_list.txt" 2>&1

echo "== security =="
{ echo 'Potential default-secret matches (file paths only; matching lines/values intentionally suppressed):'; grep -rnIlE "${EXCL[@]}" '12345|owpengram123|changeme|password *= *\"|secret *= *\"' . 2>/dev/null || true; } > "$OUT/40_default_secrets.txt"
g 'bcrypt|argon2|scrypt|pbkdf2|sha256\.Sum|md5\.'            . --include=*.go > "$OUT/41_password_hashing.txt"
g 'admins\.manage|server\.manage|accounts\.manage|RequirePerm|hasPermission|requirePermission' . --include=*.go --include=*.ts --include=*.tsx > "$OUT/42_rbac_checks.txt"
{ echo 'Admin secret configuration references (file paths only; values intentionally suppressed):'; grep -rnIlE "${EXCL[@]}" 'TELESRV_ADMIN_UI_PASSWORD|ADMIN_API_TOKEN|SESSION_KEY' . 2>/dev/null || true; } > "$OUT/43_admin_secrets.txt"
{ echo 'Potential key/token matches (file paths only; matching lines/values intentionally suppressed):'; grep -rnIlE "${EXCL[@]}" 'BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY|AKIA[0-9A-Z]{16}|sk-[A-Za-z0-9]{20,}' . 2>/dev/null || true; } > "$OUT/44_leaked_keys.txt"
git ls-files | grep -Ei '\.(pem|key|p12|jks|keystore)$|^\.env$' > "$OUT/45_tracked_secret_files.txt"
cat .gitignore > "$OUT/46_gitignore.txt"
g 'InsecureSkipVerify|math/rand"'                            . --include=*.go > "$OUT/47_risky_go.txt"

echo "== MTProto layers =="
g 'tlprofile'                         . --include=*.go -l > "$OUT/50_tlprofile_files.txt"
grep -E 'owpengram-td|iamxvbaba/td|gotd/td' go.mod > "$OUT/51_td_module.txt"
g 'const +Layer|LAYER *=|Layer *= *[0-9]{3}' . --include=*.go > "$OUT/52_layer_consts_server.txt"
[ -n "$AND" ] && g 'public static final int LAYER' "$AND" --include=TLRPC.java > "$OUT/53_layer_android.txt"

echo "== licenses =="
for R in "$SRV" "$AND" "$EXT"; do
  [ -z "$R" ] && continue
  n=$(basename "$R")
  { echo "--- $n"; find "$R" -maxdepth 3 \( -iname 'LICENSE*' -o -iname 'NOTICE*' -o -iname 'COPYING*' \) | grep -v '/.git/'
    for f in "$R"/LICENSE*; do [ -f "$f" ] && { echo "[$f]"; head -n 6 "$f"; }; done; } >> "$OUT/60_licenses.txt"
done
( cd "$SRV" && go list -m all 2>/dev/null | head -200 > "$OUT/61_go_modules.txt" )

echo "== exteraGram python plugins =="
[ -n "$EXT" ] && g 'chaquopy|python|plugin' "$EXT" --include=*.gradle --include=*.java --include=*.kt -l | head -80 > "$OUT/70_extera_plugins.txt"

echo "== build & test (real results only) =="
if command -v go >/dev/null; then
  go version                                  >  "$OUT/80_go_build.txt" 2>&1
  go build ./...                              >> "$OUT/80_go_build.txt" 2>&1; echo "go build exit=$?" >> "$OUT/80_go_build.txt"
  go vet ./...                                >  "$OUT/81_go_vet.txt"   2>&1; echo "go vet exit=$?"   >> "$OUT/81_go_vet.txt"
  go test ./... -count=1 -short               >  "$OUT/82_go_test.txt"  2>&1; echo "go test exit=$?"  >> "$OUT/82_go_test.txt"
else
  echo "go not installed - build/test NOT run" > "$OUT/80_go_build.txt"
fi
echo "Done. See $OUT"
