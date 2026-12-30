#!/usr/bin/env bash
set -euo pipefail

ANDROID_JAR="${ANDROID_JAR:-/android-platform/android-34.jar}"
APK="${APK:-fyne-cross/dist/android-arm64/recorder.apk}"
OUT="${OUT:-build/recorder.apk}"
WORK="$(mktemp -d /tmp/recorder-pkg.XXXXXX)"
trap 'rm -rf "$WORK"' EXIT

cd /app

# build-tools binaries (zipalign, aapt) link against libc++ from the NDK.
export LD_LIBRARY_PATH="/usr/local/android_sdk/ndk-bundle/toolchains/llvm/prebuilt/linux-x86_64/lib64:${LD_LIBRARY_PATH:-}"

if [ ! -f "$ANDROID_JAR" ]; then
  echo "android.jar not found: $ANDROID_JAR" >&2
  exit 1
fi
if [ ! -f "$APK" ]; then
  echo "fyne-cross apk not found: $APK" >&2
  exit 1
fi

mkdir -p "$WORK"/{javastub,classes,dex,apk/fyne,apk/lib/arm64-v8a}

# 1. Extract the base classes.dex (Fyne's GoNativeActivity etc.) and the Go
#    native library from the fyne-cross APK.
unzip -o -q "$APK" classes.dex lib/arm64-v8a/librecorder.so -d "$WORK/apk/fyne"

# 2. Compile a compile-time stub of Fyne's GoNativeActivity. It is only used on
#    javac/d8's classpath and is not packaged into the APK.
javac -source 8 -target 8 -Xlint:-options \
  -bootclasspath "$ANDROID_JAR" \
  -d "$WORK/javastub" \
  android/stub/org/golang/app/GoNativeActivity.java
jar cf "$WORK/javastub.jar" -C "$WORK/javastub" .

# 3. Compile the recorder Java classes.
javac -source 8 -target 8 -Xlint:-options \
  -bootclasspath "$ANDROID_JAR" \
  -classpath "$WORK/javastub.jar" \
  -d "$WORK/classes" \
  android/src/com/example/recorder/RecorderActivity.java \
  android/src/com/example/recorder/RecorderService.java

# 4. Dex only our classes into classes2.dex.
d8 --release --min-api 26 \
  --lib "$ANDROID_JAR" \
  --classpath "$WORK/javastub.jar" \
  --output "$WORK/dex" \
  "$WORK"/classes/com/example/recorder/*.class
cp "$WORK/dex/classes.dex" "$WORK/apk/classes2.dex"

# 5. Compile resources and link the custom manifest (targetSdk 34).
aapt2 compile --dir android/res -o "$WORK/apk/res.zip"
aapt2 link -o "$WORK/apk/base.apk" \
  -I "$ANDROID_JAR" \
  --manifest android/AndroidManifest.xml \
  --min-sdk-version 26 \
  --target-sdk-version 34 \
  "$WORK/apk/res.zip"

# 6. Assemble the final APK contents.
cp "$WORK/apk/fyne/classes.dex" "$WORK/apk/classes.dex"
cp "$WORK/apk/fyne/lib/arm64-v8a/librecorder.so" "$WORK/apk/lib/arm64-v8a/librecorder.so"
cd "$WORK/apk"
zip -q base.apk classes.dex classes2.dex lib/arm64-v8a/librecorder.so

# 7. Align and sign.
if [ ! -f /app/android/debug.keystore ]; then
  keytool -genkeypair \
    -keystore /app/android/debug.keystore \
    -alias recorder \
    -keyalg RSA -keysize 2048 -validity 10000 \
    -storepass android -keypass android \
    -dname "CN=Recorder Debug,O=Recorder,C=CN"
fi
zipalign -f -p 4 base.apk aligned.apk
mkdir -p /app/build
apksigner sign \
  --ks /app/android/debug.keystore \
  --ks-pass pass:android \
  --key-pass pass:android \
  --out "/app/$OUT" \
  aligned.apk

echo "=== verify ==="
apksigner verify --verbose "/app/$OUT"
aapt dump badging "/app/$OUT" | head -30
echo "APK: /app/$OUT"
