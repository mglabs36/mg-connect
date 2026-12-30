import QtQuick

Card {
    id: r
    property var t: ({})
    readonly property bool out: t.dir === "out"
    readonly property bool live: t.state === "active"
    width: parent ? parent.width : 400
    height: 104
    Item {
        anchors { fill: parent; margins: 18 }
        Rectangle {
            id: ic
            width: 38; height: 38; radius: 12; color: Theme.raised
            Ico { anchors.centerIn: parent; name: r.t.kind === "sync" ? "folder-sync-symbolic" : r.out ? "go-up-symbolic" : "go-down-symbolic"; color: r.out ? Theme.violet : Theme.blue }
        }
        Column {
            anchors { left: ic.right; leftMargin: 14; right: btns.left; rightMargin: 12; top: parent.top }
            spacing: 3
            Text { width: parent.width; text: r.t.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold; elide: Text.ElideMiddle }
            Text {
                width: parent.width; color: r.t.state === "failed" ? Theme.bad : Theme.dim; font.pixelSize: 12.5; elide: Text.ElideRight; textFormat: Text.PlainText
                text: {
                    const t = r.t, w = (r.out ? t.peer + " cihazına" : t.peer + " cihazından")
                    switch (t.state) {
                    case "offered": return r.out ? t.peer + " onaylasın diye bekleniyor" : "Onayını bekliyor"
                    case "queued": return "Sırada"
                    case "paused": return "Duraklatıldı, " + Theme.size(t.done) + " / " + Theme.size(t.total)
                    case "waiting": return "Bağlantı bekleniyor, kaldığı yerden sürecek"
                    case "done": return "Tamamlandı"
                    case "failed": return t.err
                    case "cancelled": return "İptal edildi"
                    case "rejected": return "Kabul edilmedi"
                    }
                    return w + (t.count > 1 ? ", " + t.doneCount + "/" + t.count + " dosya" : "")
                }
            }
        }
        Row {
            id: btns
            anchors { right: parent.right; top: parent.top }
            spacing: 6
            Btn { flat: true; visible: ["active", "queued", "waiting"].includes(r.t.state); ico: "media-playback-pause-symbolic"; Accessible.name: "Duraklat"; onClicked: backend.call({ m: "transfer.pause", id: r.t.id }) }
            Btn { flat: true; visible: r.t.state === "paused"; ico: "media-playback-start-symbolic"; Accessible.name: "Sürdür"; onClicked: backend.call({ m: "transfer.resume", id: r.t.id }) }
            Btn { flat: true; visible: ["active", "queued", "waiting", "paused", "offered"].includes(r.t.state); ico: "window-close-symbolic"; Accessible.name: "İptal et"; onClicked: backend.call({ m: "transfer.cancel", id: r.t.id }) }
        }
        Bar {
            anchors { left: parent.left; right: stat.left; rightMargin: 16; bottom: parent.bottom; bottomMargin: 4 }
            value: r.t.total > 0 ? r.t.done / r.t.total : r.t.state === "done" ? 1 : 0
            active: r.live
        }
        Text {
            id: stat
            anchors { right: parent.right; bottom: parent.bottom }
            color: Theme.text; font.pixelSize: 12.5; font.weight: Font.Medium; font.features: { "tnum": 1 }
            text: "%" + Math.floor(r.t.total > 0 ? r.t.done * 100 / r.t.total : 0) + (r.live ? "  ·  " + Theme.size(r.t.speed) + "/sn  ·  " + Theme.eta(r.t.eta) : "")
        }
    }
}
