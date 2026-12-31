import SwiftUI

struct Kok: View {
    @Environment(Cekirdek.self) private var c
    @State private var sekme = 0
    @State private var okut = false
    @State private var goster = false
    @State private var elle = false
    @State private var baglanti: String?
    @State private var paylasilan: Paylasilan?
    @Environment(\.scenePhase) private var evre

    var body: some View {
        @Bindable var c = c
        TabView(selection: $sekme) {
            AnaEkran(okut: $okut, goster: $goster, elle: $elle).tabItem { Label("Cihazlar", systemImage: "laptopcomputer.and.iphone") }.tag(0)
            Aktarimlar().tabItem { Label("Aktarımlar", systemImage: "arrow.up.arrow.down") }.badge(c.durum.transfers.filter(\.suruyor).count).tag(1)
            Ayarlar().tabItem { Label("Ayarlar", systemImage: "gearshape") }.tag(2)
        }
        .overlay(alignment: .bottom) { if let h = c.haber { Haber(m: h) } }.animation(.snappy, value: c.haber)
        .task(id: c.haber) { guard c.haber != nil else { return }; try? await Task.sleep(for: .seconds(3.5)); if !Task.isCancelled { c.haber = nil } }
        .sheet(item: Binding(get: { c.durum.prompts.first { $0.kind != "command" } }, set: { _ in })) { SoruEkrani(s: $0).interactiveDismissDisabled() }
        .sheet(isPresented: $goster) { KodEkrani() }
        .sheet(isPresented: $elle) { ElleEkle() }
        .sheet(item: $paylasilan) { p in Gonderilecek(p: p) }
        .sheet(isPresented: Binding(get: { c.gelenMetin != nil }, set: { if !$0 { c.gelenMetin = nil } })) { if let g = c.gelenMetin { GelenMetin(ad: g.ad, metin: g.metin) } }
        .fullScreenCover(isPresented: $okut) { Okuyucu { m in okut = false; c.yolla("pair.qr.scan", ["url": m]) } kapat: { okut = false } }
        .confirmationDialog("Bu bağlantıyla eşleştirme başlatılsın mı?", isPresented: Binding(get: { baglanti != nil }, set: { if !$0 { baglanti = nil } }), titleVisibility: .visible) {
            Button("Eşleştir") { if let b = baglanti { c.yolla("pair.qr.scan", ["url": b]) } }
        } message: { Text("Bağlantıyı kendi cihazın göstermiyorsa vazgeç.") }
        .alert("MG Connect başlatılamadı", isPresented: Binding(get: { c.hata != nil }, set: { _ in })) {} message: { Text(c.hata ?? "") }
        .onOpenURL { u in
            if u.scheme == "mgconnect" { if u.host == "pair" { baglanti = u.absoluteString } else { paylasimaBak() } }
            else if u.isFileURL { dosyaAl(u) }
        }
        .onChange(of: evre, initial: true) { _, e in if e == .active { paylasimaBak() } }
    }

    /// Paylaş menüsündeki uzantının bıraktığı dosyalar
    private func paylasimaBak() {
        guard paylasilan == nil, let g = Cekirdek.grup?.appendingPathComponent("Paylas", isDirectory: true) else { return }
        let fm = FileManager.default, l = (try? fm.contentsOfDirectory(at: g, includingPropertiesForKeys: [.contentModificationDateKey])) ?? []
        let hazir = l.filter { fm.fileExists(atPath: $0.appendingPathComponent("hazir").path) }.sorted { $0.lastPathComponent > $1.lastPathComponent }
        guard let k = hazir.first else { return }
        // Yalnızca son paylaşılan kalır
        for e in hazir.dropFirst() { try? fm.removeItem(at: e) }
        let d = (try? fm.contentsOfDirectory(at: k.appendingPathComponent("dosya"), includingPropertiesForKeys: nil)) ?? []
        paylasilan = Paylasilan(dosyalar: d, metin: (try? String(contentsOf: k.appendingPathComponent("metin"), encoding: .utf8)) ?? "", klasor: k)
    }
    /// "Birlikte aç" ile gelen dosya
    private func dosyaAl(_ u: URL) {
        let a = u.startAccessingSecurityScopedResource(); defer { if a { u.stopAccessingSecurityScopedResource() } }
        let k = Cekirdek.geciciKlasor(), h = k.appendingPathComponent(u.lastPathComponent)
        do { try FileManager.default.copyItem(at: u, to: h); paylasilan = Paylasilan(dosyalar: [h], metin: "", klasor: k) } catch { c.haber = "Dosya okunamadı" }
    }
}

