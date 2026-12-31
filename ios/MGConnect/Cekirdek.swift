import BackgroundTasks
import Network
import SwiftUI
import UIKit

struct Hata: LocalizedError { let metin: String; var errorDescription: String? { metin } }

private func al(_ p: UnsafeMutablePointer<CChar>?) -> Data {
    guard let p else { return Data() }
    defer { MGCFree(p) }
    return Data(bytes: p, count: strlen(p))
}
private func metinle(_ d: Data, _ f: (UnsafeMutablePointer<CChar>) -> UnsafeMutablePointer<CChar>?) -> Data {
    var b = [CChar](d.map { CChar(bitPattern: $0) }); b.append(0)
    return b.withUnsafeMutableBufferPointer { al(f($0.baseAddress!)) }
}

/// Ortak çekirdeğin Swift yüzü. Çekirdek çağrıları ağ beklerken bloklayabildiği için arka kuyrukta çalışır.
@MainActor @Observable final class Cekirdek {
    static let ortak = Cekirdek()
    var durum = Durum()
    var hata: String?
    var haber: String?
    var gelenMetin: (ad: String, metin: String)?
    var bitenAkis = ""
    @ObservationIgnored private let kuyruk = DispatchQueue(label: "mgc", attributes: .concurrent)
    @ObservationIgnored private var kesif: Kesif?
    @ObservationIgnored private let ag = NWPathMonitor()
    @ObservationIgnored private var agIsi: Task<Void, Never>?
    @ObservationIgnored private var bekleyenPano: String?
    @ObservationIgnored private var arka = UIBackgroundTaskIdentifier.invalid
    @ObservationIgnored private var erisim: [String: (acik: [URL], sil: URL?)] = [:]
    @ObservationIgnored private var hedef: URL?
    @ObservationIgnored private var uzunIs: AnyObject?
    @ObservationIgnored private var uyudu = false

