import QtQuick
import QtQuick.Controls
import QtQuick.Dialogs
import QtQuick.Layouts

Flickable {
    id: page
    property var st: ({})
    property var s: st.settings || ({})
    property string pick
    function set(o, cb) { backend.call({ m: "settings", set: o }, cb || ((ok, r, e) => { if (!ok) win.toast(e, true) })) }
    contentHeight: col.height + 72
    boundsBehavior: Flickable.StopAtBounds
    clip: true
    ScrollBar.vertical: ScrollBar {}
    FolderDialog { id: fd; title: "Klasör seç"; onAccepted: page.set({ [page.pick]: backend.localPath(selectedFolder) }) }

    component Section: Card {
        default property alias body: c.data
        property string title
        width: parent.width; height: c.height + 36
        Column { id: c; x: 20; y: 18; width: parent.width - 40; spacing: 10
            Text { text: title; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold } }
    }
    Column {
        id: col
        x: 36; y: 32
        width: Math.min(page.width - 72, 820)
        spacing: 16
        PageTitle { text: "Ayarlar" }
        Section {
            title: "Bu bilgisayar"
            Text { text: "Diğer cihazlarda görünen ad"; color: Theme.dim; font.pixelSize: 13 }
            Field { width: Math.min(parent.width, 360); text: page.s.name || ""; maximumLength: 40; onEditingFinished: if (text && text !== page.s.name) page.set({ name: text }) }
            Text { width: parent.width; wrapMode: Text.WrapAnywhere; color: Theme.dim; font.pixelSize: 13; text: page.st.self ? "Adres: " + ((page.st.self.addrs || []).join(", ") || "ağ yok") + "  ·  Kapı: " + page.st.self.port + "  ·  Sürüm " + page.st.self.version : "" }
        }
        Section {
            title: "Görünüm"
            Flow { width: parent.width; spacing: 8
                Repeater { model: [["system", "Sistemle aynı"], ["light", "Açık"], ["dark", "Koyu"], ["black", "Gerçek siyah (OLED)"]]
                    Btn { text: modelData[1]; primary: backend.theme === modelData[0]; onClicked: backend.theme = modelData[0] } } }
        }
        Section {
            title: "Çalışma"
            Toggle { text: "Oturum açılınca başlat"; note: "Sistem tepsisinde arka planda çalışır"; value: backend.autostart; onChanged: v => backend.autostart = v }
            Toggle { text: "Yeni sürüm çıkınca haber ver"; note: "Günde bir kez GitHub'daki sürüm numarasına bakar"; value: backend.updateCheck; onChanged: v => backend.updateCheck = v }
        }
        Section {
            title: "Klasörler"
            Repeater { model: [["downloadDir", "Gelen dosyalar"], ["syncDir", "Eşitleme klasörü"]]
                RowLayout { width: parent.width
                    Column { Layout.fillWidth: true; spacing: 2
                        Text { text: modelData[1]; color: Theme.text; font.pixelSize: 14 }
                        Text { width: parent.width; elide: Text.ElideMiddle; text: page.s[modelData[0]] || ""; color: Theme.dim; font.pixelSize: 13 } }
                    Btn { text: "Değiştir"; onClicked: { page.pick = modelData[0]; fd.open() } } } }
        }
        Section {
            title: "Telefondan çalıştırılabilen komutlar"
            Text { width: parent.width; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 13; text: "Telefon yalnızca buradaki komutları, adını görerek çalıştırabilir. Komutun kendisi telefona gönderilmez. İzin ayrıca cihaz sayfasından verilir." }
            Repeater {
                model: (page.s.commands || []).length
                RowLayout {
                    property var c: (page.s.commands || [])[index] || ({})
                    width: parent.width
                    Column { Layout.fillWidth: true; spacing: 2
                        Text { text: c.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 14 }
                        Text { width: parent.width; elide: Text.ElideRight; text: c.cmd || ""; textFormat: Text.PlainText; color: Theme.dim; font.family: "monospace"; font.pixelSize: 12 } }
                    Text { text: c.confirm ? "onay ister" : "onaysız"; color: c.confirm ? Theme.dim : Theme.warn; font.pixelSize: 12 }
                    Btn { ico: "edit-delete"; flat: true; Accessible.name: "Sil"; onClicked: page.set({ commands: page.s.commands.filter((x, i) => i !== index) }) }
                }
            }
            RowLayout { width: parent.width; spacing: 8
                Field { id: cn; Layout.preferredWidth: 170; placeholderText: "Ad" }
                Field { id: cc; Layout.fillWidth: true; placeholderText: "Komut"; font.family: "monospace" }
                Btn { text: "Ekle"; enabled: cn.text.trim() && cc.text.trim(); onClicked: { page.set({ commands: (page.s.commands || []).concat([{ name: cn.text, cmd: cc.text, confirm: cf.value }]) }); cn.clear(); cc.clear() } } }
            Toggle { id: cf; text: "Yeni komut çalışmadan önce bu bilgisayarda onay istesin"; value: true; onChanged: v => value = v }
        }
    }
}
