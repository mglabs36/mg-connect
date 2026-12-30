# Sürüm notları

## 0.1.0, geliştirme sürümü (30 Aralık 2026)

İlk sürüm: ortak çekirdek, Fedora KDE, Android ve iPhone uygulamaları.

### Sınananlar

| Nerede | Ne |
|---|---|
| Çekirdek (yarış denetimiyle) | eşleştirme, QR, reddetme, sahte taahhüt, eşleşmemiş cihazın engellenmesi, iki yönlü aktarım, 5 GB dosya, kopma ve yeniden başlama sonrası sürdürme, duraklatma, iptal, bozuk dosya, aynı ad, yol güvenliği, izinler, komut onayı, pano döngüsü, bildirim filtresi, eşitleme ve çakışma, hız testi, kamera akışı, UDP keşfi |
| Fedora 44 ve 45 kapsayıcısı | RPM üretme ve kurma, Avahi yayını, kodla eşleştirme, dosya alma, bilgisayar bilgisi, hız testi, bütün sayfalar |
| Android 10 ve 15 öykünücüsü | QR bağlantısıyla eşleştirme, kumanda, ekran görüntüsü, hız testi, dosya alma, paylaş menüsünden gönderme, arka planda bağlı kalma, bildirim aktarma |
| iPhone simülatörü | kodla eşleştirme, kumanda, ekran görüntüsü, hız testi, dosya alma, temalar |
| Zipa ile aynı Mac ortamı | iPhone için Release derlemesi ve paylaşım uzantısı |

Telefon sınamalarında karşı taraf, bilgisayar gibi davranan bir sınama programıydı.

### Henüz sınanmayanlar

- Gerçek iPhone, Android ve Fedora KDE arasında, gerçek Wi-Fi üzerinde herhangi bir özellik
- Gerçek Plasma oturumunda: sistem tepsisi, bildirim düğmeleri, Wayland panosu, müzik, ses, kilit, ekran, uyku, ekran görüntüsü, sunum kumandası, Dolphin menüsü
- Kamerayla QR okuma ve canlı kamera
- iPhone'da paylaş menüsü, arka plan aktarımı, Bonjour keşfi, klasör seçme, Zipa'nın kendisiyle derleme ve imza
- Android'de mDNS keşfi, klasör seçme, Huawei'nin pil kısıtlaması

### Bilinen sınırlamalar

- Arayüz yalnızca Türkçe.
- Android'den klasör seçilip gönderilemez, dosyalar tek tek ya da topluca seçilir. Klasör alınabilir.
- Boş klasörler ve sembolik bağlar aktarılmaz.
- Gönderen uygulama tamamen kapanırsa aktarım listeden düşer. Aynı dosya yeniden gönderilince kaldığı yerden sürer.
- Eşitlemede silme aktarılmaz.
- iPhone arka plandayken yeni dosya alamaz.
- Diğer platform sınırları [mimari belgesinde](MIMARI.md#platform-sınırları).
