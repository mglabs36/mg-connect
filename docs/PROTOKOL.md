# Ağ protokolü (mgc/1)

## Keşif

- **mDNS:** `_mgconnect._tcp`, TXT alanları `id`, `name`, `os`.
- **UDP 47810** (Linux, Android): `{"mgc":1,"id":"…","name":"…","os":"linux","port":47810,"reply":true}`. `reply` doğruysa alıcı kendini tek hedefe tanıtır.

Keşif bilgisi güvenilir sayılmaz, kimliği TLS kanıtlar.

## Bağlantı

TCP 47810 (doluysa 47819'a kadar), TLS 1.3, ALPN `mgc/1`, iki tarafta da kendinden imzalı Ed25519 sertifikası. Kimlik: `base32(SHA-256("mgc-id1" | açık anahtar))`.

Her mesaj 4 baytlık uzunluk (büyük uçlu) ve JSON'dur. Eşleşmemiş cihazda sınır 16 KB, eşleşmişte 8 MB. İlk mesaj bağlantının türünü söyler:

- `{"k":"ctl","hello":{…}}`: denetim bağlantısı. Karşı taraf kendi `hello` bilgisini yollar.
- `{"k":"data","kind":"file|speed|cam","id":"…"}`: veri bağlantısı. Yalnızca eşleşmiş ve bağlı cihazdan kabul edilir.

Veri bağlantısını her zaman denetim bağlantısını kurmuş olan taraf açar. Diğer taraf isterse `dial` mesajı yollar. İki cihaz aynı anda ararsa kimliği küçük olanın bağlantısı kalır. 8 saniyede bir `ping` gider, 24 saniye sessizlikte bağlantı kapanır.

## Eşleştirme

Kodla:

```
A → B  pair.req     commit = H(nA, idA, idB)
B → A  pair.nonce   nB
A → B  pair.reveal  nA
iki tarafta kod = H(idA, idB, nA, nB) mod 10^6, iki kullanıcı da onaylar
A ↔ B  pair.confirm
```

QR: `mgconnect://pair?v=1&i=<kimlik>&s=<sır>&p=<kapı>&h=<adresler>`. Okuyan, TLS'te kimliği doğrular ve `pair.qr {HMAC(sır, okuyan | gösteren)}` yollar. Sır tek kullanımlık ve 3 dakika geçerlidir. Gösteren tarafta kullanıcı yine onaylar.

## Dosya aktarımı

1. Gönderen: `offer {kind, files:[{p: yol, s: boyut, m: değişme zamanı}]}`
2. Alan: `offer.ok` ya da `offer.no {err}`
3. Veri bağlantısında alan taraf ister: `{"i":dosya,"o":başlangıç}`. 16 istek önden gidebilir.
4. Gönderen: `{"err":""}`, ardından 256 KB'a kadar parçalar (4 bayt uzunluk + veri), 0 uzunluk, `{"sum":SHA-256}`
5. Alan: `{"end":"done"}` ya da `{"end":"failed","err":"…"}`

Özet dosyanın tamamınındır. Kaldığı yerden sürerken iki taraf da baştaki kısmı diskten okuyup özete katar. Tutmazsa yarım dosya silinir ve bir kez baştan istenir. Duraklatma, sürdürme ve iptal: `t.pause`, `t.resume`, `t.cancel`.

## Diğer mesajlar

| Mesaj | İçerik | İzin |
|---|---|---|
| `perms` | karşı tarafa verilen izinler | yok |
| `clip`, `text` | metin (en çok 256 KB) | `clipboard`, `text` |
| `notif`, `notif.gone` | anahtar, uygulama, başlık, metin | `notifications` |
| `req` / `res` | `{m, p}` / `{r, e}` | yönteme göre |
| `sync.index`, `sync.pull` | dosya listesi ve özetler / istenen yollar | `sync` |

`req` yöntemleri: `info.get`, `media.get`, `media.cmd`, `volume.get`, `volume.set`, `commands.list`, `commands.run`, `power.lock`, `power.screenOff`, `power.suspend`, `screen.get`, `presenter.key`.
