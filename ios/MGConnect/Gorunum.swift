import QuickLook
import SwiftUI

extension Color {
    init(_ acik: UInt32, _ koyu: UInt32) {
        self.init(uiColor: UIColor { t in let h = t.userInterfaceStyle == .dark ? koyu : acik; return UIColor(red: CGFloat(h >> 16 & 255) / 255, green: CGFloat(h >> 8 & 255) / 255, blue: CGFloat(h & 255) / 255, alpha: 1) })
    }
    static let mavi = Color(0x2B5BE0, 0x7DA3FF), mor = Color(0x7038D8, 0xB794FF), iyi = Color(0x0A8F63, 0x3DDCA6), kotu = Color(0xC4263F, 0xFF8595)
    static let zemin = Color(0xF4F5FA, 0x0D101B), kart = Color(0xFFFFFF, 0x161A29), kabarik = Color(0xE9ECF6, 0x232840)
}
extension LinearGradient {
    static let marka = LinearGradient(colors: [Color(0x2F62F0, 0x2F62F0), Color(0x7A3FF0, 0x7A3FF0)], startPoint: .topLeading, endPoint: .bottomTrailing)
    static let cubuk = LinearGradient(colors: [Color(0x1FA5FF, 0x1FA5FF), Color(0x8A4BFF, 0x8A4BFF)], startPoint: .leading, endPoint: .trailing)
}
extension EnvironmentValues { @Entry var siyah = false }

struct Zemin: View { @Environment(\.siyah) var siyah; var body: some View { (siyah ? Color.black : .zemin).ignoresSafeArea() } }

struct Kart<I: View>: View {
    @Environment(\.siyah) private var siyah
    var dolgu: CGFloat = 18
    @ViewBuilder var ic: I
    var body: some View {
        VStack(alignment: .leading, spacing: 8) { ic }.frame(maxWidth: .infinity, alignment: .leading).padding(dolgu)
            .background(siyah ? Color(0x0C0D12, 0x0C0D12) : .kart, in: .rect(cornerRadius: 24, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(.primary.opacity(0.07)))
    }
}
struct AnaDugme: ButtonStyle {
    @Environment(\.isEnabled) private var acik
    func makeBody(configuration c: Configuration) -> some View {
        c.label.font(.body.weight(.semibold)).foregroundStyle(.white).frame(maxWidth: .infinity, minHeight: 52).background(LinearGradient.marka, in: .rect(cornerRadius: 17, style: .continuous))
            .opacity(acik ? 1 : 0.4).scaleEffect(c.isPressed ? 0.97 : 1).animation(.snappy(duration: 0.15), value: c.isPressed)
    }
}
struct YanDugme: ButtonStyle {
    @Environment(\.isEnabled) private var acik
    var renk: Color = .primary
    func makeBody(configuration c: Configuration) -> some View {
        c.label.font(.subheadline.weight(.semibold)).foregroundStyle(renk).frame(maxWidth: .infinity, minHeight: 48).background(Color.kabarik, in: .rect(cornerRadius: 16, style: .continuous))
            .opacity(acik ? 1 : 0.45).scaleEffect(c.isPressed ? 0.97 : 1).animation(.snappy(duration: 0.15), value: c.isPressed)
    }
}
struct Rozet: View {
    let os: String, acik: Bool; var boy: CGFloat = 48
    var body: some View {
        Image(systemName: os == "linux" ? "laptopcomputer" : "iphone").font(.system(size: boy * 0.42, weight: .medium)).foregroundStyle(acik ? Color.mavi : .secondary)
            .frame(width: boy, height: boy).background(acik ? AnyShapeStyle(LinearGradient.marka.opacity(0.22)) : AnyShapeStyle(Color.kabarik), in: .rect(cornerRadius: boy * 0.31, style: .continuous)).accessibilityHidden(true)
    }
}
/// Bağlıyken yayılan halka
struct Nabiz: View {
    let acik: Bool
    @Environment(\.accessibilityReduceMotion) private var durgun
    @State private var buyuk = false
    var body: some View {
        ZStack {
            if acik && !durgun { Circle().stroke(Color.iyi, lineWidth: 1.5).scaleEffect(buyuk ? 2.3 : 1).opacity(buyuk ? 0 : 0.8).animation(.easeOut(duration: 1.8).repeatForever(autoreverses: false), value: buyuk).onAppear { buyuk = true } }
            Circle().fill(acik ? Color.iyi : .secondary.opacity(0.6))
        }.frame(width: 8, height: 8).padding(5).accessibilityHidden(true)
    }
}
struct Cubuk: View {
    let oran: Double, etkin: Bool
    var body: some View {
        GeometryReader { g in
            Capsule().fill(Color.kabarik)
            if oran > 0 { Capsule().fill(LinearGradient.cubuk).frame(width: max(8, g.size.width * min(1, oran))).opacity(etkin ? 1 : 0.45).animation(.smooth(duration: 0.3), value: oran) }
        }.frame(height: 8).accessibilityElement().accessibilityLabel("İlerleme").accessibilityValue("Yüzde \(Int(oran * 100))")
    }
}
struct Bolum: View { let m: String; init(_ m: String) { self.m = m }; var body: some View { Text(m).font(.headline).padding(.top, 6).accessibilityAddTraits(.isHeader) } }
struct Not: View { let m: String; init(_ m: String) { self.m = m }; var body: some View { Text(m).font(.subheadline).foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true) } }

