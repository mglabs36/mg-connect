import QtQuick
import QtQuick.Controls

// Metni solda, anahtarı sağda olan satır
AbstractButton {
    id: t
    property string note
    property bool value: false
    signal changed(bool v)
    width: parent ? parent.width : implicitWidth
    implicitHeight: Math.max(48, col.implicitHeight + 18)
    Accessible.role: Accessible.CheckBox
    Accessible.name: text
    Accessible.checked: value
    onClicked: changed(!value)
    background: Rectangle { radius: 10; color: "transparent"; border.width: t.visualFocus ? 2 : 0; border.color: Theme.blue }
    contentItem: Item {
        Column {
            id: col
            anchors { left: parent.left; right: sw.left; rightMargin: 16; verticalCenter: parent.verticalCenter }
            spacing: 2
            Text { text: t.text; color: Theme.text; font.pixelSize: 14; font.weight: Font.Medium; width: parent.width; wrapMode: Text.Wrap }
            Text { visible: t.note; text: t.note; color: Theme.dim; font.pixelSize: 12; width: parent.width; wrapMode: Text.Wrap }
        }
        Rectangle {
            id: sw
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            width: 44; height: 26; radius: 13
            color: t.value ? Theme.blue : Theme.raised
            border.width: t.value ? 0 : 1; border.color: Theme.dim
            Behavior on color { ColorAnimation { duration: 160 } }
            Rectangle {
                width: 20; height: 20; radius: 10; y: 3
                x: t.value ? 21 : 3
                color: t.value ? "#ffffff" : Theme.dim
                Behavior on x { NumberAnimation { duration: 160; easing.type: Easing.OutCubic } }
            }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
