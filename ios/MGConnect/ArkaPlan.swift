import AVFoundation
import UIKit
import UserNotifications

/// Uygulama ekranda değilken bağlantıyı ayakta tutar. iOS arka plandaki uygulamayı birkaç saniyede uyutur ve bağlantılarını kapatır;
/// yalnızca ses çalan uygulama çalışmayı sürdürebilir. Bu yüzden arka plandayken duyulmayan boş bir ses döner, çalan müziği kesmez.
/// App Store bu yöntemi kabul etmez. Ad Hoc kurulumda sorun olmaz.
@MainActor final class ArkaPlan {
    static let ortak = ArkaPlan()
    static var istenen: Bool { get { UserDefaults.standard.object(forKey: "arkaplan") as? Bool ?? true } set { UserDefaults.standard.set(newValue, forKey: "arkaplan") } }
    private var calar: AVAudioPlayer?
    private var nobet: Timer?
    private var acik = false
    private var sonBagli = Date()
    /// Bağlı cihaz yokken telefonu bu kadar uyanık tutar
    private static let bosSure: TimeInterval = 30 * 60

    private init() {
        let n = NotificationCenter.default
        // Telefon görüşmesi sesi keser, bitince yeniden başlatılır
        n.addObserver(forName: AVAudioSession.interruptionNotification, object: nil, queue: .main) { _ in MainActor.assumeIsolated { ArkaPlan.ortak.canlandir() } }
        n.addObserver(forName: AVAudioSession.mediaServicesWereResetNotification, object: nil, queue: .main) { _ in MainActor.assumeIsolated { ArkaPlan.ortak.calar = nil; ArkaPlan.ortak.canlandir() } }
    }

    func basla() {
        guard Self.istenen, !acik else { return }
        acik = true; sonBagli = Date(); canlandir()
        nobet = Timer.scheduledTimer(withTimeInterval: 30, repeats: true) { _ in MainActor.assumeIsolated { ArkaPlan.ortak.yokla() } }
        nobet?.tolerance = 10
    }
    private func yokla() {
        let d = Cekirdek.ortak.durum
        if d.eslesen.contains(where: \.connected) || d.transfers.contains(where: { $0.state == "active" }) { sonBagli = Date() }
        // Ev dışında ya da bilgisayar kapalıyken boşuna pil harcanmaz, telefon uygulamayı uyutabilir
        if Date().timeIntervalSince(sonBagli) > Self.bosSure { dur() } else { canlandir() }
    }
    func dur() {
        guard acik else { return }
        acik = false; nobet?.invalidate(); nobet = nil; calar?.stop()
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }
    private func canlandir() {
        guard acik, calar?.isPlaying != true else { return }
        let s = AVAudioSession.sharedInstance()
        try? s.setCategory(.playback, options: .mixWithOthers); try? s.setActive(true)
        if calar == nil { calar = try? AVAudioPlayer(data: Self.sessizlik); calar?.numberOfLoops = -1 }
        calar?.play()
    }
    /// 10 saniyelik boş WAV: 8 kHz, tek kanal, 16 bit
    private static let sessizlik: Data = {
        let n = 160_000; var d = Data()
        func ekle<T: FixedWidthInteger>(_ v: T) { withUnsafeBytes(of: v.littleEndian) { d.append(contentsOf: $0) } }
        d.append(Data("RIFF".utf8)); ekle(UInt32(36 + n)); d.append(Data("WAVEfmt ".utf8)); ekle(UInt32(16)); ekle(UInt16(1)); ekle(UInt16(1)); ekle(UInt32(8000)); ekle(UInt32(16000)); ekle(UInt16(2)); ekle(UInt16(16))
        d.append(Data("data".utf8)); ekle(UInt32(n)); d.append(Data(count: n)); return d
    }()
}

/// Uygulama ekranda değilken gelen sorular ve sonuçlar bildirim olarak görünür
final class Bildirim: NSObject, UNUserNotificationCenterDelegate {
    static let ortak = Bildirim()
    private var m: UNUserNotificationCenter { .current() }

    func hazirla() {
        m.delegate = self
        m.setNotificationCategories([UNNotificationCategory(identifier: "dosya", actions: [UNNotificationAction(identifier: "evet", title: "Kabul et"), UNNotificationAction(identifier: "hayir", title: "Reddet", options: .destructive)], intentIdentifiers: [])])
    }
    func izinIste() { m.requestAuthorization(options: [.alert, .sound]) { _, _ in } }
    func goster(_ id: String, _ baslik: String, _ metin: String, dosyaSorusu: Bool = false) {
        let c = UNMutableNotificationContent(); c.title = baslik; c.body = metin; c.sound = .default; if dosyaSorusu { c.categoryIdentifier = "dosya" }
        m.add(UNNotificationRequest(identifier: id, content: c, trigger: nil))
    }
    func kaldir(_ id: String) { m.removeDeliveredNotifications(withIdentifiers: [id]); m.removePendingNotificationRequests(withIdentifiers: [id]) }

    func userNotificationCenter(_ c: UNUserNotificationCenter, didReceive r: UNNotificationResponse, withCompletionHandler bitti: @escaping () -> Void) {
        let id = r.notification.request.identifier, a = r.actionIdentifier
        DispatchQueue.main.async {
            // Aynı adda dosya varsa yenisi ayrı adla kaydedilir, üzerine yazılmaz
            if a == "evet" || a == "hayir" { MainActor.assumeIsolated { Cekirdek.ortak.yolla("prompt.answer", ["answer": ["id": id, "ok": a == "evet", "policy": "rename"] as [String: Any]]) } }
            bitti()
        }
    }
}
