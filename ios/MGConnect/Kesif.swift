import Foundation

/// Bonjour ile keşif. iOS, UDP yayınına izin vermediği için iPhone'un tek otomatik keşif yolu budur.
final class Kesif: NSObject, NetServiceDelegate, NetServiceBrowserDelegate {
    private static let tur = "_mgconnect._tcp."
    private let id: String, kapi: Int
    private var isim = "", yayin: NetService?, arayici: NetServiceBrowser?, bulunan: [String: NetService] = [:], kimlik: [String: String] = [:]
    init(id: String, kapi: Int) { self.id = id; self.kapi = kapi }

    func ad(_ n: String) { guard n != isim, !n.isEmpty else { return }; isim = n; yenile() }

    func yenile() {
        guard !isim.isEmpty else { return }
        yayin?.stop(); arayici?.stop(); bulunan = [:]
        let y = NetService(domain: "local.", type: Self.tur, name: "mgc-" + id.prefix(16), port: Int32(kapi))
        y.setTXTRecord(NetService.data(fromTXTRecord: ["id": Data(id.utf8), "name": Data(isim.utf8), "os": Data("ios".utf8)]))
        y.publish(options: []); yayin = y
        let a = NetServiceBrowser(); a.delegate = self; a.searchForServices(ofType: Self.tur, inDomain: "local."); arayici = a
    }

    func netServiceBrowser(_ b: NetServiceBrowser, didFind s: NetService, moreComing: Bool) {
        guard s.name != "mgc-" + id.prefix(16) else { return }
        bulunan[s.name] = s; s.delegate = self; s.resolve(withTimeout: 8)
    }
    func netServiceBrowser(_ b: NetServiceBrowser, didRemove s: NetService, moreComing: Bool) {
        bulunan[s.name] = nil
        if let k = kimlik.removeValue(forKey: s.name) { Task { @MainActor in Cekirdek.ortak.yolla("peer.lost", ["id": k], sessiz: true) } }
    }
    func netServiceDidResolveAddress(_ s: NetService) {
        guard let t = s.txtRecordData().map(NetService.dictionary(fromTXTRecord:)) else { return }
        func al(_ k: String) -> String { t[k].map { String(decoding: $0, as: UTF8.self) } ?? "" }
        guard let ip = s.addresses?.lazy.compactMap(Self.ipv4).first else { return }
        let p: [String: Any] = ["id": al("id"), "name": al("name"), "os": al("os"), "host": ip, "port": s.port]
        kimlik[s.name] = al("id")
        Task { @MainActor in Cekirdek.ortak.yolla("peer.found", p, sessiz: true) }
    }
    private static func ipv4(_ d: Data) -> String? {
        d.withUnsafeBytes { b in
            guard d.count >= MemoryLayout<sockaddr_in>.size, b.loadUnaligned(as: sockaddr.self).sa_family == sa_family_t(AF_INET) else { return nil }
            var a = b.loadUnaligned(as: sockaddr_in.self).sin_addr, m = [CChar](repeating: 0, count: Int(INET_ADDRSTRLEN))
            return inet_ntop(AF_INET, &a, &m, socklen_t(INET_ADDRSTRLEN)).map { String(cString: $0) }
        }
    }
}
