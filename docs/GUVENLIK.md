# Güvenlik

## Koruduğu durumlar

- **Aynı ağdaki yabancı:** Eşleşmeden yalnızca eşleştirme mesajları işlenir. Mesaj boyutu, sayısı ve bağlantı sayısı sınırlıdır.
- **Araya giren biri:** TLS 1.3 ve karşılıklı kimlik. Eşleştirme sırasında araya girilirse kodlar tutmaz. Taahhütlü değişim yüzünden saldırganın tek denemede tutturma şansı milyonda birdir.
- **Kötü niyetli dosya adı:** `..`, mutlak yol ve sembolik bağ üzerinden hedef klasörün dışına yazılamaz.
- **Bozuk aktarım:** SHA-256 tutmayan dosya yerine konmaz.

## Varsayılan izinler

Eşleşen cihazda açık gelenler: dosya (her seferinde sorulur), metin, pil ve depolama bilgisi, müzik, ses, kamera penceresi. **Kapalı gelenler:** pano, bildirimler, komutlar, kilit ve uyku, ekran görüntüsü, sunum tuşları, klasör eşitleme.

## Komutlar

Telefon komut metni gönderemez. Yalnızca bilgisayarda tanımlanmış komutun kimliğini yollar, komutun içeriği telefona gösterilmez. Yeni komut varsayılan olarak bilgisayarda onay ister. Serbest terminal erişimi yoktur.

## Bilinmesi gerekenler

- Cihaz anahtarı uygulamanın özel klasöründe, yalnızca o kullanıcının okuyabildiği dosyada durur. Bilgisayarda aynı kullanıcıyla çalışan başka bir program onu okuyabilir.
- Keşif sırasında cihaz adı ve işletim sistemi yerel ağda görünür.
- Parola yöneticisinin gizli işaretlediği pano içeriği gönderilmez, ama her yönetici bu işareti koymaz.
- "Sormadan kabul et" açılırsa o cihaz diski doldurabilir. Boyut sınırı koymak iyi olur.
- Kod dışarıdan bir güvenlik denetiminden geçmedi.

Açık bulursan herkese açık konu yerine deponun **Security > Report a vulnerability** sayfasını kullan.