struct Haber: View {
    let m: String
    var body: some View {
        Text(m).font(.subheadline.weight(.medium)).foregroundStyle(.white).multilineTextAlignment(.center).padding(.horizontal, 18).padding(.vertical, 12).background(Color(0x1C2136, 0x2A3049), in: .capsule)
            .shadow(color: .black.opacity(0.25), radius: 14, y: 5).padding(.horizontal, 24).padding(.bottom, 64).transition(.move(edge: .bottom).combined(with: .opacity)).accessibilityAddTraits(.updatesFrequently)
    }
}

struct AnaEkran: View {
    @Environment(Cekirdek.self) private var c
    @Binding var okut: Bool
    @Binding var goster: Bool
    @Binding var elle: Bool
    var body: some View {
        let d = c.durum, bagli = d.eslesen.filter(\.connected).count
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    HStack(spacing: 12) {
                        Image("Logo").resizable().scaledToFit().frame(width: 40, height: 34)
                        VStack(alignment: .leading, spacing: 0) { Text("MG Connect").font(.title2.bold()); Not(bagli > 0 ? "\(bagli) cihaz bağlı" : "Bağlı cihaz yok") }
                    }.padding(.bottom, 8)
                    if d.eslesen.isEmpty {
                        Kart(dolgu: 22) {
                            Text("Bilgisayarını ekle").font(.title3.bold())
                            Not("Bilgisayarda MG Connect'i aç, “QR ile eşleştir”e bas ve kodu buradan okut. İki cihaz da aynı Wi-Fi ağında olmalı.")
                            Button { okut = true } label: { Label("QR kodu okut", systemImage: "qrcode.viewfinder") }.buttonStyle(AnaDugme()).padding(.top, 10)
                        }
                    }
                    ForEach(d.eslesen, id: \.eslesenNo) { x in NavigationLink(value: x.id) { CihazKarti(d: x) }.buttonStyle(.plain).accessibilityIdentifier("cihaz") }
                    ForEach(d.transfers) { AktarimKarti(t: $0) }
                    HStack(spacing: 10) { Bolum("Yakındaki cihazlar"); if d.yakin.isEmpty, bagli == 0 { ProgressView().controlSize(.small) } }
                    if d.yakin.isEmpty { Not("Aranıyor. Yerel ağ iznini vermediysen iPhone Ayarları'nda MG Connect için aç. QR kodu ya da IP adresiyle de ekleyebilirsin.") }
                    ForEach(d.yakin, id: \.yakinNo) { x in
                        Kart(dolgu: 14) {
                            HStack(spacing: 12) {
                                Rozet(os: x.os, acik: false, boy: 42)
                                VStack(alignment: .leading, spacing: 1) { Text(x.name).font(.subheadline.weight(.semibold)).lineLimit(1); Text(x.addr).font(.footnote).foregroundStyle(.secondary).lineLimit(1) }
                                Spacer(minLength: 0)
                                Button("Eşleştir") { c.yolla("pair.start", ["device": x.id]) }.buttonStyle(.bordered).buttonBorderShape(.capsule)
                            }
                        }
                    }
                    if !d.eslesen.isEmpty { Button { okut = true } label: { Label("QR kodu okut", systemImage: "qrcode.viewfinder") }.buttonStyle(YanDugme()).padding(.top, 4) }
                    HStack(spacing: 10) {
                        Button { goster = true } label: { Label("Kodumu göster", systemImage: "qrcode") }.buttonStyle(YanDugme())
                        Button { elle = true } label: { Label("IP ile ekle", systemImage: "network") }.buttonStyle(YanDugme())
                    }
                    if !d.history.isEmpty { Bolum("Son aktarımlar"); ForEach(Array(d.history.prefix(4).enumerated()), id: \.offset) { GecmisSatiri(h: $1) } }
                }.padding(18).padding(.bottom, 40).animation(.snappy, value: d.devices.map(\.eslesenNo) + d.eslesen.map(\.id))
            }
            .background(Zemin()).toolbar(.hidden, for: .navigationBar)
            .navigationDestination(for: String.self) { CihazEkrani(id: $0) }
            .refreshable { c.yolla("refresh"); try? await Task.sleep(for: .milliseconds(600)) }
        }
    }
}

struct CihazKarti: View {
    let d: Cihaz
    var body: some View {
        Kart {
            HStack(spacing: 14) {
                Rozet(os: d.os, acik: d.connected)
                VStack(alignment: .leading, spacing: 2) {
                    Text(d.name).font(.headline).lineLimit(1)
                    HStack(spacing: 3) { Nabiz(acik: d.connected).padding(.leading, -5); Text(d.connected ? "Bağlı" + (d.info?.battery.map { ", pil %\($0)" } ?? "") : "Çevrimdışı, " + once(d.lastSeen)).font(.subheadline).foregroundStyle(.secondary).lineLimit(1) }
                }
                Spacer(minLength: 0)
                Image(systemName: "chevron.right").font(.footnote.weight(.semibold)).foregroundStyle(.tertiary)
            }
        }
    }
}

