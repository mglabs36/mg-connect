#!/usr/bin/env bash
# Açık bir öykünücüde (emülatör) uçtan uca deneme. Bu makinede sahte bir bilgisayar (mgc-cli) çalışır.
# dene.sh <apk> <mgc-cli> <görüntü klasörü>
set -euo pipefail
APK="$1"; CLI="$2"; O="$3"; mkdir -p "$O"
adb install -r -g "$APK"; adb shell settings put global window_animation_scale 0; adb shell settings put global transition_animation_scale 0; adb shell settings put global animator_duration_scale 0
head -c 25000000 /dev/urandom > "/tmp/Rapor 2026.pdf"
adb logcat -c; python3 "$(dirname "$0")/bilgisayar.py" "$CLI" "$O" || { adb logcat -d | grep -E 'AndroidRuntime|mgconnect|GoLog' | tail -60; exit 1; }
