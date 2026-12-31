import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Flickable {
    id: page
    property var d: ({})
    property var info: d.info || ({})
    property var speed: null
    property bool testing: false
    signal back
    contentHeight: col.height + 72
    boundsBehavior: Flickable.StopAtBounds
    clip: true
    ScrollBar.vertical: ScrollBar {}
    readonly property var perms: [
        ["files", "Dosya", "Gelen her dosya yine sana sorulur"],
        ["text", "Metin ve bağlantı", "Gönderilenler bildirim olarak gelir"],
        ["info", "Pil ve depolama bilgisi", "Bu bilgisayarın durumunu görebilir"],
        ["clipboard", "Pano paylaşımı", "Kopyalanan metin iki yönde de paylaşılır. Parola yöneticisinden kopyalananlar gönderilmez"],
        ["notifications", "Telefon bildirimleri", "Bildirimler bu masaüstünde görünür"],
        ["media", "Müzik ve video kumandası", "Oynatma, duraklatma ve şarkı değiştirme"],
        ["volume", "Ses düzeyi", ""],
        ["presenter", "Sunum kumandası", "Plasma ilk kullanımda ayrıca izin ister"],
        ["screen", "Ekran görüntüsü", "Telefon bu ekranın görüntüsünü isteyebilir"],
        ["camera", "Telefon kamerasını gösterme", "Görüntü ayrı pencerede açılır"],
        ["commands", "Tanımlı komutlar", "Yalnızca Ayarlar'da eklediğin komutlar"],
        ["power", "Kilitleme, ekran ve uyku", ""],
        ["sync", "Klasör eşitleme", "Eşitleme klasörü iki cihazda aynı tutulur, silme aktarılmaz"]
    ]
    DropArea { width: page.width; height: page.height; y: page.contentY; enabled: !!page.d.connected; onDropped: e => { if (e.hasUrls) backend.sendUrls(page.d.id, e.urls) } }

    Column {
        id: col
        x: 36; y: 28
        width: page.width - 72
        spacing: 20
        Btn { text: "Cihazlarım"; ico: "go-previous"; flat: true; x: -10; onClicked: page.back() }
        RowLayout {
            width: parent.width; spacing: 18
            OsBadge { os: page.d.os || ""; on: !!page.d.connected; Layout.preferredWidth: 68; Layout.preferredHeight: 68; radius: 21 }
            Column {
                Layout.fillWidth: true; spacing: 5
                Text { width: parent.width; elide: Text.ElideRight; text: page.d.name || ""; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 26; font.weight: Font.Bold }
                Row {
                    spacing: 8
                    Pulse { on: !!page.d.connected; anchors.verticalCenter: parent.verticalCenter }
                    Text { color: Theme.dim; font.pixelSize: 14; text: (page.d.connected ? "Bağlı" + (page.d.rtt ? ", gecikme " + page.d.rtt.toFixed(1) + " ms" : "") : "Çevrimdışı, son görülme " + Theme.ago(page.d.lastSeen)) }
                }
            }
        }
        Flow {
            width: parent.width; spacing: 10
            Btn { text: "Dosya gönder"; primary: true; ico: "document-send"; enabled: !!page.d.connected; onClicked: win.pickFor(page.d.id) }
            Btn { text: "Klasör gönder"; ico: "folder"; enabled: !!page.d.connected; onClicked: win.pickFolderFor(page.d.id) }
            Btn { text: "Panoyu gönder"; ico: "edit-paste"; enabled: !!page.d.connected; onClicked: backend.sendClipboard(page.d.id) }
            Btn { text: "Şimdi eşitle"; ico: "folder-sync"; visible: !!(page.d.perms || {}).sync; enabled: !!page.d.connected; onClicked: backend.call({ m: "sync.now", device: page.d.id }) }
        }
        Text {
            width: parent.width; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 13; visible: !!(page.d.perms || {}).sync
            text: page.d.connected && !(page.d.granted || {}).sync ? page.d.name + " cihazında da bu bilgisayar için “Klasör eşitleme” iznini aç."
                : "Eşitleme klasörü: " + ((win.st.settings || {}).syncDir || "") + (page.d.sync && page.d.sync.last ? ". Son eşitleme " + Theme.ago(page.d.sync.last) : "")
        }
        RowLayout {
            width: parent.width; spacing: 10
            Field { id: tx; Layout.fillWidth: true; placeholderText: "Metin ya da bağlantı gönder"; enabled: !!page.d.connected; onAccepted: snd.clicked() }
            Btn { id: snd; text: "Gönder"; enabled: tx.text.length > 0 && !!page.d.connected; onClicked: backend.call({ m: "text", device: page.d.id, text: tx.text }, (ok, r, e) => { if (ok) { tx.clear(); win.toast("Gönderildi", false) } else win.toast(e, true) }) }
        }
        GridLayout {
            width: parent.width
            columns: width > 700 ? 2 : 1
            columnSpacing: 16; rowSpacing: 16
            Card {
                Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 190
                Column {
                    x: 20; y: 18; width: parent.width - 40; spacing: 9
                    Text { text: "Cihaz bilgisi"; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                    Repeater {
                        model: [["Sistem", page.info.system || Theme.osName(page.d.os)], ["Pil", page.info.battery !== undefined ? "%" + page.info.battery + (page.info.charging ? ", şarj oluyor" : "") : "bilinmiyor"],
                                ["Depolama", page.info.total ? Theme.size(page.info.free) + " boş, toplam " + Theme.size(page.info.total) : "bilinmiyor"], ["Adres", page.d.addr || "yok"], ["Eşleşme", new Date((page.d.pairedAt || 0) * 1000).toLocaleDateString(Qt.locale(), Locale.ShortFormat)]]
                        Row { width: parent.width; spacing: 10
                            Text { width: 84; text: modelData[0]; color: Theme.dim; font.pixelSize: 13 }
                            Text { width: parent.width - 94; elide: Text.ElideRight; text: modelData[1]; textFormat: Text.PlainText; color: Theme.text; font.pixelSize: 13 } }
                    }
                }
            }
            Card {
                Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 190
                Column {
                    x: 20; y: 18; width: parent.width - 40; spacing: 12
                    Text { text: "Bağlantı ve hız testi"; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                    Text { width: parent.width; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 13; visible: !page.speed; text: page.testing ? "Ölçülüyor, yaklaşık 6 saniye sürer…" : "İki cihaz arasındaki gerçek ağ hızını şifreli bağlantı üzerinden ölçer." }
                    Row {
                        visible: !!page.speed; spacing: 26
                        Repeater { model: page.speed ? [["Gönderme", Theme.size(page.speed.up) + "/sn"], ["Alma", Theme.size(page.speed.down) + "/sn"], ["Gecikme", page.speed.rtt.toFixed(1) + " ms"]] : []
                            Column { Text { text: modelData[1]; color: Theme.text; font.pixelSize: 19; font.weight: Font.Bold } Text { text: modelData[0]; color: Theme.dim; font.pixelSize: 12 } } }
                    }
                    Btn { text: page.speed ? "Yeniden ölç" : "Testi başlat"; ico: "speedometer"; enabled: !!page.d.connected && !page.testing
                        onClicked: { page.testing = true; page.speed = null; backend.call({ m: "speed", device: page.d.id }, (ok, r, e) => { page.testing = false; if (ok) page.speed = r; else win.toast(e, true) }) } }
                }
            }
        }
        Card {
            width: parent.width; height: pc.height + 32
            Column {
                id: pc
                x: 20; y: 16; width: parent.width - 40
                Text { text: "Bu cihazın izinleri"; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                Text { width: parent.width; bottomPadding: 6; topPadding: 3; wrapMode: Text.Wrap; color: Theme.dim; font.pixelSize: 13; text: "“" + (page.d.name || "") + "” bu bilgisayarda yalnızca açık olanları yapabilir."; textFormat: Text.PlainText }
                Repeater { model: page.perms; Toggle { text: modelData[1]; note: modelData[2]; value: !!(page.d.perms || {})[modelData[0]]; onChanged: v => backend.call({ m: "device.perms", device: page.d.id, perms: { [modelData[0]]: v } }) } }
            }
        }
        Card {
            id: rules
            property var r: page.d.rules || ({})
            function set(o) { backend.call({ m: "device.rules", device: page.d.id, rules: Object.assign({}, r, o) }) }
            width: parent.width; height: rc.height + 32
            Column {
                id: rc
                x: 20; y: 16; width: parent.width - 40; spacing: 6
                Text { text: "Otomatik dosya alma"; color: Theme.text; font.pixelSize: 15; font.weight: Font.DemiBold }
                Toggle { text: "Sormadan kabul et"; note: "Aynı adda dosya varsa yenisi ayrı adla kaydedilir"; value: !!rules.r.auto; onChanged: v => rules.set({ auto: v }) }
                GridLayout {
                    visible: !!rules.r.auto; width: parent.width; columns: 2; columnSpacing: 12
                    Text { text: "En büyük boyut (MB, 0 sınırsız)"; color: Theme.dim; font.pixelSize: 13 }
                    Field { Layout.preferredWidth: 130; text: String(rules.r.maxMB || 0); validator: IntValidator { bottom: 0; top: 10000000 } onEditingFinished: rules.set({ maxMB: Number(text) }) }
                    Text { text: "Yalnızca bu türler (boş: hepsi)"; color: Theme.dim; font.pixelSize: 13 }
                    Field { Layout.fillWidth: true; placeholderText: "jpg, heic, mp4, pdf"; text: (rules.r.exts || []).join(", "); onEditingFinished: rules.set({ exts: text.split(",") }) }
                }
            }
        }
        Btn { text: "Eşleştirmeyi kaldır"; danger: true; ico: "edit-delete-remove"; onClicked: unp.open() }
    }
    Sheet {
        id: unp
        title: "Eşleştirme kaldırılsın mı?"
        note: "“" + (page.d.name || "") + "” artık bu bilgisayara bağlanamaz. Alınan dosyalar silinmez."
        Row { spacing: 10; anchors.right: parent.right
            Btn { text: "Vazgeç"; onClicked: unp.close() }
            Btn { text: "Kaldır"; danger: true; onClicked: { unp.close(); backend.call({ m: "device.unpair", device: page.d.id }); page.back() } } }
    }
}
