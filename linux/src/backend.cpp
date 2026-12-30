#include "backend.h"
#include "avahi.h"
#include "host.h"
#include "notifier.h"
#include "libmgc.h"
#include <KSystemClipboard>
#include <QClipboard>
#include <QCoreApplication>
#include <QDBusConnection>
#include <QDesktopServices>
#include <QDir>
#include <QFileInfo>
#include <QGuiApplication>
#include <QJSEngine>
#include <QJsonArray>
#include <QJsonDocument>
#include <QMimeData>
#include <QNetworkInformation>
#include <QPainter>
#include <QPointer>
#include <QStandardPaths>
#include <QSvgRenderer>
#include <QSysInfo>
#include <QThreadPool>
#include <QTimer>

static QByteArray take(char *p) { QByteArray b(p); MGCFree(p); return b; }

QJsonObject Backend::coreCall(const QJsonObject &req) {
    QByteArray b = QJsonDocument(req).toJson(QJsonDocument::Compact);
    return QJsonDocument::fromJson(take(MGCCall(b.data()))).object();
}

void Backend::post(const QJsonObject &req) {
    QThreadPool::globalInstance()->start([req] { coreCall(req); });
}

static QString autostartFile() { return QStandardPaths::writableLocation(QStandardPaths::ConfigLocation) + "/autostart/org.mgconnect.App.desktop"; }

Backend::Backend(QObject *parent) : QObject(parent), m_settings("MGConnect", "mg-connect") {
    QThreadPool::globalInstance()->setMaxThreadCount(32); // çoğu ağ yanıtı bekler, işlemci kullanmaz
}

Backend::~Backend() {
    m_stop = true;
    if (m_running) MGCStop();
    if (m_events) { m_events->wait(3000); }
}

bool Backend::start() {
    auto dir = [](QStandardPaths::StandardLocation l) { return QStandardPaths::writableLocation(l); };
    QString down = dir(QStandardPaths::DownloadLocation);
    if (down.isEmpty()) down = QDir::homePath();
    QJsonObject cfg{{"dataDir", dir(QStandardPaths::AppDataLocation)}, {"downloadDir", down + "/MG Connect"}, {"syncDir", QDir::homePath() + "/MG Connect"},
        {"name", QSysInfo::machineHostName().section('.', 0, 0)}, {"os", "linux"}, {"model", QSysInfo::prettyProductName()},
        {"caps", QJsonArray{"info", "files", "text", "clipboard", "notif.show", "media", "volume", "commands", "power", "screen", "presenter", "camera.view", "sync"}}};
    QDir().mkpath(cfg["dataDir"].toString());
    QByteArray b = QJsonDocument(cfg).toJson(QJsonDocument::Compact);
    auto r = QJsonDocument::fromJson(take(MGCStart(b.data()))).object();
    if (!r["ok"].toBool()) {
        m_error = r["e"].toString();
        Q_EMIT errorChanged();
        return false;
    }
    m_running = true;
    m_host = new Host(this);
    m_notifier = new Notifier(this);
    connect(m_notifier, &Notifier::action, this, [this](const QString &kind, const QString &data, const QString &act) {
        if (kind == "prompt" && (act == "yes" || act == "no")) post({{"m", "prompt.answer"}, {"answer", QJsonObject{{"id", data}, {"ok", act == "yes"}}}});
        else if (kind == "prompt") Show();
        else if (kind == "file") openPath(data, act == "folder");
        else if (kind == "text" && act == "open") QDesktopServices::openUrl(QUrl(data));
        else if (kind == "text" && act == "copy") copyText(data);
        else Show();
    });
    QJsonObject self = coreCall({{"m", "state"}})["r"].toObject();
    m_state = self.toVariantMap();
    Q_EMIT stateChanged();
    QVariantMap me = m_state["self"].toMap();
    m_avahi = new Avahi(me["id"].toString(), me["port"].toInt(), this);
    m_avahi->setName(me["name"].toString());
    connect(m_avahi, &Avahi::found, this, [this](const QString &id, const QString &name, const QString &os, const QString &host, int port) {
        post({{"m", "peer.found"}, {"id", id}, {"name", name}, {"os", os}, {"host", host}, {"port", port}});
    });
    connect(m_avahi, &Avahi::lost, this, [this](const QString &id) { post({{"m", "peer.lost"}, {"id", id}}); });

    m_events = QThread::create([this] {
        while (!m_stop) {
            QByteArray e = take(MGCNextEvent(1000));
            if (e.isEmpty()) continue;
            QJsonObject o = QJsonDocument::fromJson(e).object();
            QMetaObject::invokeMethod(this, [this, o] { onEvent(o); }, Qt::QueuedConnection);
        }
    });
    m_events->setParent(this);
    m_events->start();

    // Wayland'de odakta olmayan pencere panoyu normal yoldan okuyamaz. KSystemClipboard bunu Plasma'nın izin verdiği yoldan yapar.
    auto *clip = KSystemClipboard::instance();
    connect(clip, &KSystemClipboard::changed, this, [this, clip](QClipboard::Mode mode) {
        if (mode != QClipboard::Clipboard) return;
        const QMimeData *d = clip->mimeData(mode);
        // Parola yöneticilerinin gizli işaretlediği metin gönderilmez
        if (!d || !d->hasText() || d->data("x-kde-passwordManagerHint") == "secret") return;
        QString t = clip->text(mode);
        if (!t.isEmpty()) post({{"m", "clip.local"}, {"text", t}});
    });

    auto *wait = new QTimer(this);
    wait->setSingleShot(true);
    wait->setInterval(1200);
    connect(wait, &QTimer::timeout, this, &Backend::netChanged);
    if (QNetworkInformation::loadDefaultBackend())
        connect(QNetworkInformation::instance(), &QNetworkInformation::reachabilityChanged, wait, qOverload<>(&QTimer::start));
    auto sys = QDBusConnection::systemBus();
    sys.connect("org.freedesktop.NetworkManager", "/org/freedesktop/NetworkManager", "org.freedesktop.NetworkManager", "StateChanged", wait, SLOT(start()));
    sys.connect("org.freedesktop.login1", "/org/freedesktop/login1", "org.freedesktop.login1.Manager", "PrepareForSleep", wait, SLOT(start()));
    return true;
}

