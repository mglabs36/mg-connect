# Mimari

```
 iPhone (SwiftUI)     Android (Kotlin)      Fedora (Qt 6)
      | C                  | JNI                 | C
      +--------------------+---------------------+
                core/capi  (JSON çağrı ve olay)
                core/mgc   (Go, yalnızca standart kütüphane)
      keşif · TLS 1.3 · eşleştirme · izinler · aktarım · eşitleme
```

## Neden bu teknolojiler

- **Go çekirdek:** TLS 1.3, Ed25519 ve ağ standart kütüphanede var, dış bağımlılık yok. Aynı kod üç platform için kitaplık olarak derleniyor. Protokol tek yerde yazıldığı için platformlar arasında uyumsuzluk çıkmıyor.
- **Yerel arayüzler:** Paylaş menüsü, ön plan servisi, sistem tepsisi ve arka plan görevleri platforma özgüdür. Ortak bir arayüz aracı bunların çoğunu yine yerel kodla yazdırırdı.
- **Qt 6:** Plasma'nın kendi kitaplığı. Wayland'de pano erişimi KDE'nin `KSystemClipboard` sınıfıyla sağlanıyor.

## Çekirdek ile arayüz

Arayüz `{"m":"ad", ...}` çağrısı yapar, `{"ok":..,"r":..,"e":..}` alır. Olaylar `MGCNextEvent` ile okunur. `state` olayı arayüzün göstereceği her şeyi içerir, bu yüzden arayüzde ayrıca durum tutulmaz. Karşı cihazdan gelen ve platformun yapması gereken istekler `host` olayıyla iletilir; izin denetimi ondan önce çekirdekte yapılır.

| Dosya | Görevi |
|---|---|
| `identity.go` | cihaz anahtarı, kimlik, TLS ayarı |
| `conn.go` | bağlantının kurulması, çift bağlantının ayıklanması, veri bağlantıları |
| `discovery.go` | UDP keşfi, yeniden bağlanma |
| `pairing.go`, `qr.go` | kod ve QR ile eşleştirme |
| `transfer.go`, `files.go` | aktarım, sürdürme, yol güvenliği |
| `sync.go` | klasör eşitleme |
| `features.go` | pano, bildirim, uzaktan istekler, hız testi, kamera |

## KDE Connect'ten farkları

KDE Connect'in kaynak kodu incelendi, kod alınmadı.

| | KDE Connect | MG Connect |
|---|---|---|
| Cihaz kimliği | rastgele kimlik ve sertifika | kimlik, anahtarın özetidir |
| Doğrulama kodu | anahtarların özetinden 8 hane | taahhütlü değişim, 6 hane; önceden denenemez |
| Eşleşmemiş cihaz | bulununca bağlanılır | eşleştirme istenene kadar bağlanılmaz |
| Yarım kalan dosya | baştan başlar | kaldığı yerden sürer |
| Bütünlük | TLS | TLS ve dosya başına SHA-256 |
| Veri bağlantısı | gönderen kapı açar | denetim bağlantısını kuran açar, tek kapı yeter |
| İzinler | eklenti aç/kapat | cihaz başına, hassas olanlar kapalı gelir |

## Platform sınırları

- **iOS** UDP yayınına özel izin ister, bu yüzden yalnızca Bonjour kullanılır. iOS arka plandaki uygulamayı uyutup bağlantılarını kapatır. **Arka planda bağlı kal** açıkken uygulama duyulmayan bir ses döndürerek ayakta kalır (`ArkaPlan.swift`). App Store bu yöntemi kabul etmez, Ad Hoc kurulumda kullanılabilir. Ayar kapalıysa yalnızca süren aktarım devam eder: iOS 26'da `BGContinuedProcessingTask`, öncesinde yaklaşık 30 saniye.
- **iOS** başka uygulamaların bildirimlerini okutmaz ve panoyu arka planda yazdırmaz.
- **Android 10 ve üstü** panoyu yalnızca ekrandaki uygulamaya okutur.
- **Kamera** bilgisayarda ayrı pencerede görünür, web kamerası aygıtı oluşturmaz. Bunun için çekirdek modülü (`v4l2loopback`) gerekirdi.
- **Ekran görüntüsü** kare kare gelir, canlı video değildir.
