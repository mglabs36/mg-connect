# Sürüm notları

## 0.1.5, geliştirme sürümü (2 Ocak 2027)

- **Fedora:** uygulama simgesine sağ tıklayınca sık kullanılan işler çıkar: Panoyu gönder, Şimdi eşitle, QR ile eşleştir, Aktarımlar, Ayarlar. Aynı işler komutla da yapılır: `mg-connect --do clipboard|sync|pair|transfers|settings`.
- **Fedora:** pano tek bağlı cihaza doğrudan gider. Birden çok cihaz bağlıysa uygulama açılır ve cihazı sen seçersin. Pencere kapalıyken sonuç bildirimle söylenir.
- iPhone ve Android uygulamalarında yalnızca sürüm numarası değişti.
- Sınandı: yalıtılmış bir KDE oturumunda, sahte bir telefonla beş işin hepsi, cihaz yokken uyarı ve panonun karşı tarafa ulaşması.
- Sınanmadı: gerçek telefonla menüden pano ve eşitleme, birden çok bağlı cihaz.

## 0.1.4, geliştirme sürümü (1 Ocak 2027)

- **Klasör eşitleme, Android 10:** klasör artık İndirilenler / MG Connect / Eşitleme altında, telefonun kendi Dosyalar uygulamasında görünür. Eski gizli klasördeki dosyalar kendiliğinden taşınır. Android 11 ve sonrasında klasör yine Dosyalar uygulamasında MG Connect adıyla açılır.
- **Klasör eşitleme:** istenip gelmeyen dosya yeniden istenir (önceden uygulama yeniden başlayana kadar beklerdi). Uygulama ekrana gelince hemen eşitlenir. Klasörün yeri, son eşitleme ve karşı cihazda eksik izin ekranda yazar. Eşitleme klasörü değiştirilince dosyalar yeni klasöre de iner.
- **Pil:** uygulama ekranda değilken bağlantı 8 yerine 25 saniyede bir yoklanır, pil bilgisi 5 dakikada bir sorulur, bulunamayan cihaz daha seyrek aranır, Android yeni cihaz aramaz ve yayın kilidini bırakır. Boştaki sürekli zamanlayıcılar kaldırıldı.
- **iPhone:** Arka planda bağlı kal açıkken yarım saat hiçbir cihaz bağlı olmazsa sessiz ses durur. MG Connect açılınca sürer.
- **iPhone:** aktarım göstergesinde yöne göre "Dosya alınıyor" ya da "Dosya gönderiliyor" yazar.
- **Android:** büyük yazı boyutunda "Kodumu göster" düğmesinin yazısı kesilmez.
- Sınandı: Android 10 ve 15 öykünücüsü ile iPhone simülatöründe iki yönde eşitleme, Android 10'da eski klasörün taşınması, Android'de 100 saniye arka planda bağlı kalma. Çekirdek boştayken 120 saniyede 3619 yerine 828 kez uyandı (bilgisayarda ölçüldü).
- Gerçek cihazda kullanıcı denedi (0.1.3, iPhone ve Huawei): 980 MB ve 1 GB dosya, kilitli ekranda aktarım, metin, hız testi.
- Gerçek cihazda kullanıcı denedi (0.1.4, Fedora KDE ile iPhone ve Android): dosya ve pano.
- Sınanmadı: gerçek telefonda pil tüketimi, yarım saat sonra sessiz sesin durması.

## 0.1.3, geliştirme sürümü (31 Aralık 2026)

- **Fedora:** yeni sürüm çıkınca haber verir. Ayarlar'dan kapatılabilir.
- **iPhone ve Android:** Ayarlar'da kurulu uygulamanın gerçek sürümü görünür (Zipa'nın verdiği numara).
- **Android:** gelen dosya doğrudan İndirilenler'e iner, iki kat yer kaplamaz. Android 10'da bunun için depolama izni istenir. SD kart gibi doğrudan yazılamayan bir klasör seçilirse dosya eskisi gibi önce uygulamanın alanına iner.
- Sınandı: Android 10 ve 15 öykünücüsü (6 GB boş alanda 3,6 GB dosya, Zipa betiğiyle derlenen APK), iPhone simülatörü, Fedora 44 ve 45 (sürüm bilgisi yerel dosyadan).
- 0.1.2 atlandı, iPhone'da Zipa bu numarayı kullanmıştı.

## 0.1.1, geliştirme sürümü (31 Aralık 2026)

- **iPhone:** MG Connect ekranda değilken de bağlı kalır, dosya gönderip alır. Ayarlar > Arka planda bağlı kal ile kapatılabilir.
- **iPhone:** arka plandayken gelen dosya bildirimden kabul edilir ya da reddedilir. Sonuç da bildirimle gelir.
- Sınandı (iPhone simülatörü): 75 saniye arka planda kaldıktan sonra 60 MB dosya bildirimden kabul edildi, uygulama açılmadan tamamlandı.
- Sınandı (iPhone simülatörü, saniyede 10 MB ile sınırlı bağlantı): 600 MB dosya uygulamadan çıkıldıktan 40 saniye sonra kabul edildi ve tamamen arka planda gitti; 500 MB dosya gönderilirken uygulamadan çıkıldı, gönderme arka planda tamamlandı. İki dosyanın içeriği de aynı çıktı.
- Sınanmadı: gerçek iPhone, kilitli ekran, saatlerce arka planda kalma, telefon görüşmesi sonrası ve pil etkisi.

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
- iPhone'da uygulama yukarı kaydırılıp kapatılırsa ya da telefon yeniden başlarsa, yeniden açılana kadar dosya alamaz.
- Diğer platform sınırları [mimari belgesinde](MIMARI.md#platform-sınırları).
