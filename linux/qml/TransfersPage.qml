import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Item {
    id: page
    property var st: ({})
    readonly property var live: st.transfers || []
    readonly property var hist: st.history || []
    readonly property var log: (st.log || []).slice().reverse()
    property int tab: 0
    ColumnLayout {
        anchors { fill: parent; leftMargin: 36; rightMargin: 36; topMargin: 32 }
        spacing: 18
        RowLayout {
            PageTitle { text: "Aktarımlar"; Layout.fillWidth: true }
            Btn { text: "Geçmişi temizle"; visible: page.tab === 0 ? page.hist.length : page.log.length; onClicked: backend.call({ m: page.tab === 0 ? "history.clear" : "log.clear" }) }
        }
        Row {
            spacing: 8
            Repeater { model: ["Dosyalar", "Bağlantı geçmişi"]
                Btn { text: modelData; flat: page.tab !== index; onClicked: page.tab = index } }
        }
        ListView {
            visible: page.tab === 0
            Layout.fillWidth: true; Layout.fillHeight: true
            clip: true; spacing: 8; bottomMargin: 30
            boundsBehavior: Flickable.StopAtBounds
            ScrollBar.vertical: ScrollBar {}
            header: Column { width: ListView.view.width; spacing: 10; bottomPadding: page.live.length ? 18 : 0; Repeater { model: page.live.length; TransferRow { t: page.live[index] || ({}) } } }
            model: page.hist.length
            delegate: Card {
                id: hr
                property var h: page.hist[index] || ({})
                readonly property bool openable: h.dir === "in" && h.state === "done" && !!h.path
                width: ListView.view.width; height: 66
                hoverable: openable
                onClicked: backend.openPath(h.path, true)
                Ico { id: i; x: 20; anchors.verticalCenter: parent.verticalCenter; name: hr.h.dir === "out" ? "go-up-symbolic" : "go-down-symbolic"; color: hr.h.state !== "done" ? Theme.bad : hr.h.dir === "out" ? Theme.violet : Theme.blue }
                Column {
                    anchors { left: i.right; leftMargin: 16; right: parent.right; rightMargin: 20; verticalCenter: parent.verticalCenter }
                    spacing: 2
                    Text { width: parent.width; elide: Text.ElideMiddle; text: hr.h.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 14.5; font.weight: Font.Medium }
                    Text { width: parent.width; elide: Text.ElideRight; textFormat: Text.PlainText; color: Theme.dim; font.pixelSize: 12.5
                        text: hr.h.peer + "  ·  " + Theme.size(hr.h.total) + "  ·  " + Theme.ago(hr.h.finished) + (hr.h.state === "done" ? "" : "  ·  " + (hr.h.err || ({ cancelled: "İptal edildi", rejected: "Kabul edilmedi" })[hr.h.state] || "Tamamlanmadı")) }
                }
            }
            Text { anchors.centerIn: parent; visible: !page.hist.length && !page.live.length; text: "Henüz aktarım yok. Dosyaları cihaz kartının üstüne sürükleyebilirsin."; color: Theme.dim; font.pixelSize: 14 }
        }
        ListView {
            visible: page.tab === 1
            Layout.fillWidth: true; Layout.fillHeight: true
            clip: true; boundsBehavior: Flickable.StopAtBounds
            ScrollBar.vertical: ScrollBar {}
            model: page.log.length
            delegate: Item {
                property var l: page.log[index] || ({})
                width: ListView.view.width; height: 42
                Text { anchors { left: parent.left; right: tm.left; rightMargin: 12; verticalCenter: parent.verticalCenter } elide: Text.ElideRight; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 14
                    text: l.name + ": " + (({ connected: "bağlandı", disconnected: "bağlantı kesildi", paired: "eşleşti", unpaired: "eşleştirme kaldırıldı", command: "komut istedi, " + l.text, power: "güç işlemi istedi", text: "metin gönderdi" })[l.kind] || l.kind) }
                Text { id: tm; anchors { right: parent.right; verticalCenter: parent.verticalCenter } text: new Date(l.time * 1000).toLocaleString(Qt.locale(), Locale.ShortFormat); color: Theme.dim; font.pixelSize: 12.5 }
            }
        }
    }
}
