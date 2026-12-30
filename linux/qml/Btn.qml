import QtQuick
import QtQuick.Controls

AbstractButton {
    id: b
    property bool primary: false
    property bool danger: false
    property bool flat: false
    property string ico
    readonly property color fg: primary ? "#ffffff" : danger ? Theme.bad : Theme.text
    implicitHeight: 38
    implicitWidth: row.implicitWidth + (text ? 32 : 18)
    opacity: enabled ? 1 : .45
    hoverEnabled: true
    Accessible.name: text || ToolTip.text
    background: Rectangle {
        radius: 12
        color: b.primary ? "transparent" : b.flat ? (b.hovered ? Theme.raised : "transparent") : b.hovered ? Qt.tint(Theme.raised, Theme.a(Theme.blue, .1)) : Theme.raised
        border.width: b.visualFocus ? 2 : 0
        border.color: Theme.blue
        gradient: b.primary ? grad : null
        Gradient { id: grad; orientation: Gradient.Horizontal; GradientStop { position: 0; color: "#2f62f0" } GradientStop { position: 1; color: "#7a3ff0" } }
        Behavior on color { ColorAnimation { duration: 120 } }
    }
    scale: down ? .97 : 1
    Behavior on scale { NumberAnimation { duration: 90 } }
    contentItem: Item {
        Row {
            id: row
            anchors.centerIn: parent
            spacing: 8
            Ico { visible: b.ico; name: b.ico; color: b.fg; size: 18; anchors.verticalCenter: parent.verticalCenter }
            Text { visible: b.text; text: b.text; color: b.fg; font.pixelSize: 14; font.weight: Font.DemiBold; anchors.verticalCenter: parent.verticalCenter }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