    static let belgeler = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
    static let esitleme = belgeler.appendingPathComponent("Eşitleme", isDirectory: true)
    static let grup = (Bundle.main.object(forInfoDictionaryKey: "MGCGroup") as? String).flatMap { FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: $0) }

    func baslat() {
        let fm = FileManager.default, dest = fm.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        let gelen = secilenKlasor() ?? Self.belgeler.appendingPathComponent("Gelen", isDirectory: true)
        for u in [gelen, Self.esitleme] { try? fm.createDirectory(at: u, withIntermediateDirectories: true) }
        try? fm.removeItem(at: fm.temporaryDirectory.appendingPathComponent("gonder"))
        var veri = dest.appendingPathComponent("mgc", isDirectory: true); try? fm.createDirectory(at: veri, withIntermediateDirectories: true)
        // Kimlik anahtarı yedekle başka cihaza taşınmasın; telefon kilitliyken de açık aktarım sürebilsin
        var r = URLResourceValues(); r.isExcludedFromBackup = true; try? veri.setResourceValues(r)
        try? fm.setAttributes([.protectionKey: FileProtectionType.completeUntilFirstUserAuthentication], ofItemAtPath: veri.path)
        let c: [String: Any] = ["dataDir": veri.path, "partsDir": dest.appendingPathComponent("yarim").path, "downloadDir": gelen.path, "syncDir": Self.esitleme.path, "name": UIDevice.current.name, "os": "ios",
                                "model": UIDevice.current.model, "noUDP": true, "caps": ["info", "files", "text", "clipboard", "camera.send", "sync"]]
        let y = (try? JSONSerialization.jsonObject(with: metinle(try! JSONSerialization.data(withJSONObject: c)) { MGCStart($0) })) as? [String: Any]
        guard y?["ok"] as? Bool == true else { hata = y?["e"] as? String ?? "Çekirdek açılamadı"; return }
        Thread.detachNewThread { [weak self] in
            struct Olay: Decodable { var type: String; var state: Durum? }
            while true {
                let d = al(MGCNextEvent(60000))
                guard !d.isEmpty else { continue }
                let o = try? JSONDecoder().decode(Olay.self, from: d)
                if let s = o?.state { DispatchQueue.main.async { self?.yeni(s) } } else if let j = (try? JSONSerialization.jsonObject(with: d)) as? [String: Any] { DispatchQueue.main.async { self?.olay(j) } }
            }
        }
        Task {
            if let s: Durum = try? await cagir("state") { yeni(s); kesif = Kesif(id: s.`self`.id, kapi: s.`self`.port); kesif?.ad(s.`self`.name) }
        }
        ag.pathUpdateHandler = { [weak self] _ in Task { @MainActor in self?.agDegisti() } }
        ag.start(queue: .main)
        Bildirim.ortak.hazirla()
        if #available(iOS 26.0, *) { UzunAktarim.kaydet() }
    }

    private func agDegisti() {
        agIsi?.cancel()
        agIsi = Task { try? await Task.sleep(for: .milliseconds(700)); guard !Task.isCancelled else { return }; yolla("net.changed", sessiz: true); kesif?.yenile() }
    }

    // MARK: çağrılar

    private func ham(_ m: String, _ p: [String: Any]) async throws -> Any? {
        var p = p; p["m"] = m
        let d = try JSONSerialization.data(withJSONObject: p)
        let y: Data = await withCheckedContinuation { c in kuyruk.async { c.resume(returning: metinle(d) { MGCCall($0) }) } }
        guard let j = try JSONSerialization.jsonObject(with: y) as? [String: Any] else { throw Hata(metin: "Çekirdek yanıt vermedi") }
        guard j["ok"] as? Bool == true else { let e = j["e"] as? String ?? "Bilinmeyen hata"; throw Hata(metin: e.prefix(1).uppercased() + e.dropFirst()) }
        return j["r"]
    }
    func cagir<T: Decodable>(_ m: String, _ p: [String: Any] = [:]) async throws -> T {
        try JSONDecoder().decode(T.self, from: JSONSerialization.data(withJSONObject: try await ham(m, p) ?? NSNull(), options: .fragmentsAllowed))
    }
    func yap(_ m: String, _ p: [String: Any] = [:]) async throws { _ = try await ham(m, p) }
    /// Yanıtı beklenmeyen çağrı, hatası ekranın altında görünür
    func yolla(_ m: String, _ p: [String: Any] = [:], sessiz: Bool = false) {
        Task { do { try await yap(m, p) } catch { if !sessiz { haber = error.localizedDescription } } }
    }
    func uzak<T: Decodable>(_ c: String, _ m: String, _ p: [String: Any] = [:]) async throws -> T { try await cagir("remote", ["device": c, "method": m, "params": p]) }
    func uzakYap(_ c: String, _ m: String, _ p: [String: Any] = [:]) async throws { try await yap("remote", ["device": c, "method": m, "params": p]) }
    func yanitla(_ s: Soru, _ evet: Bool, _ ustune: String = "rename") { yolla("prompt.answer", ["answer": ["id": s.id, "ok": evet, "policy": ustune]]) }

    // MARK: olaylar

    private func yeni(_ s: Durum) {
        let eski = durum
        durum = s
        if eski.`self`.name != s.`self`.name { kesif?.ad(s.`self`.name) }
        if eski.eslesen.isEmpty, !s.eslesen.isEmpty, ArkaPlan.istenen { Bildirim.ortak.izinIste() }
        let etkin = s.transfers.filter { $0.state == "active" }
        UIApplication.shared.isIdleTimerDisabled = !etkin.isEmpty || !akisAcik.isEmpty
        if #available(iOS 26.0, *) { UzunAktarim.guncelle(s.transfers.filter { ["active", "queued", "waiting"].contains($0.state) }) }
        if etkin.isEmpty { arkaBitir() }
    }
    var akisAcik = ""

    private func olay(_ o: [String: Any]) {
        let ad = o["name"] as? String ?? "", metin = o["text"] as? String ?? ""
        let arkada = UIApplication.shared.applicationState != .active
        switch o["type"] as? String {
        case "prompt":
            guard arkada, let p = o["prompt"] as? [String: Any], let id = p["id"] as? String else { break }
            let kim = p["name"] as? String ?? "", kod = p["code"] as? String ?? ""
            if p["kind"] as? String == "pair" { Bildirim.ortak.goster(id, "\(kim) eşleşmek istiyor", kod.isEmpty ? "Onaylamak için dokun." : "Kodu karşılaştırmak için dokun: \(kod)") }
            else if p["kind"] as? String == "files" { Bildirim.ortak.goster(id, "\(kim) dosya gönderiyor", "\(p["text"] as? String ?? ""), \(boyut(p["total"] as? Int ?? 0)). Yanıtlamak için basılı tut.", dosyaSorusu: true) }
        case "prompt.gone": Bildirim.ortak.kaldir(o["id"] as? String ?? "")
        case "host": yanit(o)
        case "clip":
            // iOS panoyu arka planda yazdırmaz
            if UIApplication.shared.applicationState == .active { UIPasteboard.general.string = metin; haber = "\(ad) panosu kopyalandı" } else { bekleyenPano = metin }
        case "text":
            gelenMetin = (ad, metin)
            if arkada { Bildirim.ortak.goster("metin", "\(ad) metin gönderdi", String(metin.prefix(300))) }
        case "paired": haber = "\(ad) eşleşti"; UINotificationFeedbackGenerator().notificationOccurred(.success)
        case "pair.failed", "unpaired": haber = "\(ad): \(metin)"
        case "error": haber = metin
        case "camera.end": bitenAkis = o["stream"] as? String ?? ""
        case "transfer.end":
            let id = o["id"] as? String ?? "", gelen = o["dir"] as? String == "in"
            birak(id)
            guard o["kind"] as? String != "sync" else { break }
            switch o["state"] as? String {
            case "done":
                if arkada { Bildirim.ortak.goster("son-" + id, gelen ? "Dosya alındı" : "Dosya gönderildi", ad) }
                haber = gelen ? "\(ad) alındı" : "\(ad) gönderildi"; UINotificationFeedbackGenerator().notificationOccurred(.success)
            case "rejected" where !gelen: haber = "\(o["peer"] as? String ?? "") dosyayı kabul etmedi"
            case "failed":
                if arkada { Bildirim.ortak.goster("son-" + id, "Aktarım tamamlanamadı", "\(ad): \(o["err"] as? String ?? "")") }
                haber = "\(ad): \(o["err"] as? String ?? "")"
            default: break
            }
        default: break
        }
    }

    private func yanit(_ o: [String: Any]) {
        var p: [String: Any] = ["id": o["req"] as? String ?? ""]
        if o["method"] as? String == "info.get" {
            let d = UIDevice.current; d.isBatteryMonitoringEnabled = true
            var r: [String: Any] = ["system": "iOS \(d.systemVersion)"]
            if d.batteryLevel >= 0 { r["battery"] = Int((d.batteryLevel * 100).rounded()); r["charging"] = d.batteryState == .charging || d.batteryState == .full }
            if let v = try? URL(fileURLWithPath: NSHomeDirectory()).resourceValues(forKeys: [.volumeAvailableCapacityForImportantUsageKey, .volumeTotalCapacityKey]) { r["free"] = v.volumeAvailableCapacityForImportantUsage ?? 0; r["total"] = v.volumeTotalCapacity ?? 0 }
            p["result"] = r
        } else { p["error"] = "iPhone bu işlemi desteklemiyor" }
        yolla("host.reply", p, sessiz: true)
    }

    // MARK: gönderme

    /// Dosyalar uygulamasından seçilenler kopyalanmadan okunur; erişim aktarım bitene kadar açık tutulur.
    func gonder(_ cihaz: String, _ l: [URL], sil: URL? = nil) {
        guard !l.isEmpty else { return }
        let acik = l.filter { $0.startAccessingSecurityScopedResource() }
        Task {
            do { let id: String = try await cagir("send", ["device": cihaz, "items": l.map { ["path": $0.path] }]); erisim[id] = (acik, sil) }
            catch { haber = error.localizedDescription; acik.forEach { $0.stopAccessingSecurityScopedResource() }; if let sil { try? FileManager.default.removeItem(at: sil) } }
        }
    }
    private func birak(_ id: String) {
        guard let e = erisim.removeValue(forKey: id) else { return }
        e.acik.forEach { $0.stopAccessingSecurityScopedResource() }
        if let s = e.sil { try? FileManager.default.removeItem(at: s) }
    }
    nonisolated static func geciciKlasor() -> URL {
        let u = FileManager.default.temporaryDirectory.appendingPathComponent("gonder/" + UUID().uuidString, isDirectory: true)
        try? FileManager.default.createDirectory(at: u, withIntermediateDirectories: true); return u
    }

    // MARK: gelen klasörü

    private func secilenKlasor() -> URL? {
        guard let d = UserDefaults.standard.data(forKey: "klasor") else { return nil }
        var eski = false
        guard let u = try? URL(resolvingBookmarkData: d, bookmarkDataIsStale: &eski), u.startAccessingSecurityScopedResource() else { return nil }
        hedef = u; return u
    }
    var klasorAdi: String { hedef?.lastPathComponent ?? "MG Connect / Gelen" }
    func klasorSec(_ u: URL?) {
        let eski = hedef
        if let u {
            guard u.startAccessingSecurityScopedResource(), let d = try? u.bookmarkData() else { haber = "Bu klasöre yazılamıyor"; return }
            UserDefaults.standard.set(d, forKey: "klasor"); hedef = u
        } else { UserDefaults.standard.removeObject(forKey: "klasor"); hedef = nil }
        yolla("settings", ["set": ["downloadDir": (hedef ?? Self.belgeler.appendingPathComponent("Gelen")).path]])
        if durum.transfers.allSatisfy({ !$0.suruyor }) { eski?.stopAccessingSecurityScopedResource() }
    }

    // MARK: uygulamanın yaşamı

    func one() {
        ArkaPlan.ortak.dur()
        arkaBitir()
        if let p = bekleyenPano { UIPasteboard.general.string = p; bekleyenPano = nil; haber = "Gelen pano kopyalandı" }
        yolla("ui", ["on": true], sessiz: true)
        // iOS uyuttuğu uygulamanın bağlantılarını kapatır
        if uyudu { uyudu = false; yolla("wake", sessiz: true); kesif?.yenile() }
    }
    func arkaya() {
        uyudu = true
        yolla("ui", ["on": false], sessiz: true)
        if !durum.eslesen.isEmpty { ArkaPlan.ortak.basla() }
        guard durum.transfers.contains(where: { $0.state == "active" }), arka == .invalid else { return }
        // Sistem yaklaşık 30 saniye tanır; iOS 26'da uzun aktarım ayrıca UzunAktarim ile sürer
        arka = UIApplication.shared.beginBackgroundTask(withName: "aktarim") { [weak self] in self?.arkaBitir() }
    }
    private func arkaBitir() { if arka != .invalid { UIApplication.shared.endBackgroundTask(arka); arka = .invalid } }
}

