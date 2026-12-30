import QtQuick

Image {
    property string name
    property color color: Theme.text
    property int size: 20
    width: size; height: size
    sourceSize: Qt.size(size * Screen.devicePixelRatio, size * Screen.devicePixelRatio)
    source: name ? "image://ico/" + name + "/" + String(color).slice(-6) : ""
    fillMode: Image.PreserveAspectFit
    onStatusChanged: console.warn("DURUM", name, status, source, sourceSize, width, height, visible, implicitWidth)
}
