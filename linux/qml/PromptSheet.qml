import QtQuick
import QtQuick.Controls
import QtQuick.Dialogs
import QtQuick.Layouts

Sheet {
    id: s
    property var p: null
    property string dir
    readonly property bool pair: !!p && p.kind === "pair"
    readonly property bool files: !!p && p.kind === "files"
    closePolicy: Popup.NoAutoClose
    onPChanged: { if (p) { dir = p.dir || ""; open() } else close() }
    function answer(ok, policy) { backend.call({ m: "prompt.answer", answer: { id: p.id, ok: ok, policy: policy || "", dir: files && dir !== p.dir ? dir : "" } }) }
    title: !p ? "" : pair ? p.name + " eşleşmek istiyor" : files ? p.name + " dosya gönderiyor" : p.name + " komut çalıştırmak istiyor"
    note: !p ? "" : pair ? (p.waiting ? "Karşı cihazda da onaylanması bekleniyor." : p.code ? "Aşağıdaki kod diğer cihazda da aynıysa onayla. Farklıysa reddet." : "Bu bilgisayardaki QR kodunu okuttu. Cihaz seninse onayla.")
        : files ? (p.count > 1 ? p.count + " dosya, " : "") + "toplam " + Theme.size(p.total || 0) : "“" + p.text + "” çalıştırılsın mı?"
    FolderDialog { id: fd; onAccepted: s.dir = backend.localPath(selectedFolder) }
    Row {
        visible: s.pair && !!s.p.code
        spacing: 8
        anchors.horizontalCenter: parent.horizontalCenter
        Repeater { model: s.p && s.p.code ? s.p.code.split("") : []
            Rectangle { width: 48; height: 62; radius: 14; color: Theme.raised; Text { anchors.centerIn: parent; text: modelData; color: Theme.text; font.pixelSize: 32; font.weight: Font.Bold } } }
    }
    Column {
        visible: s.files; width: parent.width; spacing: 5
        Repeater { model: s.files ? s.p.files || [] : []; Text { width: parent.width; elide: Text.ElideMiddle; text: modelData; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 14 } }
        Text { visible: s.files && s.p.count > (s.p.files || []).length; text: s.files ? "ve " + (s.p.count - (s.p.files || []).length) + " dosya daha" : ""; color: Theme.dim; font.pixelSize: 13 }
    }
    RowLayout {
        visible: s.files; width: parent.width
        Text { Layout.fillWidth: true; elide: Text.ElideMiddle; text: "Klasör: " + s.dir; color: Theme.dim; font.pixelSize: 13 }
        Btn { text: "Değiştir"; flat: true; onClicked: fd.open() }
    }
    Rectangle {
        readonly property int n: s.files ? (s.p.conflicts || []).length : 0
        visible: n > 0
        width: parent.width; height: ct.height + 24; radius: 12; color: Theme.a(Theme.warn, .13)
        Text { id: ct; x: 14; y: 12; width: parent.width - 28; wrapMode: Text.Wrap; color: Theme.warn; font.pixelSize: 13; textFormat: Text.PlainText
            text: parent.n === 1 ? "“" + s.p.conflicts[0] + "” klasörde zaten var." : parent.n + " dosya klasörde zaten var." }
    }
    Flow {
        width: parent.width; spacing: 10; layoutDirection: Qt.RightToLeft
        readonly property bool clash: s.files && (s.p.conflicts || []).length > 0
        Btn { visible: !(s.p && s.p.waiting); primary: true; text: s.pair ? (s.p.code ? "Kod aynı, eşleştir" : "Eşleştir") : s.files ? (parent.clash ? "İkisini de tut" : "Kabul et") : "Çalıştır"; onClicked: s.answer(true, "rename") }
        Btn { visible: parent.clash; text: "Üzerine yaz"; danger: true; onClicked: s.answer(true, "overwrite") }
        Btn { visible: parent.clash && s.p.count > 1; text: "Var olanları atla"; onClicked: s.answer(true, "skip") }
        Btn { text: s.p && s.p.waiting ? "Vazgeç" : "Reddet"; onClicked: s.answer(false) }
    }
}
