import QtQuick

Rectangle {
    property real value: 0
    property bool active: true
    height: 8; radius: 4
    color: Theme.raised
    Rectangle {
        height: parent.height; radius: 4
        width: Math.max(parent.height, parent.width * Math.min(1, parent.value))
        visible: parent.value > 0
        opacity: parent.active ? 1 : .45
        gradient: Gradient { orientation: Gradient.Horizontal; GradientStop { position: 0; color: "#1fa5ff" } GradientStop { position: 1; color: "#8a4bff" } }
        Behavior on width { NumberAnimation { duration: 260 } }
    }
}