/// Alttan açılan pencerelerin ortak düzeni; yüksekliği içeriğe göre ayarlanır
struct Alt<I: View>: View {
    @ViewBuilder var ic: I
    @State private var y: CGFloat = 300
    var body: some View {
        ScrollView { VStack(alignment: .leading, spacing: 16) { ic }.padding(24).frame(maxWidth: .infinity, alignment: .leading).onGeometryChange(for: CGFloat.self) { $0.size.height } action: { y = $0 } }
            .scrollBounceBehavior(.basedOnSize).presentationDetents([.height(y + 8), .large]).presentationDragIndicator(.visible).presentationBackground { Zemin() }.presentationCornerRadius(30)
    }
}

struct AktarimKarti: View {
    @Environment(Cekirdek.self) private var c
    let t: Aktarim
    private var alt: String {
        switch t.state {
        case "offered": t.dir == "out" ? "\(t.peer) onaylasın diye bekleniyor" : "Onayını bekliyor"
        case "queued": "Sırada"
        case "paused": "Duraklatıldı"
        case "waiting": "Bağlantı bekleniyor, kaldığı yerden sürecek"
        case "done": "Tamamlandı"
        case "failed": t.err ?? "Tamamlanamadı"
        case "cancelled": "İptal edildi"
        case "rejected": "Kabul edilmedi"
        default: t.peer + (t.count > 1 ? ", \(t.doneCount)/\(t.count) dosya" : "")
        }
    }
    var body: some View {
        Kart(dolgu: 16) {
            HStack(spacing: 12) {
                Image(systemName: t.kind == "sync" ? "arrow.triangle.2.circlepath" : t.dir == "out" ? "arrow.up.right" : "arrow.down.left").font(.headline).foregroundStyle(t.dir == "out" ? Color.mor : .mavi)
                VStack(alignment: .leading, spacing: 2) { Text(t.name).font(.subheadline.weight(.semibold)).lineLimit(1).truncationMode(.middle); Text(alt).font(.footnote).foregroundStyle(t.state == "failed" ? Color.kotu : .secondary).lineLimit(2) }
                Spacer(minLength: 0)
                if ["active", "queued", "waiting"].contains(t.state) { dugme("pause.fill", "Duraklat", "pause") }
                if t.state == "paused" { dugme("play.fill", "Sürdür", "resume") }
                if t.suruyor { dugme("xmark", "İptal et", "cancel") }
            }
            Cubuk(oran: t.oran, etkin: t.state == "active").padding(.top, 4)
            HStack { Text("%\(Int(t.oran * 100)), \(boyut(t.done)) / \(boyut(t.total))"); Spacer(); if t.state == "active" { Text("\(boyut(t.speed))/sn, \(kalan(t.eta))") } }.font(.footnote.monospacedDigit()).foregroundStyle(.secondary)
        }
    }
    private func dugme(_ s: String, _ ad: String, _ m: String) -> some View {
        Button { c.yolla("transfer." + m, ["id": t.id]) } label: { Image(systemName: s).font(.subheadline.weight(.bold)).frame(width: 40, height: 40).background(Color.kabarik, in: .circle).contentShape(.circle) }.buttonStyle(.plain).accessibilityLabel(ad)
    }
}
struct GecmisSatiri: View {
    let h: Gecmis
    @State private var ac: URL?
    private var dosya: URL? { guard h.dir == "in", h.state == "done", let p = h.path, FileManager.default.fileExists(atPath: p) else { return nil }; return URL(fileURLWithPath: p) }
    var body: some View {
        let u = dosya, tamam = h.state == "done"
        Button { ac = u } label: {
            Kart(dolgu: 14) {
                HStack(spacing: 14) {
                    Image(systemName: h.dir == "out" ? "arrow.up.right" : "arrow.down.left").foregroundStyle(!tamam ? Color.kotu : h.dir == "out" ? .mor : .mavi)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(h.name).font(.subheadline.weight(.medium)).lineLimit(1).truncationMode(.middle)
                        Text("\(h.peer), \(tamam ? boyut(h.total) : h.err ?? (h.state == "cancelled" ? "iptal edildi" : "kabul edilmedi")), \(once(h.finished))").font(.footnote).foregroundStyle(.secondary).lineLimit(2)
                    }
                    Spacer(minLength: 0)
                    if u != nil { Image(systemName: "chevron.right").font(.footnote.weight(.semibold)).foregroundStyle(.tertiary) }
                }
            }
        }.buttonStyle(.plain).disabled(u == nil).quickLookPreview($ac)
    }
}
