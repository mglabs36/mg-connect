"""C arayüzünü ve QR kodlayıcıyı gerçek kitaplık üzerinden dener: python3 capi_test.py <libmgc.so>"""
import ctypes, json, sys, tempfile
L = ctypes.CDLL(sys.argv[1])
for f in ("MGCStart", "MGCCall", "MGCNextEvent"): getattr(L, f).restype = ctypes.c_void_p
L.MGCFree.argtypes = [ctypes.c_void_p]
def al(p):
    s = ctypes.string_at(p).decode(); L.MGCFree(p); return s
def cagir(**k): return json.loads(al(L.MGCCall(json.dumps(k).encode())))
d = tempfile.mkdtemp()
assert json.loads(al(L.MGCStart(json.dumps(dict(dataDir=d + "/d", downloadDir=d + "/in", name="Deneme 🎵", os="linux", port=-1, noUDP=True, loopback=True)).encode())))["ok"]
s = json.loads(al(L.MGCNextEvent(1000)))["state"]
assert s["self"]["name"] == "Deneme 🎵" and s["devices"] == []
assert not cagir(m="yok")["ok"]
try:
    import cv2, numpy as np
except ImportError:
    print("cv2 yok, QR okunmadı")
else:
    for n in (1, 14, 15, 60, 110, 130, 180, 210, 250, 300, 400):
        t = ("mgconnect://pair?v=1&i=" + "abcdefg234567" * 40)[:n]
        m = np.array([[255 * (c == "0") for c in r] for r in cagir(m="qr", text=t)["r"]], np.uint8)
        g = cv2.resize(np.pad(m, 4, constant_values=255), None, fx=8, fy=8, interpolation=cv2.INTER_NEAREST)
        o, _, _ = cv2.QRCodeDetector().detectAndDecode(g)
        assert o == t, (n, len(m), o)
    print("QR: bütün uzunluklar okundu")
L.MGCStop(); print("C arayüzü tamam")
