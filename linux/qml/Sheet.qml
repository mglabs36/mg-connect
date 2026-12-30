import QtQuick
import QtQuick.Controls

Popup {
    id: s
    property string title
    property alias note: n.text
    default property alias body: col.data
    parent: Overlay.overlay
    anchors.centerIn: parent
    modal: true
    padding: 26
    width: Math.min(460, parent ? parent.width - 40 : 460)
    height: Math.min(implicitHeight, parent ? parent.height - 40 : implicitHeight)
    background: Rectangle { radius: 24; color: Theme.card; border.color: Theme.line }
    Overlay.modal: Rectangle { color: "#99000000" }
    enter: Transition { NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 160 } NumberAnimation { property: "scale"; from: .95; to: 1; duration: 200; easing.type: Easing.OutCubic } }
    exit: Transition { NumberAnimation { property: "opacity"; to: 0; duration: 120 } }
    contentItem: Flickable {
        implicitHeight: all.implicitHeight
        contentHeight: all.implicitHeight
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        Column {
            id: all
            width: parent.width
            spacing: 16
            Text { visible: s.title; text: s.title; color: Theme.text; font.pixelSize: 21; font.weight: Font.Bold; width: parent.width; wrapMode: Text.Wrap; textFormat: Text.PlainText }
            Text { id: n; visible: text; color: Theme.dim; font.pixelSize: 14; width: parent.width; wrapMode: Text.Wrap; textFormat: Text.PlainText; lineHeight: 1.25 }
            Column { id: col; width: parent.width; spacing: 12 }
        }
    }
}
