import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

struct CihazEkrani: View {
    private static func sekmeler(_ d: Cihaz) -> [(String, String)] {
        var l: [(String, String)] = [("paylas", "Paylaş")]
        if d.yapar("media") { l.append(("kumanda", "Kumanda")) }
        if d.yapar("screen") { l.append(("ekran", "Ekran")) }
        l.append(("bilgi", "Bilgi")); l.append(("izin", "İzinler"))
        return l
    }
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var geri
    let id: String
    @State private var sekme = "paylas"
    @State private var kamera = false
    var body: some View {
        let d = c.durum.eslesen.first { $0.id == id } ?? Cihaz()
        let sekmeler = Self.sekmeler(d)
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack(spacing: 14) {
                    Rozet(os: d.os, acik: d.connected, boy: 58)
                    VStack(alignment: .leading, spacing: 1) { Text(d.name).font(.title2.bold()).lineLimit(2); HStack(spacing: 3) { Nabiz(acik: d.connected).padding(.leading, -5); Not(d.connected ? "Bağlı" : "Çevrimdışı, " + once(d.lastSeen)) } }
                }
                ScrollView(.horizontal) {
                    HStack(spacing: 8) { ForEach(sekmeler, id: \.0) { k, t in
                        Button(t) { withAnimation(.snappy) { sekme = k } }.font(.subheadline.weight(.semibold)).padding(.horizontal, 16).frame(minHeight: 40).foregroundStyle(sekme == k ? .white : .primary)
                            .background(sekme == k ? AnyShapeStyle(LinearGradient.marka) : AnyShapeStyle(Color.kabarik), in: .capsule).buttonStyle(.plain).accessibilityAddTraits(sekme == k ? .isSelected : []) } }
                }.scrollIndicators(.hidden).scrollClipDisabled()
                switch sekme {
                case "kumanda": Kumanda(d: d)
                case "ekran": EkranGoruntusu(d: d)
                case "bilgi": BilgiSayfasi(d: d)
                case "izin": Izinler(d: d) { geri() }
                default: PaylasSayfasi(d: d, kamera: $kamera)
                }
            }.padding(18).padding(.bottom, 30)
        }
        .background(Zemin()).navigationBarTitleDisplayMode(.inline).scrollDismissesKeyboard(.interactively)
        .fullScreenCover(isPresented: $kamera) { KameraEkrani(d: d) }
        .onChange(of: c.durum.eslesen.contains { $0.id == id }) { _, v in if !v { geri() } }
    }
}

struct IzinYok: View { let m: String; init(_ m: String) { self.m = m }; var body: some View { Not("\(m) için bilgisayardaki MG Connect'te bu telefonun izinlerini aç.") } }

