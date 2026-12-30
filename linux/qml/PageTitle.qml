import QtQuick

Column {
    property alias text: t.text
    property alias note: n.text
    spacing: 4
    Text { id: t; color: Theme.text; font.pixelSize: 28; font.weight: Font.Bold; font.letterSpacing: -.4 }
    Text { id: n; visible: text; color: Theme.dim; font.pixelSize: 14 }
}
