"""Bütün simgeleri tek çizimden üretir: python3 design/uret.py (rsvg-convert ve Pillow ister)"""
import json, os, subprocess
from pathlib import Path
from PIL import Image
D = Path(__file__).parent; K = D.parent

# İki uç birer cihaz, ortadaki düğüm aralarındaki ağ. Hat aynı zamanda bir M çizer.
YOL = "M296 700V424C296 330 408 300 462 376L512 446L562 376C616 300 728 330 728 424V700"
TANIM = """<linearGradient id="z" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#18224a"/><stop offset=".55" stop-color="#0c1126"/><stop offset="1" stop-color="#070914"/></linearGradient>
<radialGradient id="i" cx=".5" cy=".46" r=".52"><stop offset="0" stop-color="#4b5dff" stop-opacity=".42"/><stop offset="1" stop-color="#4b5dff" stop-opacity="0"/></radialGradient>
<linearGradient id="h" gradientUnits="userSpaceOnUse" x1="270" y1="520" x2="754" y2="520"><stop offset="0" stop-color="#1fb6ff"/><stop offset=".45" stop-color="#3f6bff"/><stop offset="1" stop-color="#a04bff"/></linearGradient>"""
SEMBOL = f"""<path d="{YOL}" fill="none" stroke="url(#h)" stroke-width="84" stroke-linecap="round" stroke-linejoin="round"/>
<circle cx="296" cy="706" r="74" fill="url(#h)"/><circle cx="296" cy="706" r="33" fill="#fff"/>
<circle cx="728" cy="706" r="74" fill="url(#h)"/><circle cx="728" cy="706" r="33" fill="#fff"/>
<circle cx="512" cy="452" r="50" fill="#fff"/>"""
def svg(ic, kutu="0 0 1024 1024"): return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{kutu}">\n<defs>{TANIM}</defs>\n{ic}\n</svg>\n'
KOSE = "M512 32C150 32 32 150 32 512S150 992 512 992 992 874 992 512 874 32 512 32Z"
kare = svg(f'<rect width="1024" height="1024" fill="url(#z)"/><rect width="1024" height="1024" fill="url(#i)"/>{SEMBOL}')
ana = svg(f'<path d="{KOSE}" fill="url(#z)"/><path d="{KOSE}" fill="url(#i)"/><path d="{KOSE}" fill="none" stroke="#fff" stroke-opacity=".09" stroke-width="6"/>{SEMBOL}')
tepsi = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22"><defs><style id="current-color-scheme" type="text/css">.ColorScheme-Text{{color:#232629}}</style></defs>
<g class="ColorScheme-Text" transform="translate(-.6 -.55) scale(.02265)"><path d="{YOL}" fill="none" stroke="currentColor" stroke-width="84" stroke-linecap="round" stroke-linejoin="round"/>
<path fill="currentColor" fill-rule="evenodd" d="M296 630a76 76 0 1 0 .1 0zm0 44a32 32 0 1 1-.1 0zM728 630a76 76 0 1 0 .1 0zm0 44a32 32 0 1 1-.1 0z"/></g></svg>
"""
def yaz(y, s): y = Path(y); y.parent.mkdir(parents=True, exist_ok=True); y.write_text(s, "utf-8")
def png(kaynak, boy, y):
    y = Path(y); y.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["rsvg-convert", "-w", str(boy), "-h", str(boy), "-o", y, kaynak], check=True)
yaz(D / "mg-connect.svg", ana); yaz(D / "mg-connect-kare.svg", kare); yaz(D / "mg-connect-sembol.svg", svg(SEMBOL, "190 270 644 540")); yaz(D / "mg-connect-symbolic.svg", tepsi)
for b in (16, 22, 24, 32, 48, 64, 128, 256, 512): png(D / "mg-connect.svg", b, K / f"linux/data/icons/hicolor/{b}x{b}/apps/org.mgconnect.App.png")
yaz(K / "linux/data/icons/hicolor/scalable/apps/org.mgconnect.App.svg", ana)
yaz(K / "linux/data/icons/hicolor/symbolic/apps/org.mgconnect.App-symbolic.svg", tepsi)
yaz(K / "linux/data/logo.svg", (D / "mg-connect-sembol.svg").read_text("utf-8"))
png(D / "mg-connect.svg", 1024, D / "mg-connect-1024.png")
# iOS: tek 1024'lük görsel, saydamlık yok
I = K / "ios/MGConnect/Assets.xcassets"; png(D / "mg-connect-kare.svg", 1024, I / "AppIcon.appiconset/AppIcon.png")
Image.open(I / "AppIcon.appiconset/AppIcon.png").convert("RGB").save(I / "AppIcon.appiconset/AppIcon.png", optimize=True)
bilgi = {"author": "xcode", "version": 1}
yaz(I / "Contents.json", json.dumps({"info": bilgi}))
yaz(I / "AppIcon.appiconset/Contents.json", json.dumps({"images": [{"filename": "AppIcon.png", "idiom": "universal", "platform": "ios", "size": "1024x1024"}], "info": bilgi}))
for o in (1, 2, 3): subprocess.run(["rsvg-convert", "-w", str(120 * o), "-o", (I / f"Logo.imageset").mkdir(parents=True, exist_ok=True) or I / f"Logo.imageset/logo@{o}x.png", D / "mg-connect-sembol.svg"], check=True)
yaz(I / "Logo.imageset/Contents.json", json.dumps({"images": [{"filename": f"logo@{o}x.png", "idiom": "universal", "scale": f"{o}x"} for o in (1, 2, 3)], "info": bilgi}))
# Android: uyarlanabilir simge (108 birimlik tuval, sembol ortadaki güvenli alanda)
R = K / "android/app/src/main/res"; A = 'xmlns:android="http://schemas.android.com/apk/res/android" xmlns:aapt="http://schemas.android.com/aapt"'
def daire(x, y, r): return f"M{x-r},{y}a{r},{r} 0 1,0 {2*r},0a{r},{r} 0 1,0 -{2*r},0"
def gecis(tur): return f'<aapt:attr name="android:{tur}"><gradient android:type="linear" android:startX="270" android:startY="520" android:endX="754" android:endY="520"><item android:offset="0" android:color="#1fb6ff"/><item android:offset=".45" android:color="#3f6bff"/><item android:offset="1" android:color="#a04bff"/></gradient></aapt:attr>'
def vektor(renkli, w, h, olcek, tx, ty, vw=108, vh=108):
    f = gecis("fillColor") if renkli else ""; s = gecis("strokeColor") if renkli else ""; fr = "" if renkli else ' android:fillColor="#fff"'; sr = "" if renkli else ' android:strokeColor="#fff"'
    uc = "".join(f'<path android:pathData="{daire(x,706,74)}{"" if renkli else daire(x,706,33)}" android:fillType="evenOdd"{fr}>{f}</path>' for x in (296, 728))
    if renkli: uc += "".join(f'<path android:pathData="{daire(x,706,33)}" android:fillColor="#fff"/>' for x in (296, 728)) + f'<path android:pathData="{daire(512,452,50)}" android:fillColor="#fff"/>'
    return f'<vector {A} android:width="{w}dp" android:height="{h}dp" android:viewportWidth="{vw}" android:viewportHeight="{vh}"><group android:scaleX="{olcek}" android:scaleY="{olcek}" android:translateX="{tx}" android:translateY="{ty}"><path android:pathData="{YOL}" android:strokeWidth="84" android:strokeLineCap="round" android:strokeLineJoin="round"{sr}>{s}</path>{uc}</group></vector>\n'
o = .084; yaz(R / "drawable/ic_launcher_foreground.xml", vektor(True, 108, 108, o, 54 - 512 * o, 54 - 541 * o)); yaz(R / "drawable/ic_launcher_monochrome.xml", vektor(False, 108, 108, o, 54 - 512 * o, 54 - 541 * o))
o = .0375; yaz(R / "drawable/ic_stat.xml", vektor(False, 24, 24, o, 12 - 512 * o, 12 - 541 * o, 24, 24)); yaz(R / "drawable/logo.xml", vektor(True, 120, 101, 1, -190, -270, 644, 540))
yaz(R / "drawable/ic_launcher_background.xml", f'<shape {A.split(" xmlns:aapt")[0]}><gradient android:angle="315" android:startColor="#18224a" android:centerColor="#0c1126" android:endColor="#070914"/></shape>\n')
u = f'<adaptive-icon {A.split(" xmlns:aapt")[0]}><background android:drawable="@drawable/ic_launcher_background"/><foreground android:drawable="@drawable/ic_launcher_foreground"/><monochrome android:drawable="@drawable/ic_launcher_monochrome"/></adaptive-icon>\n'
for n in ("ic_launcher", "ic_launcher_round"): yaz(R / f"mipmap-anydpi-v26/{n}.xml", u)
png(D / "mg-connect.svg", 512, D / "icons/android-512.png")
for b in (16, 32, 48, 180, 256): png(D / "mg-connect.svg", b, D / f"icons/{b}.png")
