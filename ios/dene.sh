#!/usr/bin/env bash
# Simülatörde uçtan uca deneme (Mac ister): çekirdeği ve uygulamayı derler, bu Mac'te sahte bir bilgisayar açar, ekran görüntülerini alır.
set -euo pipefail
cd "$(dirname "$0")"; G=/tmp/mgc-goruntu; mkdir -p "$G"
bash zipa-once.sh iphonesimulator; xcodegen generate
(cd ../core && go build -o /tmp/mgc-cli ./cmd/mgc-cli)
SIM=$(xcrun simctl list devices available -j | python3 -c 'import json,sys;print([d["udid"] for k,v in json.load(sys.stdin)["devices"].items() if "iOS" in k for d in v if d["name"].startswith("iPhone") and "Pro" in d["name"]][-1])')
xcrun simctl boot "$SIM" || true; xcrun simctl bootstatus "$SIM" -b >/dev/null
xcrun simctl spawn "$SIM" defaults write -g AppleLanguages -array tr; xcrun simctl spawn "$SIM" defaults write -g AppleLocale tr_TR
xcodebuild -project MGConnect.xcodeproj -scheme MGConnect -destination "id=$SIM" -derivedDataPath /tmp/dd CODE_SIGNING_ALLOWED=NO ARCHS="$(uname -m)" EXCLUDED_ARCHS= MARKETING_VERSION=7.8.9 build-for-testing -quiet
head -c 30000000 /dev/urandom > "/tmp/Rapor 2026.pdf"
head -c 60000000 /dev/urandom > "/tmp/Arka plan.zip"
head -c 600000000 /dev/urandom > "/tmp/Giden 1.mov"; head -c 500000000 /dev/urandom > "/tmp/Giden 2.mov"
python3 -u bilgisayar.py & P=$!
K=0; xcodebuild -project MGConnect.xcodeproj -scheme MGConnect -destination "id=$SIM" -derivedDataPath /tmp/dd CODE_SIGNING_ALLOWED=NO ARCHS="$(uname -m)" EXCLUDED_ARCHS= test-without-building 2>&1 | grep -vE '^\s*$' | tee /tmp/xc.txt | tail -60 || K=$?
D=$(find "$HOME/Library/Developer/CoreSimulator/Devices/$SIM/data/Containers/Data/Application" -name 'Rapor 2026.pdf' 2>/dev/null | head -1)
grep DURUM /tmp/xc.txt || true; kill $P 2>/dev/null || true; cat /tmp/bilgisayar.txt | cut -c1-300 | tail -30
[ -n "$D" ] && cmp "$D" "/tmp/Rapor 2026.pdf" && echo "Dosya iPhone'a eksiksiz geldi"
exit $K
