#!/usr/bin/env bash
# Ortak Go çekirdeğini Android için derler. Gradle derlemeden önce kendiliğinden çağırır.
# cekirdek.sh <çıktı klasörü> <en düşük API> <abi...>
set -euo pipefail
OUT="$1"; API="$2"; shift 2
K="$(cd "$(dirname "$0")/.." && pwd)/core"
[ -d "$K" ] || { echo "HATA: core klasörü yok. Projenin tamamı gerekli, yalnızca android klasörü yetmez."; exit 1; }
command -v go >/dev/null || export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
# GitHub'ın makinelerinde (Zipa da orada derler) Go araç klasöründe durabilir
command -v go >/dev/null || for d in $(ls -d "${RUNNER_TOOL_CACHE:-/opt/hostedtoolcache}"/go/*/*/bin 2>/dev/null | sort -V); do export PATH="$d:$PATH"; done
command -v go >/dev/null || { echo "HATA: Go kurulu değil (https://go.dev/dl)"; exit 1; }
SDK="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
NDK="${ANDROID_NDK_HOME:-$(ls -d "$SDK"/ndk/* 2>/dev/null | sort -V | tail -1)}"
[ -d "$NDK" ] || { echo "HATA: Android NDK bulunamadı. SDK Manager'dan NDK kur."; exit 1; }
BIN="$(ls -d "$NDK"/toolchains/llvm/prebuilt/*/bin | head -1)"
for ABI in "$@"; do
  case "$ABI" in
    arm64-v8a) A=arm64 T=aarch64-linux-android ;;
    armeabi-v7a) A=arm T=armv7a-linux-androideabi ;;
    x86_64) A=amd64 T=x86_64-linux-android ;;
    *) echo "HATA: $ABI desteklenmiyor"; exit 1 ;;
  esac
  mkdir -p "$OUT/$ABI"
  # 16 KB sayfa hizası Android 15+ cihazlar için gerekli
  (cd "$K" && CGO_ENABLED=1 GOOS=android GOARCH=$A GOARM=7 CC="$BIN/$T$API-clang" CGO_LDFLAGS="-Wl,-z,max-page-size=16384" \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -buildmode=c-shared -o "$OUT/$ABI/libmgc.so" ./capi)
  rm -f "${OUT:?}/${ABI:?}/libmgc.h"
done
