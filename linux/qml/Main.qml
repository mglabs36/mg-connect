import QtQuick
import QtQuick.Controls
import QtQuick.Dialogs
import QtQuick.Layouts

ApplicationWindow {
    // Pencere kapalıyken çekirdek seyrek çalışır
    onVisibleChanged: backend.call({ m: "ui", on: visible })
    Component.onCompleted: backend.call({ m: "ui", on: visible })
    id: win
    property var st: backend.state
    property string page: "home"
    property string device
    property string target
    readonly property var dev: (st.devices || []).find(d => d.id === device && d.paired) || null
    readonly property int activeN: (st.transfers || []).filter(t => ["active", "queued", "waiting", "paused", "offered"].includes(t.state)).length
    width: 1080; height: 740
    minimumWidth: 720; minimumHeight: 520
    title: "MG Connect"
    color: Theme.bg
    Behavior on color { ColorAnimation { duration: 200 } }

    function toast(t, bad) { toastT.text = t; toastB.bad = bad; toastB.opacity = 1; hide.restart() }
    function pickFor(id) { target = id; files.open() }
    function pickFolderFor(id) { target = id; folder.open() }
    onDevChanged: if (page === "device" && !dev) page = "home"

    FileDialog { id: files; title: "Gönderilecek dosyalar"; fileMode: FileDialog.OpenFiles; onAccepted: backend.sendUrls(win.target, selectedFiles) }
    FolderDialog { id: folder; title: "Gönderilecek klasör"; onAccepted: backend.sendUrls(win.target, [selectedFolder]) }
    Connections {
        target: backend
        function onToast(text, bad) { win.toast(text, bad) }
        function onPairLink(url) { link.url = url; link.open() }
        function onOpenPage(name) { if (name === "pair") { win.page = "home"; qrs.open() } else { qrs.close(); win.page = name } }
    }

    RowLayout {
        anchors.fill: parent
        spacing: 0
        Rectangle {
            Layout.fillHeight: true
            Layout.preferredWidth: win.width < 900 ? 76 : 224
            color: Theme.side
            readonly property bool small: win.width < 900
            id: side
            Column {
                anchors { fill: parent; margins: 14; topMargin: 24 }
                spacing: 4
                Row {
                    spacing: 12; bottomPadding: 24; leftPadding: side.small ? 5 : 8
                    Image { source: "qrc:/qt/qml/MGConnect/data/logo.svg"; sourceSize: Qt.size(38, 32); anchors.verticalCenter: nm.verticalCenter }
                    Text { id: nm; visible: !side.small; text: "MG Connect"; color: Theme.text; font.pixelSize: 18; font.weight: Font.Bold; height: 32; verticalAlignment: Text.AlignVCenter }
                }
                Repeater {
                    model: [["home", "Cihazlarım", "smartphone"], ["transfers", "Aktarımlar", "folder-download"], ["settings", "Ayarlar", "configure"]]
                    AbstractButton {
                        id: nav
                        readonly property bool on: win.page === modelData[0] || (win.page === "device" && modelData[0] === "home")
                        width: parent.width; height: 44
                        hoverEnabled: true
                        text: modelData[1]
                        onClicked: win.page = modelData[0]
                        background: Rectangle { radius: 13; color: nav.on ? Theme.a(Theme.blue, .16) : nav.hovered ? Theme.a(Theme.text, .05) : "transparent"; border.width: nav.visualFocus ? 2 : 0; border.color: Theme.blue; Behavior on color { ColorAnimation { duration: 140 } } }
                        contentItem: Item {
                            Ico { id: ni; x: side.small ? (parent.width - 20) / 2 : 14; anchors.verticalCenter: parent.verticalCenter; name: modelData[2]; color: nav.on ? Theme.blue : Theme.dim }
                            Text { visible: !side.small; anchors { left: ni.right; leftMargin: 13; verticalCenter: parent.verticalCenter } text: nav.text; color: nav.on ? Theme.text : Theme.dim; font.pixelSize: 15; font.weight: nav.on ? Font.DemiBold : Font.Medium }
                            Rectangle { visible: modelData[0] === "transfers" && win.activeN > 0; anchors { right: parent.right; rightMargin: side.small ? 4 : 12; verticalCenter: parent.verticalCenter; verticalCenterOffset: side.small ? -10 : 0 } width: 20; height: 20; radius: 10; color: Theme.blue
                                Text { anchors.centerIn: parent; text: win.activeN; color: Theme.dark ? "#0a0c15" : "#ffffff"; font.pixelSize: 11; font.weight: Font.Bold } }
                        }
                        HoverHandler { cursorShape: Qt.PointingHandCursor }
                    }
                }
            }
        }
        Item {
            Layout.fillWidth: true; Layout.fillHeight: true
            Column {
                visible: backend.error !== ""
                anchors.centerIn: parent; width: parent.width - 80; spacing: 10
                Text { width: parent.width; text: "MG Connect başlatılamadı"; color: Theme.text; font.pixelSize: 20; font.weight: Font.Bold }
                Text { width: parent.width; wrapMode: Text.Wrap; text: backend.error; color: Theme.bad; font.pixelSize: 14 }
            }
            component Fade: Loader { anchors.fill: parent; opacity: active ? 1 : 0; Behavior on opacity { NumberAnimation { duration: 170 } } }
            Fade { active: win.page === "home" && !backend.error; sourceComponent: HomePage { st: win.st; onOpen: id => { win.device = id; win.page = "device" }; onQr: qrs.open(); onManual: man.open() } }
            Fade { active: win.page === "device"; sourceComponent: DevicePage { d: win.dev || ({}); onBack: win.page = "home" } }
            Fade { active: win.page === "transfers"; sourceComponent: TransfersPage { st: win.st } }
            Fade { active: win.page === "settings"; sourceComponent: SettingsPage { st: win.st } }
        }
    }

    PromptSheet { p: (win.st.prompts || [])[0] || null }
    QrSheet { id: qrs; readonly property bool used: visible && (win.st.prompts || []).some(p => p.kind === "pair"); onUsedChanged: if (used) close() }
    SendSheet { devices: win.st.devices || [] }
    CameraWindow {}
    Sheet {
        id: man
        title: "IP adresiyle ekle"
        note: "Telefonun adresi, telefondaki MG Connect ayarlarında yazar."
        function go() {
            const m = ip.text.trim().match(/^([0-9.]+|\[?[0-9a-fA-F:]+\]?)(?::(\d+))?$/)
            if (!m) { win.toast("Geçerli bir IP adresi yaz", true); return }
            busy = true
            backend.call({ m: "peer.add", host: m[1].replace(/[\[\]]/g, ""), port: Number(m[2] || 0) }, (ok, r, e) => { busy = false; if (!ok) { win.toast("Cihaza ulaşılamadı", true); return } close(); backend.call({ m: "pair.start", device: r }) })
        }
        property bool busy: false
        onOpened: ip.forceActiveFocus()
        Field { id: ip; width: parent.width; placeholderText: "192.168.1.20"; onAccepted: man.go() }
        Row { spacing: 10; anchors.right: parent.right
            Btn { text: "Vazgeç"; onClicked: man.close() }
            Btn { text: man.busy ? "Aranıyor…" : "Bağlan"; primary: true; enabled: !man.busy && ip.text; onClicked: man.go() } }
    }
    Sheet {
        id: link
        property string url
        title: "Bu bağlantıyla eşleştirme başlatılsın mı?"
        note: "Bağlantıyı kendi cihazın göstermiyorsa vazgeç."
        Row { spacing: 10; anchors.right: parent.right
            Btn { text: "Vazgeç"; onClicked: link.close() }
            Btn { text: "Eşleştir"; primary: true; onClicked: { link.close(); backend.call({ m: "pair.qr.scan", url: link.url }) } } }
    }
    Rectangle {
        id: toastB
        property bool bad: false
        parent: Overlay.overlay
        z: 10
        anchors { bottom: parent.bottom; bottomMargin: 28; horizontalCenter: parent.horizontalCenter }
        width: Math.min(toastT.implicitWidth + 40, win.width - 60); height: toastT.implicitHeight + 24; radius: 16
        color: Theme.dark ? "#2a3049" : "#1c2136"
        border.color: bad ? Theme.bad : "transparent"
        opacity: 0; visible: opacity > 0
        Behavior on opacity { NumberAnimation { duration: 180 } }
        Text { id: toastT; anchors.centerIn: parent; width: Math.min(implicitWidth, win.width - 100); wrapMode: Text.Wrap; color: "#ffffff"; font.pixelSize: 14; textFormat: Text.PlainText }
        Timer { id: hide; interval: 3600; onTriggered: toastB.opacity = 0 }
    }

    // Derleme sınaması için sayfa hazırlar, görüntüyü C++ tarafı alır
    function stage(name, theme) {
        backend.theme = theme
        qrs.close()
        if (name === "device") win.device = ((win.st.devices || []).find(d => d.paired) || {}).id || ""
        if (name === "qr") { win.page = "home"; qrs.open() } else win.page = name
    }
}
