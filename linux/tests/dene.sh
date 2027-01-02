#!/usr/bin/env bash
# Kurulu uygulamayı gerçek D-Bus ve Avahi ile, sahte bir telefona karşı dener. Ekran görüntülerini $1 klasörüne bırakır.
# Kök yetkisiyle, tek kullanımlık bir kapsayıcıda çalıştırılmak içindir.
set -euo pipefail
O="$1"; CLI="$2"; mkdir -p "$O" /run/dbus; export HOME=/tmp/ev XDG_RUNTIME_DIR=/tmp/xdg LANG=tr_TR.UTF-8
mkdir -p "$HOME" "$XDG_RUNTIME_DIR"; chmod 700 "$XDG_RUNTIME_DIR"
pgrep -x dbus-daemon >/dev/null || dbus-daemon --system --fork
pgrep -x avahi-daemon >/dev/null || avahi-daemon -D --no-chroot --no-drop-root || avahi-daemon -D
Xvfb :9 -screen 0 1280x860x24 -noreset > /dev/null 2>&1 & sleep 1; export QT_FORCE_STDERR_LOGGING=1 DISPLAY=:9 QT_QPA_PLATFORM=xcb QT_QUICK_BACKEND=software
eval "$(dbus-launch --sh-syntax)"
mg-connect > "$O/uygulama.txt" 2>&1 & A=$!
sleep 6
kill -0 $A 2>/dev/null || { K=0; wait $A || K=$?; echo "Uygulama kapandı, kod $K"; cat "$O/uygulama.txt"; exit 1; }
ss -ltnp | grep mg-connect
echo "== Avahi yayını"; timeout 8 avahi-browse -rtp _mgconnect._tcp | tee "$O/avahi.txt"; grep -q '"os=linux"' "$O/avahi.txt"
P=$(ss -ltnp | sed -n 's/.*:\([0-9]*\) .*"mg-connect".*/\1/p' | head -1)
python3 "$(dirname "$0")/telefon.py" "$CLI" "$P" "$O"
# Simge menüsündeki işler: bilinmeyen ad dahil hiçbiri uygulamayı düşürmez
for i in settings transfers pair clipboard sync bilinmeyen; do timeout 10 mg-connect --do "$i"; sleep 1; kill -0 $A; done
kill $A; wait $A 2>/dev/null || true
echo "== Ekran görüntüleri"
( "$CLI" -dir /tmp/telefon -name "Deneme iPhone'u" -os ios -yes < /dev/null > /dev/null 2>&1 & echo $! > /tmp/cli.pid )
printf 'Name: mg-connect\nVersion:        9.9.9\n' > /tmp/yeni.spec
sleep 1; MGC_UPDATE_URL=file:///tmp/yeni.spec MGC_SHOTS="$O" timeout 60 mg-connect >> "$O/uygulama.txt" 2>&1; kill "$(cat /tmp/cli.pid)"
ls "$O"; if grep -E 'qrc:.*(Error|error|undefined|Cannot|Unable|is not)' "$O/uygulama.txt"; then echo "Arayüzde hata var"; exit 1; fi
grep -rqs "notifiedVersion=9.9.9" "$HOME/.config" && echo "yeni sürüm bulundu"
