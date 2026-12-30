import QtQuick

Sheet {
    id: s
    property var devices: []
    readonly property var files: backend.pendingFiles
    readonly property var ready: devices.filter(d => d.paired && d.connected)
    title: "Hangi cihaza gönderilsin?"
    note: files.length === 1 ? files[0].split("/").pop() : files.length + " öge"
    onFilesChanged: if (files.length) open(); else close()
    onClosed: if (files.length) backend.clearPending()
    Repeater {
        model: s.ready.length
        Card {
            property var d: s.ready[index] || ({})
            width: parent.width; height: 70; hoverable: true; color: Theme.raised
            onClicked: backend.sendPending(d.id)
            OsBadge { id: b; x: 12; anchors.verticalCenter: parent.verticalCenter; width: 44; height: 44; os: parent.d.os || "" }
            Text { anchors { left: b.right; leftMargin: 14; right: parent.right; rightMargin: 12; verticalCenter: parent.verticalCenter } elide: Text.ElideRight; text: parent.d.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 16; font.weight: Font.DemiBold }
        }
    }
    Text { visible: !s.ready.length; width: parent.width; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 14; text: "Bağlı cihaz yok. Telefonunda MG Connect'i aç; bağlanınca burada görünür." }
    Btn { text: "Vazgeç"; anchors.right: parent.right; onClicked: s.close() }
}