void Backend::netChanged() { post({{"m", "net.changed"}}); }

static QString human(double n) {
    const char *u[] = {"B", "KB", "MB", "GB", "TB"};
    int i = 0;
    while (n >= 1000 && i < 4) { n /= 1000; i++; }
    return QLocale().toString(n, 'f', i > 1 && n < 100 ? 1 : 0) + " " + u[i];
}

void Backend::onEvent(const QJsonObject &e) {
    const QString t = e["type"].toString();
    const QString name = e["name"].toString();
    if (t == "state") {
        m_state = e["state"].toObject().toVariantMap();
        m_avahi->setName(m_state["self"].toMap()["name"].toString());
        if (m_tray) {
            int n = 0;
            for (const auto &d : m_state["devices"].toList()) n += d.toMap()["paired"].toBool() && d.toMap()["connected"].toBool();
            QString tip = n ? QStringLiteral("MG Connect: %1 cihaz bağlı").arg(n) : QStringLiteral("MG Connect: bağlı cihaz yok");
            m_notifier->setTray(m_tray, tip);
        }
        Q_EMIT stateChanged();
    } else if (t == "prompt") {
        QJsonObject p = e["prompt"].toObject();
        QString id = p["id"].toString(), who = p["name"].toString(), k = p["kind"].toString();
        if (k == "pair")
            m_notifier->show("prompt:" + id, who + " eşleşmek istiyor", p["code"].toString().isEmpty() ? "Bu bilgisayardaki QR kodunu okuttu." : "İki cihazdaki kod aynı mı? " + p["code"].toString(),
                "prompt", id, {{"no", "Reddet"}, {"yes", p["code"].toString().isEmpty() ? "Eşleştir" : "Kod aynı, eşleştir"}}, true);
        else if (k == "files")
            m_notifier->show("prompt:" + id, who + " dosya gönderiyor", p["text"].toString() + " · " + human(p["total"].toDouble()), "prompt", id,
                p["conflicts"].toArray().isEmpty() ? QList<QPair<QString, QString>>{{"no", "Reddet"}, {"yes", "Kabul et"}} : QList<QPair<QString, QString>>{{"default", "Göster"}}, true);
        else
            m_notifier->show("prompt:" + id, who + " komut çalıştırmak istiyor", p["text"].toString(), "prompt", id, {{"no", "Reddet"}, {"yes", "Çalıştır"}}, true);
    } else if (t == "prompt.gone") {
        m_notifier->close("prompt:" + e["id"].toString());
    } else if (t == "host") {
        m_host->handle(e["req"].toString(), e["method"].toString(), e["params"].toObject());
    } else if (t == "clip") {
        auto *m = new QMimeData;
        m->setText(e["text"].toString());
        KSystemClipboard::instance()->setMimeData(m, QClipboard::Clipboard);
    } else if (t == "text") {
        QString x = e["text"].toString();
        QUrl u(x.trimmed(), QUrl::StrictMode);
        bool link = u.isValid() && (u.scheme() == "https" || u.scheme() == "http") && !u.host().isEmpty();
        QList<QPair<QString, QString>> a{{"copy", "Kopyala"}};
        if (link) a.prepend({"open", "Bağlantıyı aç"});
        m_notifier->show("text", name + (link ? " bağlantı gönderdi" : " metin gönderdi"), x.left(400), "text", link ? x.trimmed() : x, a, false);
        Q_EMIT textReceived(name, x);
    } else if (t == "notif") {
        QString head = e["title"].toString();
        m_notifier->show("phone:" + e["key"].toString(), head.isEmpty() ? e["app"].toString() : head, e["text"].toString() + "\n" + e["app"].toString() + " · " + e["peer"].toString(), "phone", "", {}, false);
    } else if (t == "notif.gone") {
        m_notifier->close("phone:" + e["key"].toString());
    } else if (t == "transfer.end") {
        if (e["kind"].toString() == "sync") return;
        QString s = e["state"].toString(), f = e["name"].toString();
        bool in = e["dir"].toString() == "in";
        if (s == "done" && in) m_notifier->show("file:" + e["id"].toString(), "Dosya alındı", f, "file", e["path"].toString(), {{"open", "Aç"}, {"folder", "Klasörü göster"}}, false);
        else if (s == "failed") m_notifier->show("file:" + e["id"].toString(), "Aktarım tamamlanamadı", f + "\n" + e["err"].toString(), "", "", {}, false);
        else if (s == "rejected" && !in) Q_EMIT toast(e["peer"].toString() + " dosyayı kabul etmedi", true);
        else if (s == "done") Q_EMIT toast(f + " gönderildi", false);
    } else if (t == "paired") {
        Q_EMIT toast(name + " eşleşti", false);
    } else if (t == "pair.failed" || t == "unpaired") {
        Q_EMIT toast(name + ": " + e["text"].toString(), true);
    } else if (t == "error") {
        Q_EMIT toast(e["text"].toString(), true);
    } else if (t == "camera.start") {
        m_stream = e["stream"].toString();
        m_streamName = name;
        m_frame = {};
        Q_EMIT cameraChanged();
    } else if (t == "camera.frame") {
        int n = 0;
        QByteArray id = m_stream.toUtf8();
        if (void *p = MGCTakeFrame(id.data(), &n)) {
            QImage i = QImage::fromData(static_cast<const uchar *>(p), n, "JPEG");
            MGCFree(p);
            if (!i.isNull()) { m_frame = i; m_seq++; Q_EMIT cameraFrame(); }
        }
    } else if (t == "camera.end" && e["stream"].toString() == m_stream) {
        m_stream.clear();
        Q_EMIT cameraChanged();
    }
}

