import QtQuick
import QtQuick.Window

Window {
    width: 960; height: 600; minimumWidth: 320; minimumHeight: 240
    color: "#000000"
    title: backend.cameraName + " kamerası"
    visible: backend.cameraStream !== ""
    onClosing: backend.call({ m: "stream.close", id: backend.cameraStream })
    Image { anchors.fill: parent; fillMode: Image.PreserveAspectFit; cache: false; asynchronous: false; source: backend.cameraSeq ? "image://camera/" + backend.cameraSeq : "" }
    Text { anchors.centerIn: parent; visible: !backend.cameraSeq; text: "Görüntü bekleniyor…"; color: "#99a1bb"; font.pixelSize: 15 }
    Shortcut { sequences: ["F", "F11"]; onActivated: visibility = visibility === Window.FullScreen ? Window.Windowed : Window.FullScreen }
}
