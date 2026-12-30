#!/usr/bin/env bash
# Download Android 14 (API 34) android.jar into android-platform/.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT/android-platform"
OUT="$OUT_DIR/android-34.jar"
URL="https://dl.google.com/android/repository/platform-34-ext7_r03.zip"
EXPECTED_SHA256="6cea1df3efb77103ac3e2beb9bf4718964b0e0869ab16d39d29d5cbae1c147ad"

if [ -f "$OUT" ]; then
  echo "already exists: $OUT"
  exit 0
fi

mkdir -p "$OUT_DIR"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "Downloading $URL"
curl -fL "$URL" -o "$TMP/platform-34.zip"

if command -v python3 >/dev/null 2>&1; then
  python3 - "$TMP/platform-34.zip" "$OUT" <<'PY'
import sys, zipfile
src, dst = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(src) as z:
    names = [n for n in z.namelist() if n.endswith("/android.jar")]
    if not names:
        raise SystemExit("android.jar not found in " + src)
    with open(dst, "wb") as f:
        f.write(z.read(names[0]))
PY
elif command -v unzip >/dev/null 2>&1; then
  unzip -p "$TMP/platform-34.zip" android-34/android.jar > "$OUT"
else
  echo "need python3 or unzip to extract android.jar" >&2
  exit 1
fi

if [ ! -s "$OUT" ]; then
  echo "failed to extract android.jar" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$OUT" | awk '{print $1}')"
  if [ "$actual" != "$EXPECTED_SHA256" ]; then
    echo "warning: android.jar checksum differs" >&2
    echo "  expected: $EXPECTED_SHA256" >&2
    echo "  actual:   $actual" >&2
  fi
fi

echo "Android platform jar: $OUT"