struct PaylasSayfasi: View {
    @Environment(Cekirdek.self) private var c
    let d: Cihaz
    @Binding var kamera: Bool
    @State private var sec = false
    @State private var foto: [PhotosPickerItem] = []
    @State private var metin = ""
    @State private var hazirlanan = 0
    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Button {
                #if DEBUG
                // Simülatör sınaması dosya seçiciyi atlar, gönderme yolu aynıdır
                if let y = try? String(contentsOfFile: "/tmp/mgc-goruntu/gonderilecek", encoding: .utf8) { c.gonder(d.id, [URL(fileURLWithPath: y)]); return }
                #endif
                sec = true
            } label: { Label("Dosya ya da klasör gönder", systemImage: "paperplane.fill") }.buttonStyle(AnaDugme()).disabled(!d.connected)
                .fileImporter(isPresented: $sec, allowedContentTypes: [.item, .folder], allowsMultipleSelection: true) { r in if case .success(let l) = r { c.gonder(d.id, l) } }
            HStack(spacing: 10) {
                PhotosPicker(selection: $foto, matching: .any(of: [.images, .videos]), preferredItemEncoding: .current) { Label(hazirlanan > 0 ? "Hazırlanıyor…" : "Fotoğraf", systemImage: "photo.on.rectangle") }.buttonStyle(YanDugme()).disabled(!d.connected || hazirlanan > 0)
                // Sistem düğmesi olduğu için iOS her seferinde pano izni sormaz
                PasteButton(payloadType: String.self) { l in if let t = l.first { Task { @MainActor in c.yolla("clip.send", ["device": d.id, "text": t]) } } }.buttonBorderShape(.roundedRectangle(radius: 16)).controlSize(.large).disabled(!d.connected || !d.izinli("clipboard")).accessibilityLabel("Panoyu gönder")
            }
            Not(d.izinli("clipboard") ? "Yapıştır düğmesi, iPhone'da kopyaladığın metni diğer cihazın panosuna koyar." : "Panoyu göndermek için \(d.name) cihazında bu telefonun pano iznini aç.")
            if d.yapar("camera.view") { Button { kamera = true } label: { Label("Kamerayı bilgisayarda göster", systemImage: "video.fill") }.buttonStyle(YanDugme()).disabled(!d.connected || !d.izinli("camera")) }
            if d.perms["sync"] == true { Button { c.yolla("sync.now", ["device": d.id]) } label: { Label(d.sync?.busy == true ? "Eşitleniyor…" : "Klasörü şimdi eşitle", systemImage: "arrow.triangle.2.circlepath") }.buttonStyle(YanDugme()).disabled(!d.connected || d.sync?.busy == true) }
            if d.perms["sync"] == true {
                Not(d.connected && !d.izinli("sync") ? "\(d.name) cihazında da bu telefon için “Klasör eşitleme” iznini aç."
                    : "Klasör: Dosyalar / MG Connect / Eşitleme" + ((d.sync?.last ?? 0) > 0 ? ". Son eşitleme \(once(d.sync!.last))" : "") + ". Dosya koyduktan sonra MG Connect'i açınca gider.")
            }
            if let e = d.sync?.err { Text(e).font(.subheadline).foregroundStyle(Color.kotu) }
            HStack(alignment: .bottom, spacing: 10) {
                TextField("Metin ya da bağlantı", text: $metin, axis: .vertical).lineLimit(1...5).padding(14).background(Color.kabarik, in: .rect(cornerRadius: 16, style: .continuous))
                Button { let t = metin; Task { do { try await c.yap("text", ["device": d.id, "text": t]); metin = ""; c.haber = "Gönderildi" } catch { c.haber = error.localizedDescription } } } label: { Image(systemName: "arrow.up").font(.headline).foregroundStyle(.white).frame(width: 48, height: 48).background(LinearGradient.marka, in: .circle) }
                    .disabled(metin.isEmpty || !d.connected).opacity(metin.isEmpty || !d.connected ? 0.4 : 1).accessibilityLabel("Metni gönder")
            }
            ForEach(c.durum.transfers.filter { $0.device == d.id }) { AktarimKarti(t: $0) }
        }
        .onChange(of: foto) { _, l in guard !l.isEmpty else { return }; foto = []; hazirla(l) }
    }
    /// Fotoğraflar uygulaması dosyayı ancak kopyalayarak verir; kopya aktarım bitince silinir
    private func hazirla(_ l: [PhotosPickerItem]) {
        hazirlanan = l.count
        Task {
            let k = Cekirdek.geciciKlasor(); var hazir: [URL] = []
            for i in l { if let m = try? await i.loadTransferable(type: Medya.self) { let h = Medya.bosAd(k, m.url.lastPathComponent); if (try? FileManager.default.moveItem(at: m.url, to: h)) != nil { hazir.append(h) } } }
            if hazir.count < l.count { c.haber = "\(l.count - hazir.count) öge açılamadı" }
            c.gonder(d.id, hazir, sil: k); hazirlanan = 0
        }
    }
}
struct Medya: Transferable {
    let url: URL
    static func bosAd(_ k: URL, _ ad: String) -> URL { var u = k.appendingPathComponent(ad), n = 1; let p = ad as NSString; while FileManager.default.fileExists(atPath: u.path) { u = k.appendingPathComponent("\(p.deletingPathExtension) (\(n)).\(p.pathExtension)"); n += 1 }; return u }
    private static func al(_ r: ReceivedTransferredFile) throws -> Medya { let h = Cekirdek.geciciKlasor().appendingPathComponent(r.file.lastPathComponent); try FileManager.default.copyItem(at: r.file, to: h); return Medya(url: h) }
    static var transferRepresentation: some TransferRepresentation {
        FileRepresentation(importedContentType: .movie) { try al($0) }
        FileRepresentation(importedContentType: .image) { try al($0) }
    }
}

