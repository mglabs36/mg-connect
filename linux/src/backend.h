#pragma once
#include <QElapsedTimer>
#include <QHash>
#include <QJSValue>
#include <QNetworkAccessManager>
#include <QObject>
#include <QQuickImageProvider>
#include <QSettings>
#include <QThread>
#include <QVariantMap>
#include <atomic>

class Avahi;
class Host;
class Notifier;
class QSystemTrayIcon;

// Ortak çekirdek ile arayüz arasındaki köprü. Çekirdek ağ beklerken bloklayabilir, bu yüzden çağrılar arka iş parçacığında yapılır.
class Backend : public QObject {
    Q_OBJECT
    Q_CLASSINFO("D-Bus Interface", "org.mgconnect.App")
    Q_PROPERTY(QVariantMap state READ state NOTIFY stateChanged)
    Q_PROPERTY(QString theme READ theme WRITE setTheme NOTIFY themeChanged)
    Q_PROPERTY(bool autostart READ autostart WRITE setAutostart NOTIFY autostartChanged)
    Q_PROPERTY(QString newVersion READ newVersion NOTIFY newVersionChanged)
    Q_PROPERTY(bool updateCheck READ updateCheck WRITE setUpdateCheck NOTIFY newVersionChanged)
    Q_PROPERTY(QString error READ error NOTIFY errorChanged)
    Q_PROPERTY(QString cameraStream READ cameraStream NOTIFY cameraChanged)
    Q_PROPERTY(QString cameraName READ cameraName NOTIFY cameraChanged)
    Q_PROPERTY(int cameraSeq READ cameraSeq NOTIFY cameraFrame)
    Q_PROPERTY(QStringList pendingFiles READ pendingFiles NOTIFY pendingFilesChanged)
public:
    explicit Backend(QObject *parent = nullptr);
    ~Backend() override;
    bool start();
    QVariantMap state() const { return m_state; }
    QString theme() const { return m_settings.value("theme", "system").toString(); }
    void setTheme(const QString &t);
    bool autostart() const;
    void setAutostart(bool on);
    QString newVersion() const { return updateCheck() ? m_newVersion : QString(); }
    bool updateCheck() const { return m_settings.value("updateCheck", true).toBool(); }
    void setUpdateCheck(bool on);
    QString error() const { return m_error; }
    QString cameraStream() const { return m_stream; }
    QString cameraName() const { return m_streamName; }
    int cameraSeq() const { return m_seq; }
    QStringList pendingFiles() const { return m_pending; }
    QImage cameraImage() const { return m_frame; }
    void setTray(QSystemTrayIcon *t) { m_tray = t; }

    Q_INVOKABLE void call(const QVariantMap &req, const QJSValue &cb = {});
    Q_INVOKABLE void sendUrls(const QString &device, const QList<QUrl> &urls, const QJSValue &cb = {});
    Q_INVOKABLE void sendPending(const QString &device);
    Q_INVOKABLE void clearPending();
    Q_INVOKABLE void sendClipboard(const QString &device);
    Q_INVOKABLE void openUpdate();
    Q_INVOKABLE void copyText(const QString &t);
    Q_INVOKABLE void openPath(const QString &path, bool folder);
    Q_INVOKABLE QString localPath(const QUrl &u) const { return u.toLocalFile(); }

    static QJsonObject coreCall(const QJsonObject &req);
    void post(const QJsonObject &req); // yanıtı beklenmeyen çağrı

public Q_SLOTS: // D-Bus: ikinci kez açılan uygulama ve Dolphin menüsü buradan seslenir
    Q_SCRIPTABLE void Show(const QString &token = {});
    Q_SCRIPTABLE void SendFiles(const QStringList &paths);
    Q_SCRIPTABLE void OpenUrl(const QString &url);
    Q_SCRIPTABLE void Do(const QString &action, const QString &token = {}); // settings, transfers, pair, clipboard, sync

Q_SIGNALS:
    void stateChanged();
    void themeChanged();
    void autostartChanged();
    void newVersionChanged();
    void errorChanged();
    void cameraChanged();
    void cameraFrame();
    void pendingFilesChanged();
    void toast(const QString &text, bool bad);
    void showWindow(const QString &token);
    void textReceived(const QString &name, const QString &text);
    void pairLink(const QString &url);
    void openPage(const QString &name);

private:
    void onEvent(const QJsonObject &e);
    void netChanged();
    void say(const QString &text, bool bad);
    void run(const QJsonObject &req, const QString &done);
    void checkUpdate();
    QNetworkAccessManager *m_net = nullptr;
    QString m_newVersion;
    QVariantMap m_state;
    QSettings m_settings;
    QString m_error, m_stream, m_streamName, m_lastClip;
    QStringList m_pending;
    QImage m_frame;
    int m_seq = 0, m_callId = 0;
    QHash<int, QJSValue> m_callbacks;
    bool m_running = false;
    QElapsedTimer m_up;
    std::atomic<bool> m_stop{false};
    QThread *m_events = nullptr;
    Avahi *m_avahi = nullptr;
    Host *m_host = nullptr;
    Notifier *m_notifier = nullptr;
    QSystemTrayIcon *m_tray = nullptr;
    friend class CameraProvider;
};

class CameraProvider : public QQuickImageProvider {
public:
    explicit CameraProvider(Backend *b) : QQuickImageProvider(QQuickImageProvider::Image), m_b(b) {}
    QImage requestImage(const QString &, QSize *size, const QSize &) override {
        QImage i = m_b->cameraImage();
        if (size) *size = i.size();
        return i;
    }
private:
    Backend *m_b;
};

// Uygulamanın kendi simgelerini istenen renge boyayarak verir: image://ico/ad/RRGGBB
class IconProvider : public QQuickImageProvider {
public:
    IconProvider() : QQuickImageProvider(QQuickImageProvider::Pixmap) {}
    QPixmap requestPixmap(const QString &id, QSize *size, const QSize &req) override;
};
