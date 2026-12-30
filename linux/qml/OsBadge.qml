import QtQuick

Rectangle {
    property string os
    property bool on: true
    width: 48; height: 48; radius: 15
    color: on ? "transparent" : Theme.raised
    gradient: on ? g : null
    Gradient { id: g; GradientStop { position: 0; color: Theme.a(Theme.blue, .26) } GradientStop { position: 1; color: Theme.a(Theme.violet, .26) } }
    Ico { anchors.centerIn: parent; size: parent.width * .5; name: Theme.osIcon(parent.os); color: parent.on ? Theme.blue : Theme.dim }
}
