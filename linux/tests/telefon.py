"""Bilgisayar uygulamasını bir telefon gibi kullanır: eşleşir, dosya yollar, bilgi ister. Uygulamadaki sorulara bildirim yerine D-Bus'tan değil
çekirdeğin ekrandaki düğmelerine karşılık gelen xdotool tıklamalarıyla yanıt verilir."""
import json, os, subprocess, sys, threading, time, queue
cli, port, out = sys.argv[1], int(sys.argv[2]), sys.argv[3]
p = subprocess.Popen([cli, "-dir", "/tmp/telefon", "-name", "Mahsun'un iPhone'u", "-os", "ios"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
olay, yanit, durum = queue.Queue(), queue.Queue(), {}
def oku():
    for s in p.stdout:
        d = json.loads(s)
        if "type" not in d: yanit.put(d)
        elif d["type"] == "state": durum.update(d["state"])
        else: olay.put(d)
threading.Thread(target=oku, daemon=True).start()
def cagir(**k):
    p.stdin.write(json.dumps(k) + "\n"); p.stdin.flush(); return yanit.get(timeout=90)
def iste(**k):
    r = cagir(**k); assert r["ok"], (k, r); return r.get("r")
def bekle(tur, sn=20):
    s = time.time()
    while time.time() - s < sn:
        try: d = olay.get(timeout=1)
        except queue.Empty: continue
        if d["type"] == tur: return d
    raise SystemExit(f"{tur} gelmedi")
def goruntu(ad): subprocess.run(["import", "-window", "root", f"{out}/{ad}.png"], check=True)
def onayla():
    """Açık sorunun birincil düğmesine klavyeyle değil fareyle basar: düğme, iletişim kutusunun sağ altındadır"""
    time.sleep(1.2)
    from PIL import Image
    subprocess.run(["import", "-window", "root", "/tmp/g.png"], check=True); im = Image.open("/tmp/g.png").convert("RGB"); w, h = im.size
    # Birincil düğmenin mavi-mor geçişi, karartılmış arka planda yalnızca kutuda bu parlaklıktadır
    n = [(x, y) for y in range(0, h, 3) for x in range(0, w, 3) if (lambda r, g, b: b > 225 and 40 < r < 130 and 55 < g < 110)(*im.getpixel((x, y)))]
    assert n, "onay düğmesi ekranda yok"
    x, y = sum(a for a, _ in n) // len(n), sum(b for _, b in n) // len(n)
    subprocess.run(["xdotool", "mousemove", str(x), str(y), "click", "1"], check=True)
pc = iste(m="peer.add", host="127.0.0.1", port=port)
iste(m="pair.start", device=pc); s = bekle("prompt")["prompt"]; assert len(s["code"]) == 6
iste(m="prompt.answer", answer={"id": s["id"], "ok": True})
time.sleep(1.5); goruntu("linux-eslesme"); onayla(); bekle("paired"); print("eşleşti")
time.sleep(1)
bilgi = iste(m="remote", device=pc, method="info.get"); print("bilgi", bilgi); assert bilgi["total"] > 0 and "Fedora" in bilgi["system"]
r = cagir(m="remote", device=pc, method="power.lock"); assert not r["ok"] and "izin" in r["e"], r
r = cagir(m="remote", device=pc, method="media.get"); print("medya", r); assert r["ok"]
print("ses", cagir(m="remote", device=pc, method="volume.get"))
v = os.urandom(40_000_000); open("/tmp/tatil videosu.mp4", "wb").write(v)
iste(m="send", device=pc, items=[{"path": "/tmp/tatil videosu.mp4"}]); time.sleep(1.5); goruntu("linux-dosya"); onayla()
e = bekle("transfer.end", 40); assert e["state"] == "done", e
yer = subprocess.run("find /tmp/ev -name 'tatil videosu.mp4'", shell=True, capture_output=True, text=True).stdout.strip()
assert yer and open(yer, "rb").read() == v; print("dosya geldi:", yer)
print("hız", iste(m="speed", device=pc))
p.stdin.close(); p.wait(10)