/// iOS 26 ve sonrası: kullanıcının başlattığı aktarım, uygulama arka plandayken sistemin ilerleme göstergesiyle sürer.
@available(iOS 26.0, *) @MainActor enum UzunAktarim {
    private static var gorev: BGContinuedProcessingTask?
    private static var istendi = false
    private static var kimlik: String? {
        // Zipa'da kimlik değiştirilirse izin listesi eski kimlikte kalır, o zaman bu özellik kapalıdır
        (Bundle.main.object(forInfoDictionaryKey: "BGTaskSchedulerPermittedIdentifiers") as? [String])?.first { $0.hasPrefix((Bundle.main.bundleIdentifier ?? "-") + ".") }
    }
    static func kaydet() {
        guard let k = kimlik else { return }
        BGTaskScheduler.shared.register(forTaskWithIdentifier: k, using: .main) { t in
            guard let t = t as? BGContinuedProcessingTask else { t.setTaskCompleted(success: false); return }
            MainActor.assumeIsolated {
                gorev = t
                t.expirationHandler = { DispatchQueue.main.async { gorev = nil; istendi = false } }
                guncelle(Cekirdek.ortak.durum.transfers.filter { ["active", "queued", "waiting"].contains($0.state) })
            }
        }
    }
    private static func baslik(_ l: [Aktarim]) -> String {
        l.allSatisfy { $0.dir == "in" } ? "Dosya alınıyor" : l.allSatisfy { $0.dir == "out" } ? "Dosya gönderiliyor" : "Dosyalar aktarılıyor"
    }
    static func guncelle(_ l: [Aktarim]) {
        guard let k = kimlik else { return }
        if l.isEmpty { gorev?.setTaskCompleted(success: true); gorev = nil; istendi = false; return }
        let toplam = l.reduce(0) { $0 + $1.total }, biten = l.reduce(0) { $0 + $1.done }
        if let g = gorev {
            g.progress.totalUnitCount = Int64(max(1, toplam)); g.progress.completedUnitCount = Int64(biten)
            g.updateTitle(baslik(l), subtitle: "\(boyut(biten)) / \(boyut(toplam))")
        } else if !istendi, UIApplication.shared.applicationState == .active, toplam > 20_000_000, l.contains(where: { $0.state == "active" }) {
            istendi = true
            let r = BGContinuedProcessingTaskRequest(identifier: k, title: baslik(l), subtitle: l[0].name)
            r.strategy = .queue
            try? BGTaskScheduler.shared.submit(r)
        }
    }
}
