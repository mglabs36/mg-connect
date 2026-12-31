"""dene.sh için: Fedora gibi davranan mgc-cli. Eşleşmeyi onaylar, telefon hazır olunca dosya yollar."""
import filecmp, glob, json, os, socket, subprocess, threading, time
G = "/tmp/mgc-goruntu"; f = open("/tmp/bilgisayar.txt", "w")
p = subprocess.Popen(["/tmp/mgc-cli", "-dir", f"/tmp/pc{os.getpid()}", "-name", "Fedora KDE", "-port", "47811"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, env={**os.environ, "MGC_SCREEN": os.path.abspath("ekran.jpg")})
def cagir(**k): p.stdin.write(json.dumps(k) + "\n"); p.stdin.flush()
def var(a): return os.path.exists(f"{G}/{a}")
def boru(a, b):
    """Telefonun bağlantısını taşır; gönderme denemelerinde saniyede 10 MB ile sınırlar (vasat bir Wi-Fi)"""
    try:
        t = time.time(); n = 0
        while v := a.recv(65536):
            if yavas.is_set(): # kısa uyku yerine takvime göre bekler, macOS kısa uykuları uzatır
                if time.time() - t - n / 10e6 > .2: t = time.time(); n = 0
                n += len(v); g = t + n / 10e6 - time.time()
                if g > .02: time.sleep(g)
            b.sendall(v)
    except OSError: pass
    for x in (a, b):
        try: x.shutdown(socket.SHUT_RDWR)
        except OSError: pass
yavas = threading.Event()
def izle():
    son = 0
    while True:
        time.sleep(1)
        if var("deneme1"): yavas.set()
        for t in durum.get("transfers", []):
            if t["name"].startswith("Giden") and time.time() - son > 10: son = time.time(); print("ILERLEME:", t["name"], t["state"], t["done"] // 10**6, "MB", round(t["speed"] / 1e6, 1), "MB/sn", flush=True)
durum = {}
threading.Thread(target=izle, daemon=True).start()
def vekil():
    s = socket.create_server(("127.0.0.1", 47812))
    while True:
        a, _ = s.accept(); b = socket.create_connection(("127.0.0.1", 47811))
        for x in ((a, b), (b, a)): threading.Thread(target=boru, args=x, daemon=True).start()
threading.Thread(target=vekil, daemon=True).start()
def onayla(s):
    time.sleep(40 if var("deneme1") and not var("deneme2") else 1.5); cagir(m="prompt.answer", answer={"id": s["id"], "ok": True})
def gonder(d):
    while not os.path.exists(G + "/gonder"): time.sleep(.5)
    cagir(m="send", device=d, items=[{"path": "/tmp/Rapor 2026.pdf"}])
    while not os.path.exists(G + "/gonder2"): time.sleep(.5)
    print("ARKA PLAN: bağlantı", bagli.get(d)); cagir(m="send", device=d, items=[{"path": "/tmp/Arka plan.zip"}])
    while not var("esitle"): time.sleep(.5)
    es = glob.glob(os.path.expanduser("~/Library/Developer/CoreSimulator/Devices/*/data/Containers/Data/Application/*/Documents/E*itleme"))[0]; pc = f"/tmp/pc{os.getpid()}/sync"; os.makedirs(pc, exist_ok=True)
    open(es + "/iphonedan.txt", "w").write("bir"); open(pc + "/bilgisayardan.txt", "w").write("iki"); cagir(m="device.perms", device=d, perms={"sync": True})
    while not (os.path.exists(pc + "/iphonedan.txt") and os.path.exists(es + "/bilgisayardan.txt")): time.sleep(.5)
    print("AKTARIM EŞİTLEME: iki yönde geldi", open(pc + "/iphonedan.txt").read(), open(es + "/bilgisayardan.txt").read(), flush=True); open(f"{G}/esitlendi", "w").close()
bagli = {}
for s in p.stdout:
    d = json.loads(s)
    if d.get("type") == "state": durum.update(d["state"]); bagli.update({x["id"]: x["connected"] for x in d["state"]["devices"]})
    else: f.write(s); f.flush()
    if d.get("type") == "prompt": print("SORU:", d["prompt"]["kind"], d["prompt"].get("text", ""), flush=True); threading.Thread(target=onayla, args=(d["prompt"],), daemon=True).start()
    if d.get("type") == "transfer.end" and d["name"].startswith("Giden"):
        n = d["name"][6]; ayni = d["state"] == "done" and filecmp.cmp(d["path"], "/tmp/" + d["name"], shallow=False)
        print("AKTARIM GÖNDERME:", d["name"], d["state"], "içerik aynı" if ayni else "İÇERİK FARKLI", "uygulama arkada" if not var("one" + n) else "uygulama öne gelmişti", flush=True)
        if ayni: open(f"{G}/alindi{n}", "w").close()
    elif d.get("type") == "transfer.end": print("AKTARIM:", d["name"], d["state"], "uygulama hâlâ arkada" if os.path.exists(G + "/gonder2") and not os.path.exists(G + "/arkada-bitti") else "", flush=True)
    if d.get("type") == "paired":
        cagir(m="device.perms", device=d["device"], perms={k: True for k in ("commands", "power", "screen", "presenter", "clipboard")})
        cagir(m="settings", set={"commands": [{"id": "1", "name": "Yedek al", "cmd": "true", "confirm": True}]})
        threading.Thread(target=gonder, args=(d["device"],), daemon=True).start()
