# Geliştirici rehberi

## Çekirdek

```bash
cd core
go test ./mgc -race            # MGC_BIG=1 ile 5 GB'lık dosya da denenir
go build -o /tmp/mgc-cli ./cmd/mgc-cli
```

`mgc-cli` arayüzsüz bir cihazdır. Telefonsuz deneme için: `/tmp/mgc-cli -name Deneme -os ios -yes`. Standart girdiden çekirdek çağrısı alır, örneğin `{"m":"state"}`.

## Uygulamalar

- **Fedora:** `cmake -S linux -B build && cmake --build build && ./build/mg-connect`
- **Android:** `cd android && ./gradlew assembleDebug`. Çekirdek `cekirdek.sh` ile kendiliğinden derlenir.
- **iPhone:** Mac'te `cd ios && bash zipa-once.sh iphonesimulator && xcodegen generate`. Uçtan uca deneme: `bash dene.sh`.
- **Simgeler:** `python3 design/uret.py`

## Yeni özellik ekleme

1. Uzaktan istekse adını ve iznini `core/mgc/features.go` içindeki `methodPerm` tablosuna ekle. Tabloda olmayan istek reddedilir.
2. Platform kodunda `host` olayını karşıla (`linux/src/host.cpp`).
3. Yeteneği `caps` listesine yaz, arayüz düğmeyi buna göre gösterir.
4. `core_test.go` içine izinsiz çalışmadığını gösteren bir sınama ekle.

## Otomatik derleme

Her gönderimde `.github/workflows/derle.yml` çekirdeği sınar, Fedora 44 ve 45 için RPM üretip uygulamayı gerçek D-Bus ve Avahi ile dener, Android'i 10 ve 15 öykünücülerinde, iPhone'u simülatörde çalıştırır.

## Kitaplıklar

| Kitaplık | Lisans | Nerede |
|---|---|---|
| Go standart kütüphanesi | BSD-3-Clause | çekirdek |
| Qt 6, KGuiAddons | LGPL | Fedora (sistemden) |
| AndroidX, Compose, CameraX, kotlinx | Apache-2.0 | Android |
| ZXing Android Embedded | Apache-2.0 | Android, QR okuma |
