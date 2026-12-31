# Kurulum

Cihazlar aynı yerel ağda olmalı. Misafir ağları ve bazı modemlerin "AP yalıtımı" ayarı cihazların birbirini görmesini engeller.

## Fedora KDE

```bash
sudo dnf install git rpm-build cmake ninja-build gcc-c++ golang desktop-file-utils libappstream-glib firewalld-filesystem \
  'cmake(Qt6Core)' 'cmake(Qt6Quick)' 'cmake(Qt6QuickControls2)' 'cmake(Qt6Widgets)' 'cmake(Qt6DBus)' 'cmake(Qt6Network)' 'cmake(Qt6Svg)' 'cmake(KF6GuiAddons)'
git clone https://github.com/mglabs36/mg-connect && cd mg-connect
bash linux/packaging/rpm.sh
sudo dnf install build/rpm/RPMS/x86_64/mg-connect-0.1.4-1.*.x86_64.rpm
```

Derlemeden kurmak için: GitHub'da **Actions**, son başarılı **Derle ve dene**, **Artifacts** altında `fedora-45`. İndirmek için GitHub'a giriş gerekir.

Telefon bilgisayarı bulamıyorsa güvenlik duvarında izin ver:

```bash
sudo firewall-cmd --reload
sudo firewall-cmd --permanent --add-service=mg-connect --add-service=mdns
sudo firewall-cmd --reload
```

### Güncelleme

Yeni sürüm çıkınca uygulama haber verir. Güncellemek için, ilk kurulumda indirdiğin klasörde:

```bash
cd mg-connect
git pull
rm -rf build/rpm
bash linux/packaging/rpm.sh
sudo dnf install build/rpm/RPMS/x86_64/mg-connect-*.rpm
```

Sonra sistem tepsisinden MG Connect'ten çıkıp yeniden aç. Eşleştirmeler ve ayarlar korunur.

- **Otomatik başlatma:** Ayarlar > Oturum açılınca başlat.
- **Dolphin:** dosyaya sağ tıkla, **MG Connect ile gönder**.
- **Sunum kumandası:** Plasma ilk kullanımda ekranda izin sorar.
- **Kaldırma:** `sudo dnf remove mg-connect`. Ayarlar `~/.local/share/mg-connect` içinde kalır.

## iPhone (Zipa ile)

1. Zipa'da **+** ile GitHub'dan `mglabs36/mg-connect` deposunu ekle. Proje `ios` klasöründen tanınır.
2. Üstte **iPhone** seçiliyken **Derle**'ye bas. Derleme GitHub'ın Mac'inde yapılır; `zipa-once.sh` ortak çekirdeği kendiliğinden derler.
3. Ad Hoc imzayla yükle. İlk açılışta **Yerel Ağ** iznini ver.

**Bundle ID** `com.mglabs.mgconnect`'tir. Değiştirmek için `ios/project.yml` içindeki `MGC_KIMLIK` satırı yeter.

**Paylaş menüsü için App Groups.** Zipa "eklenmeyen izin: App Groups" derse uygulama çalışır, yalnızca paylaş menüsü dosya aktaramaz. Düzeltmek için [Apple Developer](https://developer.apple.com/account/resources/identifiers/list/applicationGroup) sayfasında bir kez:

1. **App Groups** altında `group.com.mglabs.mgconnect` grubunu oluştur.
2. **App IDs** altında `com.mglabs.mgconnect` ve `com.mglabs.mgconnect.paylas` kimliklerini aç, **App Groups > Configure** ile bu grubu seç.
3. Zipa'da yeniden derle.

Sertifika, `.p8` ve profiller depoya konmaz; `.gitignore` bunları dışarıda tutar.

## Android

Android 10 ve üstü gerekir.

- **Zipa ile:** aynı projede üstte **Android**'i seç, **Derle**'ye bas.
- **Bilgisayarda:** Go, JDK 17, Android SDK ve NDK kuruluyken `cd android && ./gradlew assembleDebug`. APK: `app/build/outputs/apk/debug/app-debug.apk`.

Kurduktan sonra:

- **Pil:** Huawei ve Xiaomi gibi telefonlar arka plan uygulamasını kapatabilir. Ayarlar > Pil ayarını aç yolundan MG Connect'i serbest bırak. EMUI'de ayrıca Uygulama başlatma > MG Connect > Elle yönet gerekir.
- **Bildirimler:** cihaz sayfasında İzinler > Telefon bildirimlerini alma. Bilgisayarda da **Telefon bildirimleri** izni açılmalı.

## Eşleştirme

1. Bilgisayarda **QR ile eşleştir**'e bas.
2. Telefonda **QR kodu okut**'a bas ve kodu göster.
3. Bilgisayarda onayla.

QR kullanılamıyorsa **Yakındaki cihazlar** listesinden seç ya da IP ile ekle. İki ekranda aynı altı haneli kod görünmelidir.
