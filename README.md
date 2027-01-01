<p align="center"><img src="design/mg-connect.svg" width="120" alt="MG Connect"></p>
<h1 align="center">MG Connect</h1>
<p align="center">iPhone, Android ve Fedora KDE arasında yerel ağ üzerinden şifreli dosya, pano ve bildirim paylaşımı.<br>Sunucu, hesap ya da bulut hizmeti gerekmez.</p>
<p align="center"><a href="README.en.md">English</a> · <a href="docs/KURULUM.md">Kurulum</a> · <a href="docs/MIMARI.md">Mimari</a> · <a href="docs/PROTOKOL.md">Protokol</a> · <a href="docs/GUVENLIK.md">Güvenlik</a> · <a href="docs/GELISTIRICI.md">Geliştirici</a> · <a href="docs/SURUM_NOTLARI.md">Sürüm notları</a></p>

> **Durum: 0.1.4, geliştirme sürümü.** Otomatik sınamalardan geçti. Gerçek cihazlarda Fedora KDE ile denendi: iPhone ile dosya ve pano çalıştı, Android ile bağlantı çalıştı. Nelerin sınandığı [sürüm notlarında](docs/SURUM_NOTLARI.md) yazar.

## Ekran görüntüleri

| Fedora | Android | iPhone |
|---|---|---|
| ![Fedora](docs/goruntu/linux.jpg) | ![Android](docs/goruntu/android.jpg) | ![iPhone](docs/goruntu/ios.jpg) |

## Özellikler

| Özellik | Fedora KDE | Android | iPhone |
|---|---|---|---|
| Otomatik keşif, QR, kod ya da IP ile eşleştirme | ✅ | ✅ | ✅ |
| Dosya gönderme ve alma, kuyruk, duraklatma, kaldığı yerden sürme, SHA-256 | ✅ | ✅ | ✅ |
| Klasör gönderme | ✅ | alır | ✅ |
| Paylaş menüsü | Dolphin sağ tık | ✅ | ✅ (App Groups ister) |
| Arka planda çalışma | ✅ | ✅ | ✅ (Ayarlar'dan kapatılabilir) |
| Pano | otomatik | ekrandayken otomatik, arka planda düğmeyle | alma ekrandayken, gönderme düğmeyle |
| Telefon bildirimlerini masaüstünde görme | gösterir | gönderir | iOS izin vermiyor |
| Müzik, ses, sunum, kilit, ekran, uyku, tanımlı komutlar | kumanda edilir | kumanda eder | kumanda eder |
| Bilgisayar ekranının görüntüsü | verir | gösterir | gösterir |
| Telefon kamerasını bilgisayarda gösterme | gösterir | gönderir | gönderir |
| Hız testi, metin ve bağlantı, klasör eşitleme, otomatik alma kuralları | ✅ | ✅ | ✅ |

## Klasörler

- `core`: üç platformun ortak çekirdeği (Go, dış bağımlılık yok)
- `linux`: Fedora KDE uygulaması (Qt 6)
- `android`: Android uygulaması (Kotlin, Material 3)
- `ios`: iPhone uygulaması (SwiftUI), Zipa ile derlenir
- `design`: logo ve bütün simgeleri üreten betik

## Lisans

[GPL-3.0-or-later](LICENSE). KDE Connect teknik referans olarak incelendi, kodu kullanılmadı. MG Connect, KDE Connect ile bağlantı kurmaz ve KDE projesinin parçası değildir. Kullanılan kitaplıklar [geliştirici rehberinde](docs/GELISTIRICI.md#kitaplıklar) listelenir.
