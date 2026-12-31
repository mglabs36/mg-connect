import XCTest

/// Uygulamayı simülatörde, Mac'te çalışan mgc-cli "bilgisayarına" karşı uçtan uca dener (ios/dene.sh başlatır).
final class Sinama: XCTestCase {
    let app = XCUIApplication()
    private func cek(_ ad: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "/tmp/mgc-goruntu/ios-\(ad).png")) }
    private func bekle(_ e: XCUIElement, _ s: TimeInterval = 20, _ m: String = "") { if !e.waitForExistence(timeout: s) { cek("hata"); print("AGAC " + app.debugDescription.prefix(6000)); XCTFail("yok: \(m) \(e)") } }

    func testUctanUca() throws {
        continueAfterFailure = false
        app.launch()
        let sb = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        for t in ["İzin Ver", "Allow", "OK"] where sb.buttons[t].waitForExistence(timeout: 2) { sb.buttons[t].tap() }
        bekle(app.staticTexts["MG Connect"].firstMatch); cek("bos")
        app.buttons["IP ile ekle"].tap()
        let f = app.textFields["adres"]; bekle(f); f.tap(); f.typeText("127.0.0.1:47812")
        app.buttons["Bağlan"].firstMatch.tap()
        let onay = app.buttons["Kod aynı, eşleştir"]; bekle(onay, 30); cek("eslesme"); onay.tap()
        let izin = sb.buttons["İzin Ver"].firstMatch; if izin.waitForExistence(timeout: 12) { izin.tap() }
        let kart = app.descendants(matching: .any).matching(identifier: "cihaz").firstMatch; bekle(kart, 30)
        sleep(4); cek("ana"); kart.tap()
        bekle(app.buttons["Kumanda"]); cek("paylas")
        app.buttons["Kumanda"].tap(); bekle(app.staticTexts["Deneme Parçası"], 15); cek("kumanda")
        app.buttons["Ekran"].tap(); app.buttons["Ekran görüntüsü al"].tap(); sleep(3); cek("ekran")
        app.buttons["Bilgi"].tap(); bekle(app.staticTexts["Fedora Linux 45 (KDE Plasma)"], 15); app.buttons["Testi başlat"].tap(); bekle(app.buttons["Yeniden ölç"], 25); cek("bilgi")
        // Bilgisayar dosya gönderir (dene.sh bu dosyayı görünce başlatır)
        FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/gonder", contents: nil)
        let kabul = app.buttons["Kabul et"]; bekle(kabul, 30); cek("dosya"); kabul.tap(); sleep(4)
        // Uygulama 75 saniye arka planda kaldıktan sonra yeni dosya gelir, bildirimden kabul edilir
        XCUIDevice.shared.press(.home); sleep(3); cek("ev"); print("DURUM ev: \(app.state.rawValue)")
        if !sb.icons["MG Connect"].firstMatch.isHittable { sb.activate(); sleep(2); cek("ev2"); print("DURUM ev2: \(app.state.rawValue)") }
        sleep(75); print("DURUM 75 sn: \(app.state.rawValue)"); cek("ev75")
        FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/gonder2", contents: nil)
        let b = sb.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'dosya gönderiyor'")).firstMatch
        bekle(b, 25, "bildirim"); cek("bildirim"); b.press(forDuration: 1.5)
        let evet = sb.buttons["Kabul et"].firstMatch; bekle(evet, 10, "bildirim düğmesi"); evet.tap(); sleep(8); print("DURUM kabulden sonra: \(app.state.rawValue)"); cek("arka")
        FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/arkada-bitti", contents: nil); sleep(3)
        app.activate(); sleep(2)
        let gonder = app.buttons["Dosya ya da klasör gönder"]; app.buttons["Paylaş"].firstMatch.tap(); bekle(gonder)
        // 1. Gönder, hemen çık; bilgisayar 40 saniye sonra kabul eder. 2. Gönderme sürerken çık.
        for (no, bekleme) in [("1", 1), ("2", 6)] {
            try "/tmp/Giden \(no).mov".write(toFile: "/tmp/mgc-goruntu/gonderilecek", atomically: true, encoding: .utf8)
            FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/deneme\(no)", contents: nil)
            gonder.tap(); sleep(UInt32(bekleme)); if no == "2" { cek("gonderiyor") }
            let bas = Date(); var basim = 0
            repeat { XCUIDevice.shared.press(.home); basim += 1 } while !app.wait(for: .runningBackground, timeout: 6) && basim < 4
            cek("cikis\(no)"); print("DURUM gönderme \(no) çıkış: \(app.state.rawValue), basım \(basim)")
            while !FileManager.default.fileExists(atPath: "/tmp/mgc-goruntu/alindi\(no)"), Date().timeIntervalSince(bas) < 240 { sleep(2) }
            print("DURUM gönderme \(no): \(Int(Date().timeIntervalSince(bas))) sn arkada, durum \(app.state.rawValue)")
            XCTAssert(FileManager.default.fileExists(atPath: "/tmp/mgc-goruntu/alindi\(no)"), "arka planda gönderme \(no) bitmedi"); XCTAssertEqual(app.state.rawValue, 3)
            sleep(2); cek("gonderildi\(no)"); FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/one\(no)", contents: nil); app.activate(); sleep(3)
        }
        // Klasör eşitleme: bu iPhone'da açılır, bilgisayar.py diğer yanı açar ve iki yöne dosya koyar
        app.buttons["İzinler"].firstMatch.tap(); let es = app.switches.matching(NSPredicate(format: "label BEGINSWITH 'Klasör eşitleme'")).firstMatch; bekle(es); if !es.isHittable { app.swipeUp() }
        es.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap(); sleep(1); XCTAssertEqual(es.value as? String, "1")
        FileManager.default.createFile(atPath: "/tmp/mgc-goruntu/esitle", contents: nil)
        let son = Date(); while !FileManager.default.fileExists(atPath: "/tmp/mgc-goruntu/esitlendi"), Date().timeIntervalSince(son) < 60 { sleep(1) }
        app.buttons["Paylaş"].firstMatch.tap(); sleep(1); cek("esitleme"); XCTAssert(FileManager.default.fileExists(atPath: "/tmp/mgc-goruntu/esitlendi"), "klasör eşitlenmedi")
        app.navigationBars.buttons.firstMatch.tap(); app.tabBars.buttons["Aktarımlar"].tap(); sleep(1); cek("aktarimlar")
        app.tabBars.buttons["Ayarlar"].tap(); sleep(1); cek("ayarlar"); XCTAssertEqual(app.staticTexts["surum"].firstMatch.label, "MG Connect 7.8.9")
        app.buttons["Siyah"].tap(); app.tabBars.buttons["Cihazlar"].tap(); sleep(1); cek("siyah")
        app.tabBars.buttons["Ayarlar"].tap(); app.buttons["Açık"].tap(); app.tabBars.buttons["Cihazlar"].tap(); sleep(1); cek("acik")
        app.buttons["Kodumu göster"].tap(); sleep(2); cek("kod")
    }
}
