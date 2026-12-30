"""dene.sh için: Fedora gibi davranan mgc-cli. Eşleşmeyi onaylar, telefon hazır olunca dosya yollar."""
import json, os, subprocess, threading, time
G = "/tmp/mgc-goruntu"; f = open("/tmp/bilgisayar.txt", "w")
p = subprocess.Popen(["/tmp/mgc-cli", "-dir", f"/tmp/pc{os.getpid()}", "-name", "Fedora KDE", "-port", "47811", "-yes"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, env={**os.environ, "MGC_SCREEN": os.path.abspath("ekran.jpg")})
def cagir(**k): p.stdin.write(json.dumps(k) + "\n"); p.stdin.flush()
def gonder(d):
    while not os.path.exists(G + "/gonder"): time.sleep(.5)
    cagir(m="send", device=d, items=[{"path": "/tmp/Rapor 2026.pdf"}])
for s in p.stdout:
    d = json.loads(s)
    if d.get("type") != "state": f.write(s); f.flush()
    if d.get("type") == "paired":
        cagir(m="device.perms", device=d["device"], perms={k: True for k in ("commands", "power", "screen", "presenter", "clipboard")})
        cagir(m="settings", set={"commands": [{"id": "1", "name": "Yedek al", "cmd": "true", "confirm": True}]})
        threading.Thread(target=gonder, args=(d["device"],), daemon=True).start()
