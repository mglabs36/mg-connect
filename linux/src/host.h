#pragma once
#include <QJsonObject>
#include <QObject>
class Portal;

// Telefondan gelen istekleri bilgisayarda yerine getirir. İzin denetimi buraya gelmeden önce çekirdekte yapılmıştır.
class Host : public QObject {
    Q_OBJECT
public:
    explicit Host(QObject *parent);
    void handle(const QString &req, const QString &method, const QJsonObject &p);
    static QJsonValue run(const QString &method, const QJsonObject &p, QString &err); // arka iş parçacığında çalışır
private:
    static void reply(const QString &req, const QJsonValue &r, const QString &err);
    Portal *m_portal;
};