struct Kumanda: View {
    @Environment(Cekirdek.self) private var c
    let d: Cihaz
    @State private var l: [Oynatici] = []
    @State private var ses: Ses?
    @State private var suruklenen: Double?
    @State private var komutlar: [Komut] = []
    @State private var soru: (baslik: String, not: String, is: () -> Void)?
    private func yap(_ m: String, _ p: [String: Any] = [:]) { Task { do { try await c.uzakYap(d.id, m, p) } catch { c.haber = error.localizedDescription } } }
    private func oku() async {
        if d.izinli("media"), let o: Oynaticilar = try? await c.uzak(d.id, "media.get") { l = o.players }
        if d.izinli("volume"), suruklenen == nil, let s: Ses = try? await c.uzak(d.id, "volume.get") { ses = s }
    }
    var body: some View {
        let o = l.first(where: \.playing) ?? l.first
        VStack(spacing: 12) {
            Kart {
                Bolum("Oynatma")
                if !d.izinli("media") { IzinYok("Kumanda") } else {
                    Text(o.map { $0.title.isEmpty ? $0.name : $0.title } ?? "Açık oynatıcı yok").font(.title3.bold()).lineLimit(2)
                    if let o { Not([o.artist, o.name].filter { !$0.isEmpty }.joined(separator: ", ")) }
                    HStack(spacing: 20) { oynat("backward.fill", "Önceki", "prev", 58, o); oynat(o?.playing == true ? "pause.fill" : "play.fill", o?.playing == true ? "Duraklat" : "Oynat", "toggle", 78, o); oynat("forward.fill", "Sonraki", "next", 58, o) }.frame(maxWidth: .infinity).padding(.top, 10)
                }
            }
            Kart {
                Bolum("Ses")
                if !d.izinli("volume") { IzinYok("Ses") } else {
                    HStack(spacing: 12) {
                        Button { if var s = ses { s.muted.toggle(); ses = s; yap("volume.set", ["muted": s.muted]) } } label: { Image(systemName: ses?.muted == true ? "speaker.slash.fill" : "speaker.wave.2.fill").frame(width: 40, height: 40) }.accessibilityLabel(ses?.muted == true ? "Sesi aç" : "Sessize al")
                        Slider(value: Binding(get: { suruklenen ?? ses?.level ?? 0 }, set: { suruklenen = $0 })) { b in if !b, let v = suruklenen { Task { ses = (try? await c.uzak(d.id, "volume.set", ["level": v])) ?? ses; suruklenen = nil } } }.accessibilityLabel("Ses düzeyi")
                        Text("%\(Int((suruklenen ?? ses?.level ?? 0) * 100))").font(.subheadline.monospacedDigit()).frame(width: 48, alignment: .trailing)
                    }.disabled(ses == nil || !d.connected)
                }
            }
            if d.yapar("presenter") {
                Kart {
                    Bolum("Sunum")
                    if !d.izinli("presenter") { IzinYok("Sunum kumandası") } else {
                        HStack(spacing: 10) {
                            Button { yap("presenter.key", ["key": "prev"]) } label: { Image(systemName: "chevron.left").font(.largeTitle).frame(height: 96) }.buttonStyle(YanDugme()).frame(maxWidth: 120).accessibilityLabel("Önceki slayt")
                            Button { yap("presenter.key", ["key": "next"]) } label: { Image(systemName: "chevron.right").font(.largeTitle).frame(height: 96) }.buttonStyle(YanDugme()).accessibilityLabel("Sonraki slayt")
                        }
                        HStack { ForEach([("Başlat", "start"), ("Karart", "black"), ("Bitir", "end")], id: \.1) { a, k in Button(a) { yap("presenter.key", ["key": k]) }.buttonStyle(YanDugme()) } }
                    }
                }.disabled(!d.connected).sensoryFeedback(.impact, trigger: 0)
            }
            if d.yapar("power") {
                Kart {
                    Bolum("Bilgisayar")
                    if !d.izinli("power") { IzinYok("Kilit ve uyku") } else {
                        Button { yap("power.lock") } label: { Label("Kilitle", systemImage: "lock.fill") }.buttonStyle(YanDugme())
                        HStack(spacing: 10) {
                            Button { yap("power.screenOff") } label: { Label("Ekranı kapat", systemImage: "display") }.buttonStyle(YanDugme())
                            Button { soru = ("Bilgisayar uyutulsun mu?", "Uyanana kadar bağlantı kesilir ve süren aktarımlar bekler.", { yap("power.suspend") }) } label: { Label("Uyut", systemImage: "moon.fill") }.buttonStyle(YanDugme())
                        }
                    }
                }.disabled(!d.connected)
            }
            if d.yapar("commands") {
                Kart {
                    Bolum("Komutlar")
                    if !d.izinli("commands") { IzinYok("Komutlar") } else if komutlar.isEmpty { Not("Bilgisayardaki MG Connect ayarlarından komut ekleyebilirsin.") }
                    ForEach(komutlar) { k in Button(k.name) { soru = ("“\(k.name)” çalıştırılsın mı?", k.confirm ? "Bilgisayarda da onay istenecek." : "", { yap("commands.run", ["id": k.id]) }) }.buttonStyle(YanDugme()) }
                }.disabled(!d.connected)
            }
        }
        .confirmationDialog(soru?.baslik ?? "", isPresented: Binding(get: { soru != nil }, set: { if !$0 { soru = nil } }), titleVisibility: .visible) { Button("Evet") { soru?.is() } } message: { Text(soru?.not ?? "") }
        .task(id: "\(d.connected)\(d.granted)") {
            guard d.connected else { return }
            if d.izinli("commands") { komutlar = (try? await c.uzak(d.id, "commands.list")) ?? [] }
            while !Task.isCancelled { await oku(); try? await Task.sleep(for: .seconds(2.5)) }
        }
    }
    private func oynat(_ s: String, _ ad: String, _ k: String, _ b: CGFloat, _ o: Oynatici?) -> some View {
        Button { Task { do { try await c.uzakYap(d.id, "media.cmd", ["cmd": k, "player": o?.id ?? ""]); try? await Task.sleep(for: .milliseconds(350)); await oku() } catch { c.haber = error.localizedDescription } } } label: {
            Image(systemName: s).font(.system(size: b * 0.36, weight: .semibold)).frame(width: b, height: b).foregroundStyle(k == "toggle" ? .white : .primary).background(k == "toggle" ? AnyShapeStyle(LinearGradient.marka) : AnyShapeStyle(Color.kabarik), in: .circle)
        }.buttonStyle(.plain).disabled(o == nil || !d.connected).opacity(o == nil || !d.connected ? 0.45 : 1).accessibilityLabel(ad)
    }
}

