#!/usr/bin/env bash
# Ortak Go çekirdeğini iPhone için derler. Zipa, Xcode'dan önce kendiliğinden çalıştırır.
# Simülatör için: bash zipa-once.sh iphonesimulator
set -euo pipefail
B="$(cd "$(dirname "$0")" && pwd)"; SDKLER="${*:-iphoneos}"; K="$B/../core"
if [ ! -d "$K/mgc" ]; then
  # Zipa'ya yalnızca ios klasörü verilmişse çekirdek depodan alınır
  echo "core klasörü yok, GitHub'dan alınıyor"; G="$(mktemp -d)"
  git clone -q --depth 1 https://github.com/mglabs36/mg-connect "$G/mg"; K="$G/mg/core"
fi
export PATH="$PATH:/usr/local/go/bin:/opt/homebrew/bin:/usr/local/bin"
if ! command -v go >/dev/null; then
  # GitHub'ın makinelerinde Go araç klasöründe hazır durur, yoksa Homebrew kurar
  for d in $(ls -d "${RUNNER_TOOL_CACHE:-/Users/runner/hostedtoolcache}"/go/*/*/bin 2>/dev/null | sort -V); do export PATH="$d:$PATH"; done
  command -v go >/dev/null || brew install --quiet go
fi
go version
for SDK in $SDKLER; do
  case "$SDK" in
    iphoneos) HEDEF=arm64-apple-ios17.0 ISLEMCI=arm64 ;;
    iphonesimulator)
      # Simülatör, üzerinde çalıştığı Mac'in işlemcisini kullanır
      if [ "$(uname -m)" = x86_64 ]; then HEDEF=x86_64-apple-ios17.0-simulator ISLEMCI=amd64; else HEDEF=arm64-apple-ios17.0-simulator ISLEMCI=arm64; fi ;;
    *) echo "HATA: bilinmeyen SDK $SDK"; exit 1 ;;
  esac
  YOL="$(xcrun --sdk "$SDK" --show-sdk-path)"; CLANG="$(xcrun --sdk "$SDK" --find clang)"; mkdir -p "$B/Cekirdek/$SDK"
  (cd "$K" && CGO_ENABLED=1 GOOS=ios GOARCH=$ISLEMCI CC="$CLANG" CGO_CFLAGS="-isysroot $YOL -target $HEDEF" CGO_LDFLAGS="-isysroot $YOL -target $HEDEF" \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -buildmode=c-archive -o "$B/Cekirdek/$SDK/libmgc.a" ./capi)
  ls -lh "$B/Cekirdek/$SDK/libmgc.a"
done
