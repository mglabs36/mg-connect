import QtQuick

// Bağlantı durumu: bağlıyken yavaşça yayılan halka
Item {
    id: p
    property bool on: false
    property color color: on ? Theme.ok : Theme.dim
    width: 10; height: 10
    Rectangle {
        anchors.centerIn: parent
        width: 10; height: 10; radius: width / 2
        color: "transparent"; border.color: p.color; border.width: 1.5
        visible: p.on
        SequentialAnimation on scale { running: p.on && p.visible && Qt.application.state === Qt.ApplicationActive; loops: Animation.Infinite; NumberAnimation { from: 1; to: 2.4; duration: 1600; easing.type: Easing.OutCubic } PauseAnimation { duration: 900 } }
        opacity: 1 - (scale - 1) / 1.4
    }
    Rectangle { anchors.centerIn: parent; width: 8; height: 8; radius: 4; color: p.color }
}