struct EkranGoruntusu: View {
    @Environment(Cekirdek.self) private var c
    let d: Cihaz
    @State private var g: UIImage?
    @State private var suruyor = false
    @State private var surekli = false
    @State private var hata = ""
    @State private var tam = false
    private struct Yanit: Decodable { let jpeg: String }
    private func al() async {
        suruyor = true; defer { suruyor = false }
        do { let y: Yanit = try await c.uzak(d.id, "screen.get"); if let v = Data(base64Encoded: y.jpeg), let i = UIImage(data: v) { g = i; hata = "" } else { hata = "Görüntü okunamadı" } } catch { hata = error.localizedDescription; surekli = false }
    }
    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if !d.izinli("screen") { Kart { IzinYok("Ekran görüntüsü") } } else {
                if let g { Button { tam = true } label: { Image(uiImage: g).resizable().scaledToFit().clipShape(.rect(cornerRadius: 14, style: .continuous)) }.buttonStyle(.plain).accessibilityLabel("Bilgisayarın ekranı, büyütmek için dokun") }
                if !hata.isEmpty { Text(hata).foregroundStyle(Color.kotu) }
                Button { Task { await al() } } label: { Label(g == nil ? "Ekran görüntüsü al" : "Yenile", systemImage: "arrow.clockwise") }.buttonStyle(AnaDugme()).disabled(!d.connected || suruyor)
                Kart(dolgu: 14) { Toggle(isOn: $surekli) { VStack(alignment: .leading) { Text("Kendiliğinden yenile"); Not("Birkaç saniyede bir yeni görüntü alır. Canlı video değildir.") } }.disabled(!d.connected) }
            }
        }
        .task(id: surekli) { while surekli, !Task.isCancelled { await al(); try? await Task.sleep(for: .seconds(1.2)) } }
        .fullScreenCover(isPresented: $tam) { Buyutec(g: $g) }
    }
}
struct Buyutec: View {
    @Binding var g: UIImage?
    @Environment(\.dismiss) private var kapat
    @State private var o: CGFloat = 1
    @State private var son: CGFloat = 1
    @State private var y = CGSize.zero
    @State private var sonY = CGSize.zero
    var body: some View {
        ZStack { Color.black.ignoresSafeArea()
            if let g { Image(uiImage: g).resizable().scaledToFit().scaleEffect(o).offset(y)
                .gesture(MagnifyGesture().onChanged { o = min(8, max(1, son * $0.magnification)) }.onEnded { _ in son = o; if o == 1 { y = .zero; sonY = .zero } }.simultaneously(with: DragGesture().onChanged { y = CGSize(width: sonY.width + $0.translation.width, height: sonY.height + $0.translation.height) }.onEnded { _ in sonY = y }))
                .onTapGesture(count: 2) { withAnimation(.snappy) { o = o > 1 ? 1 : 3; son = o; y = .zero; sonY = .zero } } }
        }.overlay(alignment: .topTrailing) { Button { kapat() } label: { Image(systemName: "xmark").font(.headline).foregroundStyle(.white).frame(width: 44, height: 44).background(.white.opacity(0.2), in: .circle) }.padding().accessibilityLabel("Kapat") }
    }
}

