#include "host.h"
#include "backend.h"
#include "portal.h"
#include <QBuffer>
#include <QDBusArgument>
#include <QDBusConnection>
#include <QDBusConnectionInterface>
#include <QDBusReply>
#include <QDBusVariant>
#include <QDir>
#include <QImage>
#include <QJsonArray>
#include <QProcess>
#include <QStorageInfo>
#include <QSysInfo>
#include <QTemporaryDir>
#include <QThreadPool>

Host::Host(QObject *parent) : QObject(parent), m_portal(new Portal(this)) {}

void Host::reply(const QString &req, const QJsonValue &r, const QString &err) {
    QJsonObject o{{"m", "host.reply"}, {"id", req}, {"error", err}};
    if (err.isEmpty()) o["result"] = r.isNull() || r.isUndefined() ? QJsonValue(QJsonObject()) : r;
    Backend::coreCall(o);
}

void Host::handle(const QString &req, const QString &method, const QJsonObject &p) {
    if (method == "presenter.key") {
        static const QHash<QString, int> keys{{"next", 0xff53}, {"prev", 0xff51}, {"start", 0xffc2}, {"end", 0xff1b}, {"black", 0x62}};
        int k = keys.value(p["key"].toString());
        if (!k) return reply(req, {}, "Bilinmeyen tuş");
        m_portal->key(k, [req](const QString &e) { reply(req, {}, e); });
        return;
    }
    QThreadPool::globalInstance()->start([req, method, p] {
        QString err;
        QJsonValue r = run(method, p, err);
        reply(req, r, err);
    });
}

static bool exec(const QString &prog, const QStringList &args, QString *out = nullptr, int ms = 6000) {
    QProcess p;
    p.start(prog, args);
    if (!p.waitForStarted(2000) || !p.waitForFinished(ms)) { p.kill(); p.waitForFinished(500); return false; }
    if (out) *out = QString::fromUtf8(p.readAllStandardOutput());
    return p.exitStatus() == QProcess::NormalExit && p.exitCode() == 0;
}

static QVariantMap props(const QDBusConnection &b, const QString &svc, const QString &path, const QString &iface) {
    auto m = QDBusMessage::createMethodCall(svc, path, "org.freedesktop.DBus.Properties", "GetAll");
    m << iface;
    QDBusReply<QVariantMap> r = b.call(m, QDBus::Block, 1500);
    return r.isValid() ? r.value() : QVariantMap();
}

static const QString MP = QStringLiteral("org.mpris.MediaPlayer2");

static QJsonArray players() {
    auto b = QDBusConnection::sessionBus();
    QJsonArray a;
    for (const QString &n : b.interface()->registeredServiceNames().value()) {
        if (!n.startsWith(MP + ".") || a.size() >= 8) continue;
        // Plasma, tarayıcı sekmelerini de kendi adıyla yayınlar; aynı oynatıcı iki kez görünmesin
        if (n == MP + ".playerctld") continue;
        auto p = props(b, n, "/org/mpris/MediaPlayer2", MP + ".Player"), root = props(b, n, "/org/mpris/MediaPlayer2", MP);
        if (p.isEmpty()) continue;
        QVariantMap md = qdbus_cast<QVariantMap>(p["Metadata"]);
        QString st = p["PlaybackStatus"].toString();
        a.append(QJsonObject{{"id", n.mid(MP.size() + 1)}, {"name", root["Identity"].toString()}, {"title", md["xesam:title"].toString().left(200)}, {"artist", md["xesam:artist"].toStringList().join(", ").left(200)},
            {"playing", st == "Playing"}, {"next", p["CanGoNext"].toBool()}, {"prev", p["CanGoPrevious"].toBool()}});
    }
    return a;
}

