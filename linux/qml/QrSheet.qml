import QtQuick

Sheet {
    id: s
    property var rows: []
    property string err
    title: "Telefonu eşleştir"
    note: "Telefonunda MG Connect'i aç, “QR ile eşleştir”e dokun ve bu kodu okut. Kod 3 dakika geçerli ve tek kullanımlık."
    onOpened: { err = ""; backend.call({ m: "pair.qr.show" }, (ok, r, e) => { if (ok) { rows = r.rows; c.requestPaint() } else err = e }) }
    onClosed: { rows = []; backend.call({ m: "pair.qr.hide" }) }
    Rectangle {
        visible: !s.err
        anchors.horizontalCenter: parent.horizontalCenter
        width: 268; height: 268; radius: 20; color: "#ffffff"
        Canvas {
            id: c
            anchors { fill: parent; margins: 18 }
            onPaint: {
                const g = getContext("2d"), n = s.rows.length
                g.clearRect(0, 0, width, height)
                if (!n) return
                g.fillStyle = "#0c1126"
                for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (s.rows[y][x] === "1") {
                    const a = Math.floor(x * width / n), b = Math.floor(y * height / n)
                    g.fillRect(a, b, Math.floor((x + 1) * width / n) - a, Math.floor((y + 1) * height / n) - b)
                }
            }
        }
    }
    Text { visible: s.err; width: parent.width; wrapMode: Text.Wrap; text: s.err; color: Theme.bad; font.pixelSize: 14 }
    Btn { text: "Kapat"; anchors.horizontalCenter: parent.horizontalCenter; onClicked: s.close() }
}
