#!/bin/bash
# Run inside the iDroid macOS guest; use the repository's actual build scripts.
set -euo pipefail
cd /work/workspace
out="$PWD/build/mac-helpers"
mkdir -p "$out"
xcodebuild -version
# The guest also has an iPhone SDK. Plain swiftc in the original scripts
# needs the macOS SDK selected explicitly, just like the first Xcode probe.
export SDKROOT="$(/usr/bin/xcrun --sdk macosx --show-sdk-path)"
mkdir -p build/guest-bin
cat > build/guest-bin/swiftc <<'SH'
#!/bin/sh
exec /usr/bin/xcrun --sdk macosx swiftc -sdk "$SDKROOT" "$@"
SH
cat > build/guest-bin/clang <<'SH'
#!/bin/sh
exec /usr/bin/xcrun --sdk macosx clang -isysroot "$SDKROOT" "$@"
SH
cat > build/guest-bin/xcrun <<'SH'
#!/bin/sh
exec /usr/bin/xcrun --sdk macosx "$@"
SH
chmod +x build/guest-bin/*
export PATH="$PWD/build/guest-bin:$PATH"
for folder in caltool simtool haptictool computer-use; do
  bash "$folder/build.sh"
  mkdir -p "$out/$folder"
  case "$folder" in
    caltool) app=CalTool.app ;;
    simtool) app=SimTool.app ;;
    haptictool) app=HapticTool.app ;;
    computer-use) app='Alma Computer Use.app' ;;
  esac
  test -f "$folder/$app/Contents/Info.plist"
  cp -R "$folder/$app" "$out/$folder/"
done
for arch in arm64 amd64; do
  build/tools/activity-helpers -out "$out/activity-helpers/$arch" -arch "$arch" -macos 12.0
done
# A missing app or activity binary is an error, not an optional fallback.
for arch in arm64 amd64; do
  for helper in alma-ocr alma-input-monitor alma-browser-tab; do
    test -s "$out/activity-helpers/$arch/$helper"
    test -s "$out/activity-helpers/$arch/$helper.swift"
  done
done
