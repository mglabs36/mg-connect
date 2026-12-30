import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Flickable {
    id: page
    property var st: ({})
    signal open(string id)
    signal qr
    signal manual
    readonly property var paired: (st.devices || []).filter(d => d.paired)
    readonly property var nearby: (st.devices || []).filter(d => !d.paired)
    readonly property var live: st.transfers || []
    readonly property int online: paired.filter(d => d.connected).length
    contentHeight: col.height + 72
    boundsBehavior: Flickable.StopAtBounds
    clip: true
    ScrollBar.vertical: ScrollBar {}

    Column {
        id: col
        x: 36; y: 32
        width: page.width - 72
        spacing: 26

        RowLayout {
            width: parent.width
            PageTitle {
                Layout.fillWidth: true
                text: "Cihazlarım"
                note: page.online ? page.online + " cihaz bağlı" : page.paired.length ? "Bağlı cihaz yok. Aynı ağa giren cihaz kendiliğinden bağlanır." : "Telefonunu ekleyerek başla"
            }
            Btn { text: "IP ile ekle"; ico: "network-wired"; onClicked: page.manual() }
            Btn { text: "QR ile eşleştir"; primary: true; ico: "view-barcode-qr"; onClicked: page.qr() }
        }

        Card {
            visible: backend.newVersion !== ""
            width: parent.width; height: 68
            color: Qt.tint(Theme.card, Theme.a(Theme.blue, .1))
            Text { anchors { left: parent.left; leftMargin: 20; right: ub.left; rightMargin: 14; verticalCenter: parent.verticalCenter } elide: Text.ElideRight; text: "MG Connect " + backend.newVersion + " çıktı"; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
            Btn { id: ub; anchors { right: parent.right; rightMargin: 14; verticalCenter: parent.verticalCenter } text: "Nasıl güncellenir"; ico: "folder-sync"; onClicked: backend.openUpdate() }
        }

        Card { // hiç cihaz yokken
            visible: !page.paired.length
            width: parent.width; height: 210
            Column {
                anchors.centerIn: parent
                width: parent.width - 60
                spacing: 12
                Image { source: "qrc:/qt/qml/MGConnect/data/logo.svg"; sourceSize: Qt.size(96, 80); anchors.horizontalCenter: parent.horizontalCenter }
                Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: "Henüz eşleşmiş cihaz yok"; color: Theme.text; font.pixelSize: 17; font.weight: Font.DemiBold }
                Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 14; text: "Telefonunda MG Connect'i aç ve QR kodunu okut. İki cihaz da aynı Wi-Fi ağında olmalı." }
            }
        }

        GridLayout {
            visible: page.paired.length
            width: parent.width
            columns: Math.max(1, Math.floor(width / 330))
            columnSpacing: 16; rowSpacing: 16
            Repeater {
                model: page.paired.length
                Card {
                    id: dc
                    property var d: page.paired[index] || ({})
                    property var info: d.info || ({})
                    Layout.fillWidth: true
                    Layout.preferredHeight: 168
                    hoverable: true
                    onClicked: page.open(d.id)
                    border.color: drop.containsDrag ? Theme.blue : activeFocus ? Theme.blue : Theme.line
                    border.width: drop.containsDrag || activeFocus ? 2 : 1
                    DropArea { id: drop; anchors.fill: parent; enabled: !!dc.d.connected; onDropped: e => { if (e.hasUrls) backend.sendUrls(dc.d.id, e.urls) } }
                    OsBadge { id: bd; x: 20; y: 20; os: dc.d.os || ""; on: !!dc.d.connected }
                    Column {
                        anchors { left: bd.right; leftMargin: 14; right: parent.right; rightMargin: 18; verticalCenter: bd.verticalCenter }
                        spacing: 4
                        Text { width: parent.width; text: dc.d.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 17; font.weight: Font.DemiBold; elide: Text.ElideRight }
                        Row {
                            spacing: 8
                            Pulse { on: !!dc.d.connected; anchors.verticalCenter: parent.verticalCenter }
                            Text { color: dc.d.connected ? Theme.ok : Theme.dim; font.pixelSize: 13; text: dc.d.connected ? "Bağlı" : "Çevrimdışı, " + Theme.ago(dc.d.lastSeen) }
                        }
                    }
                    Row {
                        anchors { left: parent.left; leftMargin: 20; bottom: parent.bottom; bottomMargin: 62 }
                        spacing: 14
                        visible: !!dc.d.connected
                        Text { visible: dc.info.battery !== undefined; text: "Pil %" + dc.info.battery + (dc.info.charging ? ", şarjda" : ""); color: Theme.dim; font.pixelSize: 13 }
                        Text { visible: !!dc.info.total; text: Theme.size(dc.info.free || 0) + " boş"; color: Theme.dim; font.pixelSize: 13 }
                    }
                    Row {
                        anchors { left: parent.left; leftMargin: 16; bottom: parent.bottom; bottomMargin: 16 }
                        spacing: 8
                        Btn { text: "Dosya gönder"; ico: "document-send"; enabled: !!dc.d.connected; onClicked: win.pickFor(dc.d.id) }
                        Btn { ico: "edit-paste"; ToolTip.text: "Panoyu gönder"; ToolTip.visible: hovered; enabled: !!dc.d.connected; onClicked: backend.sendClipboard(dc.d.id) }
                    }
                }
            }
        }

        Column {
            visible: page.live.length
            width: parent.width; spacing: 12
            Text { text: "Süren aktarımlar"; color: Theme.text; font.pixelSize: 17; font.weight: Font.DemiBold }
            Repeater { model: page.live.length; TransferRow { t: page.live[index] || ({}) } }
        }

        Column {
            width: parent.width; spacing: 12
            Row {
                spacing: 10
                Text { text: "Yakındaki cihazlar"; color: Theme.text; font.pixelSize: 17; font.weight: Font.DemiBold }
                BusyIndicator { width: 20; height: 20; running: page.visible && !page.nearby.length; palette.dark: Theme.blue; anchors.verticalCenter: parent.verticalCenter }
            }
            Text { visible: !page.nearby.length; width: parent.width; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 14; text: "Aranıyor. Bulunamazsa telefonda uygulamanın açık olduğuna ve aynı ağa bağlı olduğuna bak." }
            Repeater {
                model: page.nearby.length
                Card {
                    property var d: page.nearby[index] || ({})
                    width: parent.width; height: 72
                    OsBadge { id: nb; x: 14; anchors.verticalCenter: parent.verticalCenter; width: 44; height: 44; os: parent.d.os || ""; on: false }
                    Column {
                        anchors { left: nb.right; leftMargin: 14; right: pb.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
                        Text { width: parent.width; elide: Text.ElideRight; text: d.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                        Text { text: Theme.osName(d.os) + "  ·  " + (d.addr || ""); color: Theme.dim; font.pixelSize: 13 }
                    }
                    Btn { id: pb; anchors { right: parent.right; rightMargin: 16; verticalCenter: parent.verticalCenter } text: "Eşleştir"; onClicked: backend.call({ m: "pair.start", device: d.id }) }
                }
            }
        }

        Column {
            property var h: (page.st.history || []).slice(0, 4)
            id: last
            visible: h.length
            width: parent.width; spacing: 10
            Text { text: "Son aktarımlar"; color: Theme.text; font.pixelSize: 17; font.weight: Font.DemiBold }
            Card {
                width: parent.width; height: hc.height + 12
                Column { id: hc; y: 6; width: parent.width; Repeater { model: last.h.length; HistoryRow { h: last.h[index] || ({}) } } }
            }
        }
    }
    component HistoryRow: Item {
        property var h: ({})
        width: parent.width; height: 52
        Ico { id: hi; x: 18; anchors.verticalCenter: parent.verticalCenter; name: h.dir === "out" ? "go-up" : "go-down"; color: h.dir === "out" ? Theme.violet : Theme.blue }
        Text { anchors { left: hi.right; leftMargin: 14; right: ht.left; rightMargin: 14; verticalCenter: parent.verticalCenter } text: h.name || ""; textFormat: Text.PlainText; elide: Text.ElideMiddle; color: Theme.text; font.pixelSize: 14 }
        Text { id: ht; anchors { right: parent.right; rightMargin: 18; verticalCenter: parent.verticalCenter } color: h.state === "done" ? Theme.dim : Theme.bad; font.pixelSize: 13; text: (h.state === "done" ? Theme.size(h.total) : "tamamlanmadı") + "  ·  " + Theme.ago(h.finished) }
    }
}
