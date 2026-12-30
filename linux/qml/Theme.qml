pragma Singleton
import QtQuick

QtObject {
    readonly property string mode: backend.theme
    readonly property bool dark: mode === "dark" || mode === "black" || (mode === "system" && Qt.styleHints.colorScheme === Qt.ColorScheme.Dark)
    readonly property bool black: mode === "black"
    readonly property color bg: black ? "#000000" : dark ? "#0d101b" : "#f4f5fa"
    readonly property color side: black ? "#000000" : dark ? "#0a0c15" : "#ebedf5"
    readonly property color card: black ? "#0c0d12" : dark ? "#161a29" : "#ffffff"
    readonly property color raised: black ? "#17181f" : dark ? "#20253a" : "#eef0f8"
    readonly property color line: dark ? "#14ffffff" : "#12101840"
    readonly property color text: dark ? "#f1f3fb" : "#141829"
    readonly property color dim: dark ? "#99a1bb" : "#5d657e"
    readonly property color blue: dark ? "#5b8cff" : "#2f62f0"
    readonly property color violet: dark ? "#a57bff" : "#7a3ff0"
    readonly property color ok: dark ? "#3ddca6" : "#0a8f63"
    readonly property color warn: dark ? "#ffc15e" : "#9a5b00"
    readonly property color bad: dark ? "#ff7386" : "#c92742"
    readonly property int radius: 18
    function a(c, o) { return Qt.rgba(c.r, c.g, c.b, o) }
    function size(n) {
        const u = ["B", "KB", "MB", "GB", "TB"]; let i = 0
        while (n >= 1000 && i < 4) { n /= 1000; i++ }
        return Number(n).toLocaleString(Qt.locale(), "f", i > 1 && n < 100 ? 1 : 0) + " " + u[i]
    }
    function eta(s) {
        if (s < 0 || !isFinite(s)) return "hesaplanıyor"
        if (s < 60) return Math.max(1, Math.round(s)) + " sn"
        if (s < 3600) return Math.floor(s / 60) + " dk " + Math.round(s % 60) + " sn"
        return Math.floor(s / 3600) + " sa " + Math.round(s % 3600 / 60) + " dk"
    }
    function ago(t) {
        const d = Date.now() / 1000 - t
        if (d < 60) return "az önce"
        if (d < 3600) return Math.floor(d / 60) + " dk önce"
        if (d < 86400) return Math.floor(d / 3600) + " sa önce"
        return new Date(t * 1000).toLocaleDateString(Qt.locale(), Locale.ShortFormat)
    }
    function osName(o) { return ({ ios: "iPhone", android: "Android", linux: "Linux" })[o] || "Cihaz" }
    function osIcon(o) { return o === "linux" ? "computer-laptop-symbolic" : "smartphone-symbolic" }
}