struct BilgiSayfasi: View {
    @Environment(Cekirdek.self) private var c
    let d: Cihaz
    @State private var h: Hiz?
    @State private var suruyor = false
    var body: some View {
        let i = d.info
        let l: [(String, String)] = [("Sistem", i?.system ?? (d.model.isEmpty ? d.os : d.model)), ("Pil", i?.battery.map { "%\($0)" + (i?.charging == true ? ", şarj oluyor" : "") } ?? "bilinmiyor"),
            ("Depolama", (i?.total ?? 0) > 0 ? "\(boyut(i?.free ?? 0)) boş, toplam \(boyut(i?.total ?? 0))" : "bilinmiyor"), ("Adres", d.addr.isEmpty ? "yok" : d.addr), ("Gecikme", d.connected && d.rtt > 0 ? d.rtt.formatted(.number.precision(.fractionLength(1))) + " ms" : "yok"), ("Eşleşme", once(d.pairedAt))]
        VStack(spacing: 12) {
            Kart { ForEach(l, id: \.0) { k, v in HStack(alignment: .top) { Text(k).foregroundStyle(.secondary).frame(width: 96, alignment: .leading); Text(v).textSelection(.enabled) }.font(.subheadline).padding(.vertical, 4) } }
            Kart {
                Bolum("Ağ hız testi"); Not("İki cihaz arasındaki gerçek hızı şifreli bağlantı üzerinden ölçer, yaklaşık 6 saniye sürer.")
                if let h { HStack { ForEach([("Gönderme", boyut(h.up) + "/sn"), ("Alma", boyut(h.down) + "/sn"), ("Gecikme", h.rtt.formatted(.number.precision(.fractionLength(1))) + " ms")], id: \.0) { k, v in VStack(alignment: .leading) { Text(v).font(.headline); Text(k).font(.footnote).foregroundStyle(.secondary) }.frame(maxWidth: .infinity, alignment: .leading) } }.padding(.top, 6) }
                Button { suruyor = true; Task { do { h = try await c.cagir("speed", ["device": d.id]) } catch { c.haber = error.localizedDescription }; suruyor = false } } label: { if suruyor { HStack { ProgressView(); Text("Ölçülüyor") } } else { Text(h == nil ? "Testi başlat" : "Yeniden ölç") } }.buttonStyle(YanDugme()).disabled(suruyor || !d.connected).padding(.top, 6)
            }
        }
    }
}