struct Aktarimlar: View {
    @Environment(Cekirdek.self) private var c
    var body: some View {
        NavigationStack {
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 10) {
                    ForEach(c.durum.transfers) { AktarimKarti(t: $0) }
                    if c.durum.transfers.isEmpty && c.durum.history.isEmpty { Not("Henüz aktarım yok. Fotoğraflar'daki ya da başka bir uygulamadaki paylaş menüsünden de MG Connect'i seçebilirsin.") }
                    if !c.durum.history.isEmpty { HStack { Bolum("Geçmiş"); Spacer(); Button("Temizle") { c.yolla("history.clear") }.font(.subheadline) } }
                    ForEach(Array(c.durum.history.enumerated()), id: \.offset) { GecmisSatiri(h: $1) }
                }.padding(18)
            }.background(Zemin()).navigationTitle("Aktarımlar")
        }
    }
}

struct SoruEkrani: View {
    @Environment(Cekirdek.self) private var c
    let s: Soru
    var body: some View {
        // Soru açıkken durumu değişebilir (karşı taraf bekleniyor gibi)
        let s = c.durum.prompts.first { $0.id == self.s.id } ?? s
        Alt {
            if s.kind == "pair" {
                Text("\(s.name) ile eşleştir").font(.title2.bold())
                Not(s.waiting == true ? "Karşı cihazda da onaylanması bekleniyor." : s.code == nil ? "Bu telefondaki QR kodunu okuttu. Cihaz seninse onayla." : "Aşağıdaki kod diğer cihazda da aynıysa onayla. Farklıysa reddet.")
                if let k = s.code {
                    HStack(spacing: 8) { ForEach(Array(k.enumerated()), id: \.offset) { Text(String($1)).font(.system(size: 30, weight: .bold, design: .rounded)).frame(maxWidth: 48, minHeight: 60).background(Color.kabarik, in: .rect(cornerRadius: 14, style: .continuous)) } }
                        .frame(maxWidth: .infinity).accessibilityElement().accessibilityLabel("Kod " + k.map(String.init).joined(separator: " "))
                }
                if s.waiting == true { ProgressView().frame(maxWidth: .infinity) } else { Button(s.code == nil ? "Eşleştir" : "Kod aynı, eşleştir") { c.yanitla(s, true) }.buttonStyle(AnaDugme()) }
            } else {
                let cakisan = s.conflicts ?? []
                Text("\(s.name) dosya gönderiyor").font(.title2.bold())
                Not(((s.count ?? 1) > 1 ? "\(s.count!) dosya, " : "") + "toplam \(boyut(s.total ?? 0))")
                VStack(alignment: .leading, spacing: 4) { ForEach(s.files ?? [], id: \.self) { Text($0).lineLimit(1).truncationMode(.middle) }; if (s.count ?? 0) > (s.files ?? []).count { Not("ve \(s.count! - s.files!.count) dosya daha") } }
                Not("Kaydedileceği yer: \(c.klasorAdi)")
                if !cakisan.isEmpty { Text(cakisan.count == 1 ? "“\(cakisan[0])” klasörde zaten var." : "\(cakisan.count) dosya klasörde zaten var.").font(.subheadline).foregroundStyle(Color(0x9A5B00, 0xFFC15E)) }
                Button(cakisan.isEmpty ? "Kabul et" : "İkisini de tut") { c.yanitla(s, true) }.buttonStyle(AnaDugme())
                if !cakisan.isEmpty { Button("Üzerine yaz") { c.yanitla(s, true, "overwrite") }.buttonStyle(YanDugme(renk: .kotu)) }
                if !cakisan.isEmpty, (s.count ?? 1) > 1 { Button("Var olanları atla") { c.yanitla(s, true, "skip") }.buttonStyle(YanDugme()) }
            }
            Button(s.waiting == true ? "Vazgeç" : "Reddet") { c.yanitla(s, false) }.buttonStyle(YanDugme())
        }
    }
}

struct KodEkrani: View {
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var kapat
    @State private var satir: [String] = []
    @State private var hata = ""
    private struct Kod: Decodable { let rows: [String] }
    var body: some View {
        Alt {
            Text("Bu iPhone'u eşleştir").font(.title2.bold())
            Not("Diğer telefonda MG Connect'i açıp bu kodu okut. Kod 3 dakika geçerli ve tek kullanımlık.")
            if hata.isEmpty {
                Canvas { g, s in let n = CGFloat(satir.count); guard n > 0 else { return }; let b = s.width / n
                    for (y, r) in satir.enumerated() { for (x, k) in r.enumerated() where k == "1" { g.fill(Path(CGRect(x: CGFloat(x) * b, y: CGFloat(y) * b, width: b + 0.4, height: b + 0.4)), with: .color(Color(0x0C1126, 0x0C1126))) } } }
                    .aspectRatio(1, contentMode: .fit).padding(20).background(.white, in: .rect(cornerRadius: 24, style: .continuous)).frame(maxWidth: 270).frame(maxWidth: .infinity).accessibilityLabel("Eşleştirme QR kodu")
            } else { Text(hata).foregroundStyle(Color.kotu) }
            Button("Kapat") { kapat() }.buttonStyle(YanDugme())
        }
        .task { do { let k: Kod = try await c.cagir("pair.qr.show"); satir = k.rows } catch { hata = error.localizedDescription } }
        .onDisappear { if !c.durum.prompts.contains(where: { $0.kind == "pair" }) { c.yolla("pair.qr.hide", sessiz: true) } }
        .onChange(of: c.durum.prompts.contains { $0.kind == "pair" }) { _, v in if v { kapat() } }
    }
}

