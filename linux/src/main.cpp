#include "backend.h"
#include <QApplication>
#include <QCommandLineParser>
#include <QDBusConnection>
#include <QDBusInterface>
#include <QDir>
#include <QFileInfo>
#include <QMenu>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QSystemTrayIcon>
#include <QTimer>
#include <QUrl>

int main(int argc, char **argv) {
    QApplication app(argc, argv);
    app.setApplicationName("mg-connect");
    app.setOrganizationName("");
    app.setApplicationDisplayName("MG Connect");
    app.setApplicationVersion(MGC_VERSION);
    app.setDesktopFileName("org.mgconnect.App");
    app.setWindowIcon(QIcon::fromTheme("org.mgconnect.App"));
    QCommandLineParser p;
    p.setApplicationDescription("MG Connect");
    p.addHelpOption();
    p.addVersionOption();
    QCommandLineOption bg("background", "Pencere açmadan sistem tepsisinde başlat"), send("send", "Verilen dosyaları göndermek için cihaz seçtir"),
        act("do", "Bir işi doğrudan yap: settings, transfers, pair, clipboard, sync", "iş");
    p.addOptions({bg, send, act});
    p.addPositionalArgument("dosya", "Gönderilecek dosyalar ya da mgconnect:// bağlantısı", "[dosya...]");
    p.process(app);
    QStringList files, args = p.positionalArguments();
    QString link;
    for (const QString &a : args) {
        if (a.startsWith("mgconnect://")) link = a;
        else files << (QUrl(a).isLocalFile() ? QUrl(a).toLocalFile() : QFileInfo(a).absoluteFilePath());
    }
    if (p.isSet(send) && files.isEmpty()) return 0;

    // Tek örnek: uygulama zaten açıksa istek ona iletilir
    auto bus = QDBusConnection::sessionBus();
    Backend backend;
    bus.registerObject("/App", &backend, QDBusConnection::ExportScriptableSlots);
    if (bus.isConnected() && !bus.registerService("org.mgconnect.App")) {
        QDBusInterface other("org.mgconnect.App", "/App", "org.mgconnect.App", bus);
        if (!files.isEmpty()) other.call("SendFiles", files);
        else if (!link.isEmpty()) other.call("OpenUrl", link);
        else if (p.isSet(act)) other.call("Do", p.value(act), qEnvironmentVariable("XDG_ACTIVATION_TOKEN"));
        else if (!p.isSet(bg)) other.call("Show", qEnvironmentVariable("XDG_ACTIVATION_TOKEN"));
        return 0;
    }

    backend.start();
    QQuickStyle::setStyle("Basic");
    QQmlApplicationEngine engine;
    engine.addImageProvider("camera", new CameraProvider(&backend));
    engine.addImageProvider("ico", new IconProvider);
    engine.rootContext()->setContextProperty("backend", &backend);
    QObject::connect(&engine, &QQmlApplicationEngine::objectCreationFailed, &app, [] { QCoreApplication::exit(1); }, Qt::QueuedConnection);
    engine.loadFromModule("MGConnect", "Main");
    if (engine.rootObjects().isEmpty()) return 1;
    auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().first());

    auto show = [win](const QString &token) {
        if (!token.isEmpty()) qputenv("XDG_ACTIVATION_TOKEN", token.toUtf8());
        win->show();
        win->raise();
        win->requestActivate();
    };
    QObject::connect(&backend, &Backend::showWindow, win, show);

    QSystemTrayIcon tray(QIcon::fromTheme("org.mgconnect.App-symbolic", app.windowIcon()));
    QMenu menu;
    menu.addAction(QIcon::fromTheme("window"), "MG Connect'i aç", win, [show] { show({}); });
    menu.addSeparator();
    menu.addAction(QIcon::fromTheme("application-exit"), "Çık", &app, &QApplication::quit);
    tray.setContextMenu(&menu);
    QObject::connect(&tray, &QSystemTrayIcon::activated, win, [win, show](QSystemTrayIcon::ActivationReason r) {
        if (r == QSystemTrayIcon::Trigger) { if (win->isVisible() && win->isActive()) win->hide(); else show({}); }
    });
    tray.show();
    backend.setTray(&tray);
    // Tepsi varsa pencere kapanınca uygulama arka planda sürer
    app.setQuitOnLastWindowClosed(!QSystemTrayIcon::isSystemTrayAvailable());

    if (!p.isSet(bg) || !QSystemTrayIcon::isSystemTrayAvailable()) show({});
    if (!files.isEmpty()) backend.SendFiles(files);
    if (p.isSet(act)) QMetaObject::invokeMethod(&backend, [&backend, a = p.value(act)] { backend.Do(a); }, Qt::QueuedConnection);
    if (!link.isEmpty()) QMetaObject::invokeMethod(&backend, [&backend, link] { backend.OpenUrl(link); }, Qt::QueuedConnection);

    // Derleme sınaması: MGC_SHOTS klasörüne her sayfanın görüntüsünü kaydedip çıkar
    if (const QString dir = qEnvironmentVariable("MGC_SHOTS"); !dir.isEmpty()) {
        static const QList<QPair<QString, QString>> steps{{"home", "dark"}, {"device", "dark"}, {"transfers", "dark"}, {"settings", "dark"}, {"home", "light"}, {"home", "black"}, {"qr", "dark"}};
        auto *t = new QTimer(win);
        t->callOnTimeout(win, [win, dir, i = 0, ready = false]() mutable {
            if (ready) win->grabWindow().save(dir + "/linux-" + steps[i].first + "-" + steps[i].second + ".png"), i++;
            ready = i < steps.size();
            if (!ready) { QCoreApplication::quit(); return; }
            QMetaObject::invokeMethod(win, "stage", Q_ARG(QVariant, steps[i].first), Q_ARG(QVariant, steps[i].second));
        });
        t->start(1600);
    }
    return app.exec();
}
