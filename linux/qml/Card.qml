import QtQuick

Rectangle {
    property bool hoverable: false
    property alias hovered: h.hovered
    signal clicked
    radius: Theme.radius
    color: hoverable && h.hovered ? Qt.tint(Theme.card, Theme.a(Theme.blue, .05)) : Theme.card
    border.color: activeFocus ? Theme.blue : Theme.line
    border.width: activeFocus ? 2 : 1
    Behavior on color { ColorAnimation { duration: 140 } }
    activeFocusOnTab: hoverable
    Keys.onReturnPressed: if (hoverable) clicked()
    Keys.onSpacePressed: if (hoverable) clicked()
    HoverHandler { id: h; enabled: parent.hoverable; cursorShape: Qt.PointingHandCursor }
    TapHandler { enabled: parent.hoverable; onTapped: parent.clicked() }
}