struct Izinler: View {
    @Environment(Cekirdek.self) private var c
    let d: Cihaz, bitti: () -> Void
    @State private var sor = false
    @State private var mb = ""
    @State private var tur = ""
    private func kural(_ k: Kural) { c.yolla("device.rules", ["device": d.id, "rules": ["auto": k.auto, "maxMB": k.maxMB, "exts": k.exts] as [String: Any]]) }
    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Kart {
                Bolum("Bu iPhone'da neler yapabilir")
                ForEach([("files", "Dosya gönderme", "Gelen her dosya yine sana sorulur"), ("text", "Metin ve bağlantı gönderme", ""), ("info", "Pil ve depolama bilgisi", ""), ("clipboard", "Pano alma", "Diğer cihazda kopyaladığın metin, MG Connect ekrandayken bu iPhone'un panosuna yazılır"), ("sync", "Klasör eşitleme", "Dosyalar'daki MG Connect / Eşitleme klasörü iki cihazda aynı tutulur. İki cihazda da açık olmalı. Silme aktarılmaz")], id: \.0) { k, t, n in
                    Toggle(isOn: Binding(get: { d.perms[k] == true }, set: { c.yolla("device.perms", ["device": d.id, "perms": [k: $0]]) })) { VStack(alignment: .leading, spacing: 1) { Text(t); if !n.isEmpty { Text(n).font(.footnote).foregroundStyle(.secondary) } } }.padding(.vertical, 4)
                }
            }
            Kart {
                Bolum("Otomatik dosya alma")
                Toggle("Sormadan kabul et", isOn: Binding(get: { d.rules.auto }, set: { var k = d.rules; k.auto = $0; kural(k) }))
                if d.rules.auto {
                    TextField("En büyük boyut (MB), 0 sınırsız", text: $mb).keyboardType(.numberPad).padding(13).background(Color.kabarik, in: .rect(cornerRadius: 14))
                    TextField("Yalnızca bu türler: jpg, mp4, pdf", text: $tur).textInputAutocapitalization(.never).autocorrectionDisabled().padding(13).background(Color.kabarik, in: .rect(cornerRadius: 14))
                    Button("Kaydet") { kural(Kural(auto: true, maxMB: Int(mb) ?? 0, exts: tur.split(separator: ",").map { $0.trimmingCharacters(in: .whitespaces) })); c.haber = "Kaydedildi" }.buttonStyle(YanDugme())
                }
            }
            Button("Eşleştirmeyi kaldır") { sor = true }.buttonStyle(YanDugme(renk: .kotu))
        }
        .onAppear { mb = String(d.rules.maxMB); tur = d.rules.exts.joined(separator: ", ") }
        .confirmationDialog("Eşleştirme kaldırılsın mı?", isPresented: $sor, titleVisibility: .visible) { Button("Kaldır", role: .destructive) { c.yolla("device.unpair", ["device": d.id]); bitti() } } message: { Text("\(d.name) artık bu iPhone'a bağlanamaz. Alınan dosyalar silinmez.") }
    }
}

