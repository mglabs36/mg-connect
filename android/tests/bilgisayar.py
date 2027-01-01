import hashlib, json, os, queue, re, subprocess, sys, threading, time
cli, out = sys.argv[1], sys.argv[2]
P = "com.mglabs.mgconnect"
p = subprocess.Popen([cli, "-dir", f"/tmp/pc{os.getpid()}", "-name", "Fedora KDE"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, env={**os.environ, "MGC_SCREEN": os.path.abspath("ios/ekran.jpg")})
olay, yanit, durum, ilk = queue.Queue(), queue.Queue(), {}, queue.Queue()
def oku():
    for s in p.stdout:
        d = json.loads(s)
        if "type" not in d: yanit.put(d)
        elif d["type"] == "ready": ilk.put(d)
        elif d["type"] == "state": durum.update(d["state"])
        else: olay.put(d)
threading.Thread(target=oku, daemon=True).start()
def cagir(**k): p.stdin.write(json.dumps(k) + "\n"); p.stdin.flush(); return yanit.get(timeout=60)
def iste(**k): r = cagir(**k); assert r["ok"], (k, r); return r.get("r")
def bekle(tur, sn=40):
    s = time.time()
    while time.time() - s < sn:
        try: d = olay.get(timeout=1)
        except queue.Empty: continue
        if d["type"] == tur: return d
    cek("hata"); raise SystemExit(f"{tur} gelmedi")
def adb(*a): return subprocess.run(["adb", *a], capture_output=True, text=True, timeout=90).stdout
def cek(ad): open(f"{out}/android-{ad}.png", "wb").write(subprocess.run(["adb", "exec-out", "screencap", "-p"], capture_output=True).stdout)
def agac():
    for _ in range(4):
        adb("shell", "uiautomator", "dump", "/sdcard/u.xml"); s = adb("shell", "cat", "/sdcard/u.xml")
        if "<node" in s: return s
        time.sleep(1)
    return ""
def bas(m, sn=25, kaydir=False):
    s = time.time()
    while time.time() - s < sn:
        x = re.search(r'(?:text|content-desc)="[^"]*' + re.escape(m) + r'[^"]*"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', agac())
        if x: a, b, c, d = map(int, x.groups()); adb("shell", "input", "tap", str((a + c) // 2), str((b + d) // 2)); time.sleep(1); return
        if kaydir: adb("shell", "input", "swipe", "500", "1500", "500", "700", "200")
        time.sleep(1)
    cek("hata"); print(agac()[:3000]); raise SystemExit(f"ekranda yok: {m}")
def var(m): return m in agac()

kapi = ilk.get(timeout=10)["port"]
# Android 10'da önceki sürümün gizli eşitleme klasöründeki dosya görünür yere taşınmalı
api = int(adb("shell", "getprop", "ro.build.version.sdk")); GIZLI = f"/sdcard/Android/data/{P}/files/Eşitleme"; ES = "/sdcard/Download/MG Connect/Eşitleme" if api == 29 else GIZLI; PES = f"/tmp/pc{os.getpid()}/sync"
if api == 29: adb("shell", f"mkdir -p '{GIZLI}/alt' && echo eski > '{GIZLI}/alt/eski not.txt'")
adb("shell", "am", "start", "-W", "-n", f"{P}/com.mgconnect.app.MainActivity"); time.sleep(4); cek("bos")
# Öykünücü, üzerinde çalıştığı bilgisayara 10.0.2.2 adresinden ulaşır. QR kodunun bağlantısı aynen kullanılır.
u = iste(m="pair.qr.show")["url"]; u = re.sub(r"&h=.*", "&h=10.0.2.2", u).replace(f"&p={kapi}", f"&p={kapi}")
adb("shell", f"am start -a android.intent.action.VIEW -d '{u}'"); time.sleep(2); bas("Eşleştir")
s = bekle("prompt")["prompt"]; iste(m="prompt.answer", answer={"id": s["id"], "ok": True}); tel = bekle("paired")["device"]; print("QR ile eşleşti")
iste(m="device.perms", device=tel, perms={k: True for k in ("commands", "power", "screen", "presenter", "clipboard", "notifications")})
iste(m="settings", set={"commands": [{"id": "1", "name": "Yedek al", "cmd": "true", "confirm": True}]})
time.sleep(3); cek("ana"); adb("shell", "settings put system font_scale 1.3"); time.sleep(3); cek("buyuk-yazi"); adb("shell", "settings put system font_scale 1.0"); time.sleep(3); b = iste(m="remote", device=tel, method="info.get"); print("bilgi", b); assert b["total"] > 0
bas("Fedora KDE"); time.sleep(1); cek("paylas"); bas("Kumanda"); time.sleep(4); assert var("Deneme Parçası"); cek("kumanda")
bas("Ekran"); bas("Ekran görüntüsü al"); time.sleep(3); cek("ekran")
bas("Bilgi"); bas("Testi başlat"); time.sleep(9); cek("bilgi")
# Bilgisayardan telefona dosya
iste(m="send", device=tel, items=[{"path": "/tmp/Rapor 2026.pdf"}]); time.sleep(2); cek("dosya"); bas("Kabul et")
e = bekle("transfer.end", 60); assert e["state"] == "done", e; time.sleep(3)
h = adb("shell", "sha256sum '/sdcard/Download/MG Connect/Rapor 2026.pdf'").split(); assert h and h[0] == hashlib.sha256(open("/tmp/Rapor 2026.pdf", "rb").read()).hexdigest(), h; print("dosya İndirilenler'e eksiksiz geldi")
# Dosya doğrudan son yerine inmeli, uygulamanın alanından kopyalanmamalı
assert ".mgconnect-parts" in adb("shell", "ls -a '/sdcard/Download/MG Connect'") and ".mgconnect-parts" not in adb("shell", f"ls -a /sdcard/Android/data/{P}/files/gelen"), "kopyalayarak alıyor"; print("kopyasız indi")
if os.environ.get("BUYUK"):
    # Boş alanın yarısından büyük dosya: iki kat yer gerekseydi sığmazdı
    bos = iste(m="remote", device=tel, method="info.get")["free"]; n = int(bos * .6)
    with open("/tmp/Buyuk film.mkv", "wb") as f: f.truncate(n); f.write(os.urandom(5_000_000)); f.truncate(n)
    iste(m="send", device=tel, items=[{"path": "/tmp/Buyuk film.mkv"}]); time.sleep(2); bas("Kabul et"); e = bekle("transfer.end", 400); assert e["state"] == "done", e
    time.sleep(3); b = adb("shell", "stat -c %s '/sdcard/Download/MG Connect/Buyuk film.mkv'").strip(); assert int(b) == n, b
    print(f"boş alan {bos / 1e9:.1f} GB iken {n / 1e9:.1f} GB dosya sığdı"); adb("shell", "rm '/sdcard/Download/MG Connect/Buyuk film.mkv'"); os.remove("/tmp/Buyuk film.mkv")
# Telefondan bilgisayara, paylaş menüsünden
q = adb("shell", "content query --uri content://media/external/downloads --projection _id:_display_name"); i = re.search(r"_id=(\d+), _display_name=Rapor", q); assert i, q
adb("shell", f"am start -a android.intent.action.SEND -t application/pdf --eu android.intent.extra.STREAM content://media/external/downloads/{i[1]} --grant-read-uri-permission -n {P}/com.mgconnect.app.MainActivity"); time.sleep(2); cek("gonder"); bas("Fedora KDE")
s = bekle("prompt")["prompt"]; iste(m="prompt.answer", answer={"id": s["id"], "ok": True}); e = bekle("transfer.end", 60); assert e["state"] == "done", e
assert open(e["path"], "rb").read() == open("/tmp/Rapor 2026.pdf", "rb").read(); print("telefondan gelen dosya eksiksiz")
# Arka planda bağlantı ve bildirim aktarımı
adb("shell", "cmd notification allow_listener " + P + "/com.mgconnect.app.NotifListener"); adb("shell", "input", "keyevent", "HOME"); time.sleep(100)
assert next(d for d in durum["devices"] if d["id"] == tel)["connected"], "arka planda koptu"; print("arka planda bağlı kaldı")
adb("shell", "am", "start", "-n", f"{P}/com.mgconnect.app.MainActivity"); time.sleep(2); bas("İzinler", kaydir=False); bas("Telefon bildirimlerini alma"); time.sleep(2); adb("shell", "input", "keyevent", "HOME"); time.sleep(1)
adb("shell", "cmd notification post -S bigtext -t 'Deneme başlığı' etiket 'Bildirim metni'"); n = bekle("notif"); print("bildirim", n["title"], "/", n["text"]); assert n["title"] == "Deneme başlığı"
adb("shell", "am", "start", "-n", f"{P}/com.mgconnect.app.MainActivity"); time.sleep(1); adb("shell", "input", "keyevent", "BACK"); time.sleep(1); bas("Aktarımlar"); cek("aktarimlar"); bas("Ayarlar"); cek("ayarlar")
v = re.search(r"versionName=(\S+)", adb("shell", "dumpsys", "package", P))[1]; adb("shell", "input", "swipe", "500", "1500", "500", "200", "150"); adb("shell", "input", "swipe", "500", "1500", "500", "200", "150"); time.sleep(1); assert var("MG Connect " + v), v; print("ekrandaki sürüm doğru:", v)
for _ in range(3): adb("shell", "input", "swipe", "500", "600", "500", "1700", "150")
bas("Gerçek siyah"); bas("Cihazlar"); cek("siyah"); bas("Ayarlar"); bas("Açık"); bas("Cihazlar"); cek("acik")
# Klasör eşitleme: iki cihazda açılır, iki yöne de dosya konur
bas("Fedora KDE"); bas("Bilgi"); bas("İzinler"); bas("Klasör eşitleme"); adb("shell", "input", "keyevent", "BACK"); time.sleep(1); bas("Fedora KDE"); time.sleep(1); assert var("Fedora KDE cihazında da"), "eksik izin söylenmiyor"
os.makedirs(PES, exist_ok=True); open(PES + "/bilgisayardan.txt", "w").write("merhaba telefon"); iste(m="device.perms", device=tel, perms={"sync": True})
def oku_tel(a): return adb("shell", f"cat '{ES}/{a}' 2>/dev/null").strip()
def olana(f, ad, sn=40):
    s = time.time()
    while time.time() - s < sn:
        if f(): return round(time.time() - s)
        time.sleep(1)
    cek("hata"); print(adb("shell", f"ls -laR '{ES}' '{GIZLI}'"), subprocess.run(["ls", "-laR", PES], capture_output=True, text=True).stdout); raise SystemExit("eşitlenmedi: " + ad)
def oku_pc(a): return open(f"{PES}/{a}").read().strip() if os.path.exists(f"{PES}/{a}") else ""
olana(lambda: oku_tel("bilgisayardan.txt") == "merhaba telefon", "bilgisayardan telefona")
if api == 29: olana(lambda: oku_pc("alt/eski not.txt") == "eski", "önceki sürümün dosyası"); assert "eski not" not in adb("shell", f"ls '{GIZLI}/alt'"); print("eski eşitleme dosyası taşındı")
adb("shell", f"echo 'merhaba pc' > '{ES}/telefondan.txt'"); sn = olana(lambda: oku_pc("telefondan.txt") == "merhaba pc", "telefondan bilgisayara", 45); time.sleep(1); cek("esitleme")
# Uygulama ekranda değilken de sürmeli
adb("shell", "input", "keyevent", "HOME"); time.sleep(3); open(PES + "/arkada.txt", "w").write("arkada"); iste(m="sync.now", device=tel); olana(lambda: oku_tel("arkada.txt") == "arkada", "arka planda")
print(f"eşitleme iki yönde çalıştı, klasör {ES}, telefondaki dosya {sn} sn'de kendiliğinden gitti")
print("Android sınaması tamam"); p.kill()
