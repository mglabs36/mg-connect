import Foundation

struct Kendim: Decodable, Equatable { var id = "", name = "", port = 0, addrs: [String] = [], version = "" }
struct Ayar: Decodable, Equatable { var name = "" }
struct Kural: Codable, Equatable { var auto = false, maxMB = 0, exts: [String] = [] }
struct Bilgi: Decodable, Equatable { var battery: Int?, charging: Bool?, free: Double?, total: Double?, system: String? }
struct Esitleme: Decodable, Equatable { var last = 0, pending = 0, busy = false, err: String? }
struct Cihaz: Decodable, Identifiable, Equatable {
    var id = "", name = "", os = "", model = "", paired = false, connected = false, addr = "", rtt = 0.0
    var caps: [String] = [], perms: [String: Bool] = [:], granted: [String: Bool] = [:], rules = Kural(), lastSeen = 0, pairedAt = 0
    var info: Bilgi?, sync: Esitleme?
    // Aynı cihaz eşleşince bir listeden diğerine geçer. Kimlikler ayrı olmazsa SwiftUI eski kartı ekranda bırakır.
    var eslesenNo: String { "e" + id }
    var yakinNo: String { "y" + id }
    func izinli(_ p: String) -> Bool { granted[p] == true }
    func yapar(_ c: String) -> Bool { caps.contains(c) }
}
struct Aktarim: Decodable, Identifiable, Equatable {
    var id = "", device = "", peer = "", dir = "", kind = "", state = "", err: String?, name = "", count = 0, doneCount = 0, total = 0, done = 0, speed = 0.0, eta = -1.0
    var suruyor: Bool { ["active", "queued", "waiting", "paused", "offered"].contains(state) }
    var oran: Double { total > 0 ? Double(done) / Double(total) : state == "done" ? 1 : 0 }
}
struct Gecmis: Decodable, Identifiable, Equatable {
    var id = "", name = "", peer = "", dir = "", state = "", err: String?, count = 0, total = 0, finished = 0, path: String?
}
struct Soru: Decodable, Identifiable, Equatable {
    var id = "", kind = "", name = "", os = "", code: String?, waiting: Bool?, text: String?, files: [String]?, count: Int?, total: Int?, conflicts: [String]?
}
struct Kayit: Decodable, Equatable { var time = 0, name = "", kind = "", text: String? }
struct Durum: Decodable, Equatable {
    var `self` = Kendim(), settings = Ayar(), devices: [Cihaz] = [], transfers: [Aktarim] = [], history: [Gecmis] = [], prompts: [Soru] = [], log: [Kayit] = []
    var eslesen: [Cihaz] { devices.filter(\.paired) }
    var yakin: [Cihaz] { devices.filter { !$0.paired } }
}
struct Oynatici: Decodable, Equatable { var id = "", name = "", title = "", artist = "", playing = false }
struct Oynaticilar: Decodable { var players: [Oynatici] }
struct Ses: Decodable, Equatable { var level = 0.0, muted = false }
struct Komut: Decodable, Identifiable, Equatable { var id = "", name = "", confirm = false }
struct Hiz: Decodable, Equatable { var up = 0.0, down = 0.0, rtt = 0.0 }

func boyut(_ n: some BinaryInteger) -> String { boyut(Double(n)) }
func boyut(_ n: Double) -> String {
    var v = n, i = 0
    let u = ["B", "KB", "MB", "GB", "TB"]
    while v >= 1000, i < 4 { v /= 1000; i += 1 }
    return v.formatted(.number.precision(.fractionLength(i > 1 && v < 100 ? 1 : 0))) + " " + u[i]
}
func kalan(_ s: Double) -> String {
    guard s >= 0, s.isFinite else { return "hesaplanıyor" }
    if s < 60 { return "\(max(1, Int(s))) sn" }
    if s < 3600 { return "\(Int(s) / 60) dk \(Int(s) % 60) sn" }
    return "\(Int(s) / 3600) sa \(Int(s) % 3600 / 60) dk"
}
func once(_ t: Int) -> String {
    let d = Int(Date().timeIntervalSince1970) - t
    if d < 60 { return "az önce" }
    if d < 3600 { return "\(d / 60) dk önce" }
    if d < 86400 { return "\(d / 3600) sa önce" }
    return Date(timeIntervalSince1970: TimeInterval(t)).formatted(date: .numeric, time: .omitted)
}