QJsonValue Host::run(const QString &m, const QJsonObject &p, QString &err) {
    auto session = QDBusConnection::sessionBus(), sys = QDBusConnection::systemBus();
    if (m == "info.get") {
        QStorageInfo s(QDir::homePath());
        QJsonObject o{{"free", double(s.bytesAvailable())}, {"total", double(s.bytesTotal())}, {"system", QSysInfo::prettyProductName()}};
        auto u = props(sys, "org.freedesktop.UPower", "/org/freedesktop/UPower/devices/DisplayDevice", "org.freedesktop.UPower.Device");
        if (u["IsPresent"].toBool()) {
            o["battery"] = qRound(u["Percentage"].toDouble());
            uint st = u["State"].toUInt();
            o["charging"] = st == 1 || st == 4 || st == 5;
        }
        return o;
    }
    if (m == "media.get") return QJsonObject{{"players", players()}};
    if (m == "media.cmd") {
        static const QHash<QString, QString> c{{"toggle", "PlayPause"}, {"next", "Next"}, {"prev", "Previous"}, {"stop", "Stop"}};
        QString cmd = c.value(p["cmd"].toString()), id = p["player"].toString();
        if (cmd.isEmpty()) { err = "Bilinmeyen işlem"; return {}; }
        QJsonArray l = players();
        for (bool wantPlaying : {true, false}) {
            for (const auto &x : l) {
                QJsonObject o = x.toObject();
                // Oynatıcı adı listeden seçilir, telefondan gelen ad doğrudan kullanılmaz
                if (id.isEmpty() ? (!wantPlaying || o["playing"].toBool()) : o["id"].toString() == id) {
                    auto r = session.call(QDBusMessage::createMethodCall(MP + "." + o["id"].toString(), "/org/mpris/MediaPlayer2", MP + ".Player", cmd), QDBus::Block, 2000);
                    if (r.type() == QDBusMessage::ErrorMessage) err = "Oynatıcı yanıt vermedi";
                    return QJsonObject();
                }
            }
        }
        err = "Açık bir oynatıcı yok";
        return {};
    }
    const QString sink = QStringLiteral("@DEFAULT_AUDIO_SINK@");
    if (m == "volume.set") {
        if (p.contains("level")) {
            double v = qBound(0.0, p["level"].toDouble(), 1.0);
            if (!exec("wpctl", {"set-volume", sink, QString::number(v, 'f', 2)})) err = "Ses ayarlanamadı";
        }
        if (p.contains("muted") && !exec("wpctl", {"set-mute", sink, p["muted"].toBool() ? "1" : "0"})) err = "Ses ayarlanamadı";
        if (!err.isEmpty()) return {};
    }
    if (m == "volume.get" || m == "volume.set") {
        QString o;
        if (!exec("wpctl", {"get-volume", sink}, &o)) { err = "Ses düzeyi okunamadı"; return {}; }
        return QJsonObject{{"level", o.section(' ', 1, 1).trimmed().toDouble()}, {"muted", o.contains("MUTED")}};
    }
    if (m == "power.lock") {
        auto r = session.call(QDBusMessage::createMethodCall("org.freedesktop.ScreenSaver", "/ScreenSaver", "org.freedesktop.ScreenSaver", "Lock"), QDBus::Block, 3000);
        if (r.type() == QDBusMessage::ErrorMessage && !exec("loginctl", {"lock-session"})) err = "Ekran kilitlenemedi";
        return {};
    }
    if (m == "power.screenOff") {
        if (!exec("kscreen-doctor", {"--dpms", "off"})) err = "Ekran kapatılamadı";
        return {};
    }
    if (m == "power.suspend") {
        QDBusReply<QString> can = sys.call(QDBusMessage::createMethodCall("org.freedesktop.login1", "/org/freedesktop/login1", "org.freedesktop.login1.Manager", "CanSuspend"), QDBus::Block, 2000);
        if (!can.isValid() || can.value() != "yes") { err = "Bu bilgisayar uyku kipini desteklemiyor"; return {}; }
        QThreadPool::globalInstance()->start([] { // önce telefona yanıt gitsin
            QThread::msleep(1200);
            auto q = QDBusMessage::createMethodCall("org.freedesktop.login1", "/org/freedesktop/login1", "org.freedesktop.login1.Manager", "Suspend");
            q << false;
            QDBusConnection::systemBus().call(q, QDBus::Block, 5000);
        });
        return {};
    }
    if (m == "screen.get") {
        QTemporaryDir d;
        QString f = d.filePath("e.png");
        if (!d.isValid() || !exec("spectacle", {"-b", "-n", "-f", "-o", f}, nullptr, 9000) || !QFile::exists(f)) { err = "Ekran görüntüsü alınamadı. Spectacle kurulu mu?"; return {}; }
        QImage i(f);
        if (i.isNull()) { err = "Ekran görüntüsü okunamadı"; return {}; }
        if (i.width() > 1920) i = i.scaledToWidth(1920, Qt::SmoothTransformation);
        QByteArray j;
        QBuffer b(&j);
        b.open(QIODevice::WriteOnly);
        i.convertToFormat(QImage::Format_RGB888).save(&b, "JPEG", 72);
        return QJsonObject{{"jpeg", QString::fromLatin1(j.toBase64())}};
    }
    if (m == "command.exec") {
        // Komut yalnızca bu bilgisayarda tanımlanmış olabilir, telefon kimliğini gönderir
        if (!QProcess::startDetached("/bin/sh", {"-c", p["cmd"].toString()}, QDir::homePath())) err = "Komut başlatılamadı";
        return {};
    }
    err = "Bu bilgisayar bu işlemi desteklemiyor";
    return {};
}
