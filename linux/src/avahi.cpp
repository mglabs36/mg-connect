#include "avahi.h"
#include <QDBusMetaType>
#include <QDBusObjectPath>
#include <QDBusPendingCallWatcher>
#include <QDBusReply>
#include <QTimer>

static const QString S = QStringLiteral("org.freedesktop.Avahi");
static const QString TYPE = QStringLiteral("_mgconnect._tcp");
static QDBusMessage msg(const QString &path, const char *iface, const char *m) { return QDBusMessage::createMethodCall(S, path, S + "." + iface, m); }

Avahi::Avahi(const QString &id, int port, QObject *parent) : QObject(parent), m_id(id), m_port(port) {
    qDBusRegisterMetaType<QList<QByteArray>>();
    auto b = QDBusConnection::systemBus();
    // Avahi yanıt dönmeden sinyal yollayabilir, bu yüzden yol belirtmeden önceden dinlenir
    b.connect(S, QString(), S + ".ServiceBrowser", "ItemNew", this, SLOT(itemNew(int,int,QString,QString,QString,uint)));
    b.connect(S, QString(), S + ".ServiceBrowser", "ItemRemove", this, SLOT(itemRemove(int,int,QString,QString,QString,uint)));
    b.connect("org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "NameOwnerChanged", {S}, QString(), this, SLOT(owner(QString,QString,QString)));
    browse();
}

void Avahi::owner(const QString &, const QString &, const QString &now) {
    m_group.clear();
    m_seen.clear();
    if (!now.isEmpty()) QTimer::singleShot(500, this, [this] { browse(); publish(); }); // Avahi yeniden başladı
}

void Avahi::setName(const QString &n) {
    if (n == m_name) return;
    m_name = n;
    publish();
}

void Avahi::browse() {
    auto m = msg("/", "Server", "ServiceBrowserNew");
    m << -1 << 0 << TYPE << QString() << 0u;
    QDBusConnection::systemBus().asyncCall(m);
}

void Avahi::publish() {
    if (m_name.isEmpty()) return;
    auto b = QDBusConnection::systemBus();
    if (!m_group.isEmpty()) b.call(msg(m_group, "EntryGroup", "Reset"), QDBus::Block, 2000);
    else {
        QDBusReply<QDBusObjectPath> r = b.call(msg("/", "Server", "EntryGroupNew"), QDBus::Block, 2000);
        if (!r.isValid()) { qWarning("Avahi çalışmıyor, cihazlar yalnızca UDP ile bulunacak"); return; }
        m_group = r.value().path();
    }
    QList<QByteArray> txt{"id=" + m_id.toUtf8(), "name=" + m_name.toUtf8(), "os=linux"};
    auto m = msg(m_group, "EntryGroup", "AddService");
    // Hizmet adı ağda tek olmalı
    m << -1 << -1 << 0u << QStringLiteral("mgc-") + m_id.left(16) << TYPE << QString() << QString() << QVariant::fromValue(ushort(m_port)) << QVariant::fromValue(txt);
    auto r = b.call(m, QDBus::Block, 2000);
    if (r.type() == QDBusMessage::ErrorMessage) { qWarning("Avahi yayını: %s", qPrintable(r.errorMessage())); return; }
    b.call(msg(m_group, "EntryGroup", "Commit"), QDBus::Block, 2000);
}

void Avahi::itemNew(int iface, int proto, const QString &name, const QString &type, const QString &domain, uint) {
    if (type != TYPE || name == "mgc-" + m_id.left(16)) return;
    auto m = msg("/", "Server", "ResolveService");
    m << iface << proto << name << type << domain << 0 << 0u;
    auto *w = new QDBusPendingCallWatcher(QDBusConnection::systemBus().asyncCall(m), this);
    connect(w, &QDBusPendingCallWatcher::finished, this, [this, w, name, iface] {
        w->deleteLater();
        auto a = w->reply().arguments();
        if (w->isError() || a.size() < 11) return;
        QHash<QString, QString> t;
        for (const QByteArray &x : qdbus_cast<QList<QByteArray>>(a[9])) t[QString::fromUtf8(x.left(x.indexOf('=')))] = QString::fromUtf8(x.mid(x.indexOf('=') + 1));
        QString id = t["id"];
        if (id.isEmpty() || id == m_id) return;
        m_seen[name + "|" + id] << iface;
        Q_EMIT found(id, t["name"], t["os"], a[7].toString(), a[8].toInt());
    });
}

void Avahi::itemRemove(int iface, int, const QString &name, const QString &, const QString &, uint) {
    for (auto it = m_seen.begin(); it != m_seen.end(); ++it) {
        if (it.key().section('|', 0, 0) != name) continue;
        it->remove(iface);
        if (it->isEmpty()) {
            QString id = it.key().section('|', 1);
            m_seen.erase(it);
            Q_EMIT lost(id);
        }
        return;
    }
}
