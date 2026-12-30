#include "notifier.h"
#include <QDBusConnection>
#include <QDBusMessage>
#include <QDBusReply>
#include <QSystemTrayIcon>

static const QString N = QStringLiteral("org.freedesktop.Notifications");
static const QString P = QStringLiteral("/org/freedesktop/Notifications");

Notifier::Notifier(QObject *parent) : QObject(parent) {
    auto b = QDBusConnection::sessionBus();
    b.connect(N, P, N, "ActionInvoked", this, SLOT(invoked(uint,QString)));
    b.connect(N, P, N, "NotificationClosed", this, SLOT(closed(uint,uint)));
}

void Notifier::show(const QString &key, const QString &title, const QString &body, const QString &kind, const QString &data, const QList<QPair<QString, QString>> &actions, bool stay) {
    QStringList a;
    if (!kind.isEmpty() && kind != "phone") a << "default" << "Aç";
    for (const auto &x : actions) if (x.first != "default") a << x.first << x.second;
    QVariantMap h{{"desktop-entry", "org.mgconnect.App"}};
    if (stay) h["urgency"] = QVariant::fromValue(uchar(2));
    auto m = QDBusMessage::createMethodCall(N, P, N, "Notify");
    // Gövde HTML sayılır, ağdan gelen metin kaçışlanır
    m << "MG Connect" << m_ids.value(key, 0u) << "org.mgconnect.App" << title << body.toHtmlEscaped() << a << h << (stay ? 0 : -1);
    QDBusReply<uint> r = QDBusConnection::sessionBus().call(m, QDBus::Block, 1500);
    if (!r.isValid()) return;
    m_ids[key] = r.value();
    m_items[r.value()] = {key, kind, data};
}

void Notifier::close(const QString &key) {
    uint id = m_ids.take(key);
    if (!id) return;
    m_items.remove(id);
    auto m = QDBusMessage::createMethodCall(N, P, N, "CloseNotification");
    m << id;
    QDBusConnection::sessionBus().asyncCall(m);
}

void Notifier::invoked(uint id, const QString &act) {
    if (!m_items.contains(id)) return;
    Item i = m_items[id];
    close(i.key);
    Q_EMIT action(i.kind, i.data, act);
}

void Notifier::closed(uint id, uint) { m_ids.remove(m_items.take(id).key); }

void Notifier::setTray(QSystemTrayIcon *t, const QString &tip) {
    if (tip != m_tip) t->setToolTip(m_tip = tip);
}
