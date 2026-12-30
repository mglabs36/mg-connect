import SwiftUI
import UIKit
import UniformTypeIdentifiers

/// Paylaş menüsündeki MG Connect. Dosyaları ortak alana bırakır, cihaz seçimi ve gönderme ana uygulamada yapılır:
/// iOS uzantıya büyük aktarım için yeterli bellek ve süre vermez.
@objc(PaylasEkrani) final class PaylasEkrani: UIViewController {
    private let yazi = UILabel(), dugme = UIButton(configuration: .borderedProminent()), donen = UIActivityIndicatorView(style: .medium)

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground
        yazi.numberOfLines = 0; yazi.textAlignment = .center; yazi.font = .preferredFont(forTextStyle: .headline); yazi.text = "Hazırlanıyor…"
        dugme.setTitle("MG Connect'i aç", for: .normal); dugme.isHidden = true; dugme.addAction(UIAction { [weak self] _ in self?.uygulamayiAc() }, for: .touchUpInside)
        let k = UIButton(configuration: .plain()); k.setTitle("Kapat", for: .normal); k.addAction(UIAction { [weak self] _ in self?.extensionContext?.completeRequest(returningItems: nil) }, for: .touchUpInside)
        let y = UIStackView(arrangedSubviews: [donen, yazi, dugme, k]); y.axis = .vertical; y.spacing = 18; y.alignment = .center; y.translatesAutoresizingMaskIntoConstraints = false; view.addSubview(y); donen.startAnimating()
        NSLayoutConstraint.activate([y.centerYAnchor.constraint(equalTo: view.centerYAnchor), y.leadingAnchor.constraint(equalTo: view.leadingAnchor, constant: 28), y.trailingAnchor.constraint(equalTo: view.trailingAnchor, constant: -28)])
        Task { await topla() }
    }

    private func bitir(_ m: String, _ hazir: Bool) { donen.stopAnimating(); donen.isHidden = true; yazi.text = m; dugme.isHidden = !hazir }

    private func topla() async {
        guard let g = (Bundle.main.object(forInfoDictionaryKey: "MGCGroup") as? String).flatMap({ FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: $0) }) else {
            bitir("Paylaş menüsü için App Groups izni gerekli. Bu izin imzada yok. Dosyayı MG Connect'in içinden gönderebilirsin.", false); return
        }
        let fm = FileManager.default, kok = g.appendingPathComponent("Paylas/\(Int(Date().timeIntervalSince1970))-\(UUID().uuidString.prefix(6))"), dk = kok.appendingPathComponent("dosya")
        try? fm.createDirectory(at: dk, withIntermediateDirectories: true)
        var n = 0, metin: [String] = []
        for p in (extensionContext?.inputItems as? [NSExtensionItem] ?? []).flatMap({ $0.attachments ?? [] }) {
            if p.hasItemConformingToTypeIdentifier(UTType.url.identifier), !p.hasItemConformingToTypeIdentifier(UTType.fileURL.identifier), let u = try? await p.loadItem(forTypeIdentifier: UTType.url.identifier) as? URL { metin.append(u.absoluteString) }
            else if p.hasItemConformingToTypeIdentifier(UTType.plainText.identifier), !p.hasItemConformingToTypeIdentifier(UTType.fileURL.identifier), let t = try? await p.loadItem(forTypeIdentifier: UTType.plainText.identifier) as? String { metin.append(t) }
            else if await kopyala(p, dk) { n += 1 }
        }
        if n == 0, metin.isEmpty { try? fm.removeItem(at: kok); bitir("Bu içerik okunamadı.", false); return }
        if !metin.isEmpty { try? metin.joined(separator: "\n").write(to: kok.appendingPathComponent("metin"), atomically: true, encoding: .utf8) }
        fm.createFile(atPath: kok.appendingPathComponent("hazir").path, contents: nil)
        bitir(n > 0 ? "\(n) dosya hazır. MG Connect'te cihazı seç." : "Metin hazır. MG Connect'te cihazı seç.", true)
        uygulamayiAc()
    }

    /// Dosya belleğe alınmadan kopyalanır
    private func kopyala(_ p: NSItemProvider, _ k: URL) async -> Bool {
        guard let tur = p.registeredTypeIdentifiers.first(where: { UTType($0)?.conforms(to: .data) == true || UTType($0)?.conforms(to: .fileURL) == true }) ?? p.registeredTypeIdentifiers.first else { return false }
        return await withCheckedContinuation { c in
            p.loadFileRepresentation(forTypeIdentifier: tur) { u, _ in
                guard let u else { c.resume(returning: false); return }
                let ad = u.lastPathComponent as NSString; var h = k.appendingPathComponent(ad as String), i = 1
                while FileManager.default.fileExists(atPath: h.path) { h = k.appendingPathComponent("\(ad.deletingPathExtension) (\(i)).\(ad.pathExtension)"); i += 1 }
                c.resume(returning: (try? FileManager.default.copyItem(at: u, to: h)) != nil)
            }
        }
    }

    /// Uzantının ana uygulamayı açması iOS sürümüne göre engellenebilir. Açılmazsa dosyalar bekler, uygulama açılınca sorulur.
    private func uygulamayiAc() {
        let u = URL(string: "mgconnect://paylas")!; var r: UIResponder? = self
        while let x = r { if let a = x as? UIApplication { a.open(u) { ok in if ok { self.extensionContext?.completeRequest(returningItems: nil) } }; return }; r = x.next }
        yazi.text = "Hazır. MG Connect'i açınca cihazı seçebilirsin."; dugme.isHidden = true
    }
}
