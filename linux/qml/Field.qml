import QtQuick
import QtQuick.Controls

TextField {
    implicitHeight: 40
    leftPadding: 14; rightPadding: 14
    color: Theme.text
    placeholderTextColor: Theme.dim
    selectionColor: Theme.blue
    selectedTextColor: "#ffffff"
    font.pixelSize: 14
    background: Rectangle { radius: 12; color: Theme.raised; border.width: parent.activeFocus ? 2 : 1; border.color: parent.activeFocus ? Theme.blue : Theme.line }
}
