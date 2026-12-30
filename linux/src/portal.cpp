#include "portal.h"
#include <QDBusConnection>
#include <QDBusObjectPath>
#include <QDBusReply>
#include <QRandomGenerator>
#include <QSettings>
#include <QTimer>

static const QString S = QStringLiteral("org.freedesktop.portal.Desktop"), P = QStringLiteral("/org/freedesktop/portal/desktop"), I = QStringLiteral("org.freedesktop.portal.RemoteDesktop");

void Portal::key(int keysym, std::function<void(QString)> done) {
    if (m_step == Ready) { press(keysym); done({}); return; }
    if (m_wait.size() > 4) { done("Bilgisayardaki izin penceresi yanıt bekliyor"); return; }
    m_wait.append({keysym, done});
    if (m_step == Idle) open();
}

void Portal::request(const char *method, QVariantList args, QVariantMap opt) {
    auto b = QDBusConnection::sessionBus();
    QString tok = QStringLiteral("mgc%1_%2").arg(QRandomGenerator::global()->generate()).arg(++m_n);
    opt["handle_token"] = tok;
    m_path = "/org/freedesktop/portal/desktop/request/" + b.baseService().mid(1).replace('.', '_') + "/" + tok;
    b.connect(S, m_path, "org.freedesktop.portal.Request", "Response", this, SLOT(response(uint,QVariantMap,QDBusMessage)));
    auto m = QDBusMessage::createMethodCall(S, P, I, method);
    args << QVariant(opt);
    m.setArguments(args);
    QDBusMessage r = b.call(m, QDBus::Block, 5000);
    if (r.type() == QDBusMessage::ErrorMessage) finish("Masaüstü uzaktan kumandayı desteklemiyor: " + r.errorMessage());
}

void Portal::open() {
    m_step = Creating;
    QTimer::singleShot(60000, this, [this] { if (m_step != Ready && m_step != Idle) finish("Bilgisayarda izin verilmedi"); });
    request("CreateSession", {}, {{"session_handle_token", QStringLiteral("mgc%1").arg(QRandomGenerator::global()->generate())}});
}

void Portal::response(uint code, const QVariantMap &res, const QDBusMessage &m) {
    if (m.path() != m_path) return;
    if (code != 0) { finish("Bilgisayarda izin verilmedi"); return; }
    QSettings st("MGConnect", "mg-connect");
    if (m_step == Creating) {
        m_session = res["session_handle"].toString();
        QDBusConnection::sessionBus().connect(S, m_session, "org.freedesktop.portal.Session", "Closed", this, SLOT(sessionClosed()));
        m_step = Selecting;
        QVariantMap o{{"types", 1u}, {"persist_mode", 2u}};
        if (QString t = st.value("portalToken").toString(); !t.isEmpty()) o["restore_token"] = t;
        request("SelectDevices", {QVariant::fromValue(QDBusObjectPath(m_session))}, o);
    } else if (m_step == Selecting) {
        m_step = Starting;
        request("Start", {QVariant::fromValue(QDBusObjectPath(m_session)), QString()}, {});
    } else if (m_step == Starting) {
        if (res.contains("restore_token")) st.setValue("portalToken", res["restore_token"]);
        if (!(res["devices"].toUInt() & 1)) { finish("Klavye izni verilmedi"); return; }
        m_step = Ready;
        auto l = std::exchange(m_wait, {});
        for (auto &w : l) { press(w.first); w.second({}); }
    }
}

void Portal::finish(const QString &err) {
    m_step = Idle;
    if (!m_session.isEmpty()) QDBusConnection::sessionBus().asyncCall(QDBusMessage::createMethodCall(S, m_session, "org.freedesktop.portal.Session", "Close"));
    m_session.clear();
    auto l = std::exchange(m_wait, {});
    for (auto &w : l) w.second(err);
}

void Portal::sessionClosed() { m_session.clear(); m_step = Idle; }

void Portal::press(int keysym) {
    for (uint down : {1u, 0u}) {
        auto m = QDBusMessage::createMethodCall(S, P, I, "NotifyKeyboardKeysym");
        m << QVariant::fromValue(QDBusObjectPath(m_session)) << QVariantMap{} << keysym << down;
        QDBusConnection::sessionBus().asyncCall(m);
    }
}
