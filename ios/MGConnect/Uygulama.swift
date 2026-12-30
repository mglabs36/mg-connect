import SwiftUI

@main struct Uygulama: App {
    @Environment(\.scenePhase) private var evre
    @AppStorage("tema") private var tema = "system"
    @State private var c = Cekirdek.ortak
    init() { Cekirdek.ortak.baslat() }
    var body: some Scene {
        WindowGroup {
            Kok().environment(c).environment(\.siyah, tema == "black").tint(.mavi)
                .preferredColorScheme(tema == "system" ? nil : tema == "light" ? .light : .dark)
        }
        .onChange(of: evre) { _, e in if e == .active { c.one() } else if e == .background { c.arkaya() } }
    }
}
