#pragma once
#include <QDBusMessage>
#include <QObject>
#include <functional>

// Sunum kumandası Wayland'de tuşları masaüstünün RemoteDesktop portalı üzerinden basar.
// Plasma ilk kullanımda ekranda izin sorar; uygulama izinsiz tuş basamaz.
class Portal : public QObject {
    Q_OBJECT
public:
    explicit Portal(QObject *parent) : QObject(parent) {}
    void key(int keysym, std::function<void(QString)> done);
private Q_SLOTS:
    void response(uint code, const QVariantMap &res, const QDBusMessage &m);
    void sessionClosed();
private:
    void open();
    void request(const char *method, QVariantList args, QVariantMap opt);
    void finish(const QString &err);
    void press(int keysym);
    enum { Idle, Creating, Selecting, Starting, Ready } m_step = Idle;
    QString m_session, m_path;
    QList<QPair<int, std::function<void(QString)>>> m_wait;
    int m_n = 0;
};
