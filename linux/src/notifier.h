#pragma once
#include <QHash>
#include <QObject>
#include <QPair>
class QSystemTrayIcon;

// Plasma bildirimleri (org.freedesktop.Notifications). Düğmelere basılınca action sinyali gelir.
class Notifier : public QObject {
    Q_OBJECT
public:
    explicit Notifier(QObject *parent);
    void show(const QString &key, const QString &title, const QString &body, const QString &kind, const QString &data, const QList<QPair<QString, QString>> &actions, bool stay);
    void close(const QString &key);
    void setTray(QSystemTrayIcon *t, const QString &tip);
Q_SIGNALS:
    void action(const QString &kind, const QString &data, const QString &act);
private Q_SLOTS:
    void invoked(uint id, const QString &act);
    void closed(uint id, uint reason);
private:
    struct Item { QString key, kind, data; };
    QHash<uint, Item> m_items;
    QHash<QString, uint> m_ids;
    QString m_tip;
};