void Backend::call(const QVariantMap &req, const QJSValue &cb) {
    QJsonObject o = QJsonObject::fromVariantMap(req);
    // QJSValue başka iş parçacığına taşınamaz, burada bekler
    const int id = ++m_callId;
    m_callbacks[id] = cb;
    QPointer<Backend> self(this);
    QThreadPool::globalInstance()->start([self, o, id] {
        QJsonObject r = coreCall(o);
        QMetaObject::invokeMethod(QCoreApplication::instance(), [self, r, id] {
            if (!self) return;
            QJSValue cb = self->m_callbacks.take(id);
            if (cb.isCallable()) {
                QJSEngine *en = qjsEngine(self);
                cb.call({r["ok"].toBool(), en ? en->toScriptValue(r["r"].toVariant()) : QJSValue(), r["e"].toString()});
            } else if (!r["ok"].toBool()) {
                Q_EMIT self->toast(r["e"].toString(), true);
            }
        }, Qt::QueuedConnection);
    });
}

void Backend::sendUrls(const QString &device, const QList<QUrl> &urls, const QJSValue &cb) {
    QVariantList items;
    for (const QUrl &u : urls)
        if (u.isLocalFile()) items << QVariantMap{{"path", QDir::cleanPath(u.toLocalFile())}};
    if (items.isEmpty()) { Q_EMIT toast("Yalnızca bu bilgisayardaki dosyalar gönderilebilir", true); return; }
    call({{"m", "send"}, {"device", device}, {"items", items}}, cb);
}