struct ElleEkle: View {
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var kapat
    @State private var ip = ""
    @State private var hata = ""
    @State private var suruyor = false
    @FocusState private var odak: Bool
    var body: some View {
        Alt {
            Text("IP adresiyle ekle").font(.title2.bold())
            Not("Diğer cihazın adresi, oradaki MG Connect ayarlarında yazar.")
            TextField("192.168.1.20", text: $ip).keyboardType(.numbersAndPunctuation).textInputAutocapitalization(.never).autocorrectionDisabled().focused($odak).submitLabel(.go).onSubmit(baglan)
                .padding(15).background(Color.kabarik, in: .rect(cornerRadius: 16, style: .continuous)).accessibilityIdentifier("adres")
            if !hata.isEmpty { Text(hata).font(.subheadline).foregroundStyle(Color.kotu) }
            Button(suruyor ? "Aranıyor…" : "Bağlan", action: baglan).buttonStyle(AnaDugme()).disabled(suruyor || ip.isEmpty)
        }.onAppear { odak = true }
    }
    private func baglan() {
        let p = ip.trimmingCharacters(in: .whitespaces).split(separator: ":"); guard let h = p.first else { return }
        suruyor = true; hata = ""
        Task {
            do { let id: String = try await c.cagir("peer.add", ["host": String(h), "port": p.count > 1 ? Int(p[1]) ?? 0 : 0]); kapat(); try? await Task.sleep(for: .milliseconds(500)); c.yolla("pair.start", ["device": id]) }
            catch { hata = "Cihaza ulaşılamadı. Adresi, ağı ve yerel ağ iznini denetle." }
            suruyor = false
        }
    }
}

struct Paylasilan: Identifiable { let id = UUID(); let dosyalar: [URL], metin: String, klasor: URL? }

struct Gonderilecek: View {
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var kapat
    let p: Paylasilan
    @State private var gitti = false
    var body: some View {
        let l = c.durum.eslesen.filter(\.connected)
        Alt {
            Text("Hangi cihaza gönderilsin?").font(.title2.bold())
            Not(p.dosyalar.count == 1 ? p.dosyalar[0].lastPathComponent : p.dosyalar.isEmpty ? String(p.metin.prefix(120)) : "\(p.dosyalar.count) dosya")
            if l.isEmpty { Not("Bağlı cihaz yok. Bilgisayarda MG Connect açık olmalı; bağlanınca burada görünür.") }
            ForEach(l) { d in
                Button {
                    gitti = true
                    if p.dosyalar.isEmpty { c.yolla("text", ["device": d.id, "text": p.metin]); if let k = p.klasor { try? FileManager.default.removeItem(at: k) } } else { c.gonder(d.id, p.dosyalar, sil: p.klasor) }
                    kapat()
                } label: { Kart(dolgu: 12) { HStack(spacing: 14) { Rozet(os: d.os, acik: true, boy: 42); Text(d.name).font(.headline); Spacer() } } }.buttonStyle(.plain)
            }
            Button("Vazgeç") { kapat() }.buttonStyle(YanDugme())
        }.onDisappear { if !gitti, let k = p.klasor { try? FileManager.default.removeItem(at: k) } }
    }
}

struct GelenMetin: View {
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var kapat
    @Environment(\.openURL) private var ac
    let ad: String, metin: String
    var body: some View {
        let u = URL(string: metin.trimmingCharacters(in: .whitespacesAndNewlines)).flatMap { ["http", "https"].contains($0.scheme) && $0.host != nil ? $0 : nil }
        Alt {
            Text(u != nil ? "\(ad) bağlantı gönderdi" : "\(ad) metin gönderdi").font(.title2.bold())
            Text(metin.prefix(3000)).textSelection(.enabled).lineLimit(12)
            if let u { Button("Bağlantıyı aç") { ac(u); kapat() }.buttonStyle(AnaDugme()) }
            Button("Kopyala") { UIPasteboard.general.string = metin; kapat() }.buttonStyle(YanDugme())
        }
    }
}
