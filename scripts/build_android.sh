#!/usr/bin/env bash
# Build the recorder APK. Paths are resolved from this repository, so it can be
# run from any directory on the host.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ANDROID_JAR="${ANDROID_JAR:-$ROOT/android-platform/android-34.jar}"

if ! command -v fyne-cross >/dev/null 2>&1; then
  echo "fyne-cross not found in PATH" >&2
  exit 1
fi
if ! command -v docker >/dev/null 2>&1; then
  echo "docker not found in PATH" >&2
  exit 1
fi
if [ ! -f "$ANDROID_JAR" ]; then
  echo "missing Android platform jar: $ANDROID_JAR" >&2
  echo "put Android 14 (API 34) android.jar at $ROOT/android-platform/android-34.jar" >&2
  echo "or run: bash $ROOT/scripts/fetch_android_jar.sh" >&2
  exit 1
fi

ANDROID_DIR="$(cd "$(dirname "$ANDROID_JAR")" && pwd)"
ANDROID_NAME="$(basename "$ANDROID_JAR")"

cd "$ROOT"

# 1. Compile the Go/Fyne app into a base APK with fyne-cross.
fyne-cross android \
  -arch arm64 \
  -name recorder \
  -app-id com.example.recorder \
  -env "GOPROXY=${GOPROXY:-https://goproxy.cn,direct}" \
  .

# 2. Repackage with our Java service, custom manifest (targetSdk 34) and
#    additional permissions.
docker run --rm \
  -v "$ROOT:/app" \
  -v "$ANDROID_DIR:/android-platform:ro" \
  -e "ANDROID_JAR=/android-platform/$ANDROID_NAME" \
  -w /app \
  fyneio/fyne-cross-images:android \
  bash /app/scripts/package_android.sh

echo "Built: $ROOT/build/recorder.apk"