void Backend::SendFiles(const QStringList &paths) {
    m_pending.clear();
    for (const QString &p : paths) {
        QUrl u(p);
        QString f = u.isLocalFile() ? u.toLocalFile() : p;
        if (QFileInfo(f).isAbsolute() && QFileInfo::exists(f)) m_pending << f;
    }
    Q_EMIT pendingFilesChanged();
    Show();
}

void Backend::sendPending(const QString &device) {
    QList<QUrl> l;
    for (const auto &p : std::as_const(m_pending)) l << QUrl::fromLocalFile(p);
    clearPending();
    sendUrls(device, l);
}

void Backend::clearPending() { m_pending.clear(); Q_EMIT pendingFilesChanged(); }
void Backend::Show(const QString &token) { Q_EMIT showWindow(token); }
void Backend::OpenUrl(const QString &url) { Show(); if (url.startsWith("mgconnect://pair")) Q_EMIT pairLink(url); }

void Backend::sendClipboard(const QString &device) {
    call({{"m", "clip.send"}, {"device", device}, {"text", KSystemClipboard::instance()->text(QClipboard::Clipboard)}});
}

void Backend::copyText(const QString &t) {
    auto *m = new QMimeData;
    m->setText(t);
    KSystemClipboard::instance()->setMimeData(m, QClipboard::Clipboard);
}

void Backend::openPath(const QString &path, bool folder) {
    QFileInfo i(path);
    if (folder && i.isFile()) {
        // Dolphin dosyayı seçili gösterir
        auto m = QDBusMessage::createMethodCall("org.freedesktop.FileManager1", "/org/freedesktop/FileManager1", "org.freedesktop.FileManager1", "ShowItems");
        m << QStringList{QUrl::fromLocalFile(path).toString()} << QString();
        if (QDBusConnection::sessionBus().call(m, QDBus::Block, 2000).type() == QDBusMessage::ReplyMessage) return;
        i = QFileInfo(i.absolutePath());
    }
    // Ağdan gelen çalıştırılabilir dosya doğrudan açılmaz, klasörü gösterilir
    if (i.isFile() && (i.isExecutable() || i.suffix() == "desktop" || i.suffix() == "sh")) i = QFileInfo(i.absolutePath());
    if (!QDesktopServices::openUrl(QUrl::fromLocalFile(i.absoluteFilePath()))) Q_EMIT toast("Dosya açılamadı", true);
}

void Backend::setTheme(const QString &t) { m_settings.setValue("theme", t); Q_EMIT themeChanged(); }
bool Backend::autostart() const { return QFile::exists(autostartFile()); }

void Backend::setAutostart(bool on) {
    QString f = autostartFile();
    if (on) {
        QDir().mkpath(QFileInfo(f).path());
        QFile o(f);
        if (o.open(QIODevice::WriteOnly | QIODevice::Truncate))
            o.write("[Desktop Entry]\nType=Application\nName=MG Connect\nExec=mg-connect --background\nIcon=org.mgconnect.App\nX-KDE-autostart-phase=2\n");
    } else {
        QFile::remove(f);
    }
    if (autostart() != on) Q_EMIT toast("Otomatik başlatma ayarı kaydedilemedi", true);
    Q_EMIT autostartChanged();
}

QPixmap IconProvider::requestPixmap(const QString &id, QSize *size, const QSize &req) {
    int s = req.width() > 0 ? req.width() : 24;
    QString name = id.section('/', 0, 0);
    QColor c("#" + id.section('/', 1, 1));
    QPixmap p(s, s);
    p.fill(Qt::transparent);
    QPainter q(&p);
    q.setRenderHint(QPainter::Antialiasing);
    QSvgRenderer(":/qt/qml/MGConnect/data/ico/" + name + ".svg").render(&q);
    q.setCompositionMode(QPainter::CompositionMode_SourceIn);
    q.fillRect(p.rect(), c);
    q.end();
    { QImage im = p.toImage(); int n = 0; for (int y = 0; y < im.height(); y++) for (int x = 0; x < im.width(); x++) n += qAlpha(im.pixel(x, y)) > 0; qWarning() << "SIMGE" << id << req << s << p.size() << c << "dolu" << n; }
    if (size) *size = p.size();
    return p;
}
