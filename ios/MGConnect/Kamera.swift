import AVFoundation
import CoreImage
import SwiftUI

/// Hem QR okuyucunun hem canlı kameranın kullandığı oturum
final class KameraOturumu: NSObject, AVCaptureMetadataOutputObjectsDelegate, AVCaptureVideoDataOutputSampleBufferDelegate {
    let oturum = AVCaptureSession()
    var kod: ((String) -> Void)?
    var akis: String? // değer verilince kareler çekirdeğe gider
    private let kuyruk = DispatchQueue(label: "kamera"), ci = CIContext(options: [.cacheIntermediates: false])
    private var son = CMTime.zero, on = false, yon: AVCaptureDevice.RotationCoordinator?

    static func izin() async -> Bool { await AVCaptureDevice.requestAccess(for: .video) }

    func ac(qr: Bool, onKamera: Bool = false) {
        kuyruk.async { [self] in
            on = onKamera
            oturum.beginConfiguration(); oturum.inputs.forEach(oturum.removeInput); oturum.outputs.forEach(oturum.removeOutput)
            defer { oturum.commitConfiguration(); if !oturum.isRunning { kuyruk.async { self.oturum.startRunning() } } }
            guard let k = AVCaptureDevice.default(.builtInWideAngleCamera, for: .video, position: onKamera ? .front : .back), let g = try? AVCaptureDeviceInput(device: k), oturum.canAddInput(g) else { return }
            oturum.sessionPreset = .hd1280x720; oturum.addInput(g); yon = AVCaptureDevice.RotationCoordinator(device: k, previewLayer: nil)
            if qr {
                let m = AVCaptureMetadataOutput(); guard oturum.canAddOutput(m) else { return }
                oturum.addOutput(m); m.setMetadataObjectsDelegate(self, queue: .main); if m.availableMetadataObjectTypes.contains(.qr) { m.metadataObjectTypes = [.qr] }
            } else {
                let v = AVCaptureVideoDataOutput(); v.alwaysDiscardsLateVideoFrames = true; v.setSampleBufferDelegate(self, queue: kuyruk); if oturum.canAddOutput(v) { oturum.addOutput(v) }
            }
        }
    }
    func kapat() { kuyruk.async { self.akis = nil; self.oturum.stopRunning() } }
    func akisVer(_ s: String) { kuyruk.async { self.akis = s } }

    func metadataOutput(_ o: AVCaptureMetadataOutput, didOutput l: [AVMetadataObject], from c: AVCaptureConnection) {
        guard let m = (l.first as? AVMetadataMachineReadableCodeObject)?.stringValue, m.hasPrefix("mgconnect://"), let k = kod else { return }
        kod = nil; UINotificationFeedbackGenerator().notificationOccurred(.success); k(m)
    }
    func captureOutput(_ o: AVCaptureOutput, didOutput s: CMSampleBuffer, from c: AVCaptureConnection) {
        guard let akis, let p = CMSampleBufferGetImageBuffer(s) else { return }
        let t = CMSampleBufferGetPresentationTimeStamp(s); guard (t - son).seconds > 0.045 || t < son else { return }; son = t // en çok 22 kare/sn
        if let a = yon?.videoRotationAngleForHorizonLevelCapture, c.videoRotationAngle != a, c.isVideoRotationAngleSupported(a) { c.videoRotationAngle = a; return }
        guard let j = ci.jpegRepresentation(of: CIImage(cvPixelBuffer: p), colorSpace: CGColorSpaceCreateDeviceRGB(), options: [CIImageRepresentationOption(rawValue: kCGImageDestinationLossyCompressionQuality as String): 0.6]) else { return }
        var ad = akis.utf8CString.map { $0 }
        j.withUnsafeBytes { b in _ = MGCSendFrame(&ad, UnsafeMutableRawPointer(mutating: b.baseAddress), Int32(j.count)) }
    }
}

struct OnIzleme: UIViewRepresentable {
    let o: AVCaptureSession
    final class V: UIView { override class var layerClass: AnyClass { AVCaptureVideoPreviewLayer.self }
        override func layoutSubviews() { super.layoutSubviews(); guard let c = (layer as? AVCaptureVideoPreviewLayer)?.connection else { return }
            let a: CGFloat = switch window?.windowScene?.interfaceOrientation { case .landscapeRight: 0; case .landscapeLeft: 180; default: 90 }
            if c.isVideoRotationAngleSupported(a) { c.videoRotationAngle = a } } }
    func makeUIView(context: Context) -> V { let v = V(); let l = v.layer as! AVCaptureVideoPreviewLayer; l.session = o; l.videoGravity = .resizeAspectFill; return v }
    func updateUIView(_ v: V, context: Context) { v.setNeedsLayout() }
}

struct Okuyucu: View {
    let bulundu: (String) -> Void, kapat: () -> Void
    @State private var k = KameraOturumu()
    @State private var izin: Bool?
    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()
            if izin == true { OnIzleme(o: k.oturum).ignoresSafeArea(); RoundedRectangle(cornerRadius: 32, style: .continuous).strokeBorder(.white.opacity(0.9), lineWidth: 3).frame(width: 260, height: 260) }
            VStack(spacing: 16) {
                Spacer()
                Text(izin == false ? "Kod okutmak için iPhone Ayarları'ndan kamera iznini aç." : "Bilgisayardaki MG Connect'te görünen QR kodunu çerçeveye al.").multilineTextAlignment(.center).foregroundStyle(.white).padding(16).background(.black.opacity(0.55), in: .rect(cornerRadius: 18))
                if izin == false { Button("Ayarları aç") { UIApplication.shared.open(URL(string: UIApplication.openSettingsURLString)!) }.buttonStyle(AnaDugme()) }
                Button("Kapat", action: kapat).buttonStyle(YanDugme())
            }.padding(24)
        }
        .task { izin = await KameraOturumu.izin(); if izin == true { k.kod = bulundu; k.ac(qr: true) } }.onDisappear { k.kapat() }
    }
}

struct KameraEkrani: View {
    @Environment(Cekirdek.self) private var c
    @Environment(\.dismiss) private var kapat
    let d: Cihaz
    @State private var k = KameraOturumu()
    @State private var akis = ""
    @State private var on = false
    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()
            OnIzleme(o: k.oturum).ignoresSafeArea()
            VStack {
                Text(akis.isEmpty ? "Bağlanıyor…" : "\(d.name) üzerinde gösteriliyor").font(.subheadline.weight(.medium)).foregroundStyle(.white).padding(.horizontal, 16).padding(.vertical, 10).background(.black.opacity(0.6), in: .capsule)
                Spacer()
                HStack(spacing: 12) { Button("Kamerayı çevir") { on.toggle(); k.ac(qr: false, onKamera: on) }.buttonStyle(YanDugme()); Button("Durdur") { kapat() }.buttonStyle(YanDugme(renk: .kotu)) }
            }.padding(24)
        }
        .task {
            guard await KameraOturumu.izin() else { c.haber = "Kamera izni verilmedi"; kapat(); return }
            do { let s: String = try await c.cagir("stream.open", ["device": d.id]); akis = s; c.akisAcik = s; UIApplication.shared.isIdleTimerDisabled = true; k.ac(qr: false); k.akisVer(s) } catch { c.haber = error.localizedDescription; kapat() }
        }
        .onChange(of: c.bitenAkis) { _, s in if s == akis, !s.isEmpty { kapat() } }
        .onDisappear { k.kapat(); c.akisAcik = ""; UIApplication.shared.isIdleTimerDisabled = false; if !akis.isEmpty { c.yolla("stream.close", ["id": akis], sessiz: true) } }
    }
}
