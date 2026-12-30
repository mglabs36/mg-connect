#pragma once
#include <QDBusConnection>
#include <QDBusMessage>
#include <QHash>
#include <QObject>
#include <QSet>

// Fedora'nın kendi Avahi hizmeti üzerinden Bonjour/mDNS keşfi. iPhone bilgisayarı yalnızca bu yoldan bulabilir.
class Avahi : public QObject {
    Q_OBJECT
public:
    Avahi(const QString &id, int port, QObject *parent);
    void setName(const QString &n);
Q_SIGNALS:
    void found(const QString &id, const QString &name, const QString &os, const QString &host, int port);
    void lost(const QString &id);
private Q_SLOTS:
    void itemNew(int iface, int proto, const QString &name, const QString &type, const QString &domain, uint flags);
    void itemRemove(int iface, int proto, const QString &name, const QString &type, const QString &domain, uint flags);
    void owner(const QString &name, const QString &old, const QString &now);
private:
    void publish();
    void browse();
    QString m_id, m_name, m_group, m_browser;
    int m_port;
    QHash<QString, QSet<int>> m_seen;
};