struct Ayarlar: View {
    @Environment(Cekirdek.self) private var c
    @AppStorage("tema") private var tema = "system"
    @State private var ad = ""
    @State private var sec = false
    @State private var klasor = ""
    @State private var arka = ArkaPlan.istenen
    var body: some View {
        let k = c.durum.`self`
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    Kart {
                        Bolum("Bu iPhone'un adı")
                        TextField("Ad", text: $ad).submitLabel(.done).onSubmit { if !ad.isEmpty { c.yolla("settings", ["set": ["name": ad]]) } }.padding(13).background(Color.kabarik, in: .rect(cornerRadius: 14))
                        Not("Adres: \(k.addrs.isEmpty ? "Wi-Fi yok" : k.addrs.joined(separator: ", ")), kapı \(String(k.port))")
                    }
                    Kart { Bolum("Görünüm"); Picker("Tema", selection: $tema) { Text("Sistem").tag("system"); Text("Açık").tag("light"); Text("Koyu").tag("dark"); Text("Siyah").tag("black") }.pickerStyle(.segmented) }
                    Kart {
                        Bolum("Gelen dosyalar"); Not(klasor)
                        HStack { Button("Klasör seç") { sec = true }.buttonStyle(YanDugme()); if klasor != "MG Connect / Gelen" { Button("Varsayılan") { c.klasorSec(nil); klasor = c.klasorAdi }.buttonStyle(YanDugme()) } }
                    }.fileImporter(isPresented: $sec, allowedContentTypes: [.folder]) { r in if case .success(let u) = r { c.klasorSec(u); klasor = c.klasorAdi } }
                    Kart {
                        Bolum("Arka plan")
                        Toggle(isOn: $arka) { VStack(alignment: .leading, spacing: 1) { Text("Arka planda bağlı kal"); Text("MG Connect ekranda değilken de dosya gönderir ve alır. Pil kullanımını artırır. Yarım saat hiçbir cihaz bağlı olmazsa kendiliğinden durur, MG Connect'i açınca sürer. Uygulamayı yukarı kaydırıp kapatırsan da durur.").font(.footnote).foregroundStyle(.secondary) } }
                            .onChange(of: arka) { _, v in ArkaPlan.istenen = v; if v { Bildirim.ortak.izinIste() } }
                    }
                    Kart { Bolum("İzinler"); Not("Cihazlar bulunmuyorsa Yerel Ağ izni açık olmalı."); Button("iPhone ayarlarını aç") { if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) } }.buttonStyle(YanDugme()) }
                    if Cekirdek.grup == nil { Kart { Bolum("Paylaş menüsü"); Not("Bu kurulumda App Groups izni yok, bu yüzden paylaş menüsündeki MG Connect dosya aktaramaz. “Birlikte aç” ve uygulama içinden gönderme çalışır.") } }
                    if !c.durum.log.isEmpty { Kart { Bolum("Bağlantı geçmişi"); ForEach(Array(c.durum.log.suffix(12).reversed().enumerated()), id: \.offset) { _, l in HStack { Text("\(l.name), \(["connected": "bağlandı", "disconnected": "koptu", "paired": "eşleşti", "unpaired": "eşleştirme kaldırıldı", "text": "metin gönderdi"][l.kind] ?? l.kind)"); Spacer(); Text(Date(timeIntervalSince1970: TimeInterval(l.time)), format: .dateTime.day().month().hour().minute()).foregroundStyle(.secondary) }.font(.footnote) } } }
                    Not("MG Connect \(Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? k.version)").accessibilityIdentifier("surum").frame(maxWidth: .infinity)
                }.padding(18)
            }.background(Zemin()).navigationTitle("Ayarlar").scrollDismissesKeyboard(.interactively)
        }.onAppear { ad = k.name; klasor = c.klasorAdi }.onChange(of: k.name) { _, n in ad = n }
    }
}
