package com.mgconnect.app.core

import android.app.Application
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.net.wifi.WifiManager
import android.os.BatteryManager
import android.os.Build
import android.os.PowerManager
import android.os.StatFs
import android.provider.Settings as Sys
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonObjectBuilder
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.decodeFromJsonElement
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject
import java.io.File
import java.net.Inet4Address
import java.net.NetworkInterface
import java.util.concurrent.Executors
import kotlin.concurrent.thread

class CoreError(message: String) : Exception(message)

val json = Json { ignoreUnknownKeys = true; coerceInputValues = true }
fun JsonObject.str(k: String) = (this[k] as? JsonPrimitive)?.contentOrNull ?: ""

/** Çekirdeğin Kotlin yüzü. Uygulama açık olduğu sürece tek örnektir. */
object Core {
    val state = MutableStateFlow(State())
    val error = MutableStateFlow<String?>(null)
    val toasts = MutableSharedFlow<String>(extraBufferCapacity = 8)
    val events = MutableSharedFlow<JsonObject>(extraBufferCapacity = 64)
    val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    // Çağrılar ağ beklerken bloklayabilir, bu yüzden kendi havuzunda çalışır
    private val io = Executors.newCachedThreadPool().asCoroutineDispatcher()
    private lateinit var app: Application
    private var nsd: Nsd? = null
    private var multicast: WifiManager.MulticastLock? = null
    private var wake: PowerManager.WakeLock? = null
    private var netJob: Job? = null
    lateinit var inbox: Inbox private set
    @Volatile var syncDir: File? = null; private set
    @Volatile private var visible = false

    fun start(a: Application) {
        app = a
        inbox = Inbox(a)
        syncDir = inbox.syncDir()
        val cfg = buildJsonObject {
            put("dataDir", File(a.noBackupFilesDir, "mgc").path)
            put("downloadDir", inbox.target().path); put("syncDir", syncDir!!.path)
            put("name", Sys.Global.getString(a.contentResolver, Sys.Global.DEVICE_NAME) ?: Build.MODEL)
            put("quiet", true) // ekran açılınca visible(true) gelir
            put("os", "android"); put("model", "${Build.MANUFACTURER} ${Build.MODEL}")
            put("caps", JsonArray(listOf("info", "files", "text", "clipboard", "notif.send", "camera.send", "sync").map { JsonPrimitive(it) }))
        }
        val r = json.parseToJsonElement(String(Native.start(cfg.toString().toByteArray()))).jsonObject
        if (r["ok"]?.jsonPrimitive?.booleanOrNull != true) { error.value = r.str("e"); return }
        thread(name = "mgc-olay", isDaemon = true) {
            while (true) {
                val b = Native.nextEvent(60_000)
                if (b.isEmpty()) continue
                runCatching {
                    val o = json.parseToJsonElement(String(b)).jsonObject
                    if (o.str("type") == "state") { val s = json.decodeFromJsonElement<State>(o["state"]!!); scope.launch { onState(s) } } else scope.launch { onEvent(o) }
                }
            }
        }
        watchNetwork()
        scope.launch {
            val s = json.decodeFromJsonElement<State>(call("state"))
            onState(s)
            nsd = Nsd(a, s.self.id, s.self.port).also { it.search = visible; it.start(s.self.name) }
        }
    }

    /**
     * Uygulama ekrandan gidince çekirdek seyrek yoklar ve yeni cihaz aranmaz. Eşleşmiş cihazlar telefona adresinden ulaştığı için bağlantı sürer.
     * Yayın kilidi açık kalırsa telefon ağdaki bütün yayınlar için uyanır.
     */
    fun visible(on: Boolean) {
        visible = on
        post("ui", true) { put("on", visible) }
        multicast?.let { runCatching { if (on) it.acquire() else it.release() } }
        nsd?.let { if (it.search != on) { it.search = on; it.restart() } }
    }

    private fun onState(s: State) {
        val old = state.value
        state.value = s
        if (old.self.name.isNotEmpty() && old.self.name != s.self.name) nsd?.start(s.self.name)
        // Aktarım sürerken telefon uykuya dalıp bağlantıyı koparmasın
        val busy = s.transfers.any { it.state == "active" }
        if (busy && wake == null) {
            wake = app.getSystemService(PowerManager::class.java).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "mgconnect:aktarim").apply { acquire(4 * 3600_000L) }
        } else if (!busy) {
            wake?.let { if (it.isHeld) it.release() }
            wake = null
        }
    }

    private fun onEvent(o: JsonObject) {
        when (o.str("type")) {
            "host" -> scope.launch { host(o) }
            "file" -> scope.launch(Dispatchers.IO) { inbox.take(o) }
            "pair.failed", "unpaired" -> toasts.tryEmit("${o.str("name")}: ${o.str("text")}")
            "paired" -> toasts.tryEmit("${o.str("name")} eşleşti")
            "error" -> toasts.tryEmit(o.str("text"))
            "transfer.end" -> if (o.str("kind") == "sync") { if (o.str("dir") == "in" && o.str("state") == "done") scope.launch(Dispatchers.IO) { runCatching { syncDir?.let(inbox::scanSync) } } } else when (o.str("state")) {
                "done" -> toasts.tryEmit(if (o.str("dir") == "in") "${o.str("name")} alındı" else "${o.str("name")} gönderildi")
                "rejected" -> if (o.str("dir") == "out") toasts.tryEmit("${o.str("peer")} dosyayı kabul etmedi")
                "failed" -> toasts.tryEmit("${o.str("name")}: ${o.str("err")}")
            }
        }
        events.tryEmit(o)
        Notices.on(app, o)
    }

    /** Klasör ya da depolama izni değişince çağrılır. */
    fun folderChanged() { scope.launch { val (p, s) = withContext(Dispatchers.IO) { inbox.target().path to inbox.syncDir() }; syncDir = s; post("settings") { putJsonObject("set") { put("downloadDir", p); put("syncDir", s.path) } } } }

    /** Başarısızsa CoreError atar. */
    suspend fun call(m: String, f: JsonObjectBuilder.() -> Unit = {}): JsonElement = withContext(io) {
        val r = json.parseToJsonElement(String(Native.call(buildJsonObject { put("m", m); f() }.toString().toByteArray()))).jsonObject
        if (r["ok"]?.jsonPrimitive?.booleanOrNull != true) throw CoreError(r.str("e").replaceFirstChar { it.uppercase() })
        r["r"] ?: JsonObject(emptyMap())
    }

    /** Yanıtı beklenmeyen çağrı. Hata kullanıcıya kısa mesajla gösterilir. */
    fun post(m: String, quiet: Boolean = false, f: JsonObjectBuilder.() -> Unit = {}) {
        scope.launch { try { call(m, f) } catch (e: CoreError) { if (!quiet) toasts.tryEmit(e.message ?: "") } }
    }

    suspend fun remote(dev: String, method: String, p: JsonObjectBuilder.() -> Unit = {}) = call("remote") { put("device", dev); put("method", method); putJsonObject("params", p) }

    fun answer(id: String, ok: Boolean) = post("prompt.answer") { putJsonObject("answer") { put("id", id); put("ok", ok) } }

    private suspend fun host(o: JsonObject) {
        val res = if (o.str("method") == "info.get") withContext(Dispatchers.IO) {
            val b = app.getSystemService(BatteryManager::class.java)
            val s = StatFs(android.os.Environment.getDataDirectory().path)
            buildJsonObject {
                put("battery", b.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)); put("charging", b.isCharging)
                put("free", s.availableBytes); put("total", s.totalBytes); put("system", "Android ${Build.VERSION.RELEASE}")
            }
        } else null
        post("host.reply", quiet = true) { put("id", o.str("req")); if (res != null) put("result", res) else put("error", "Telefon bu işlemi desteklemiyor") }
    }

    private fun watchNetwork() {
        val cm = app.getSystemService(ConnectivityManager::class.java)
        // Yayın paketlerini almak için gerekli
        multicast = app.getSystemService(WifiManager::class.java)?.createMulticastLock("mgconnect")?.apply { setReferenceCounted(false); if (visible) runCatching { acquire() } }
        cm.registerNetworkCallback(NetworkRequest.Builder().addTransportType(NetworkCapabilities.TRANSPORT_WIFI).addTransportType(NetworkCapabilities.TRANSPORT_ETHERNET).build(),
            object : ConnectivityManager.NetworkCallback() {
                override fun onLinkPropertiesChanged(n: Network, l: LinkProperties) = netChanged()
                override fun onLost(n: Network) = netChanged()
            })
        netChanged()
    }

    /** Android 11+ ağ arayüzlerini Go'ya göstermez, adresleri buradan bildiririz. */
    fun netChanged() {
        scope.launch {
            netJob?.cancel()
            netJob = launch {
                delay(600)
                val l = withContext(Dispatchers.IO) {
                    runCatching {
                        val skip = listOf("rmnet", "dummy", "ccmni", "tun", "p2p")
                        NetworkInterface.getNetworkInterfaces().toList().filter { i -> i.isUp && !i.isLoopback && !i.isPointToPoint && skip.none { i.name.startsWith(it) } }
                            .flatMap { it.interfaceAddresses }.filter { it.address is Inet4Address }.map { (it.address.hostAddress ?: "") to (it.broadcast?.hostAddress ?: "") }
                    }.getOrDefault(emptyList())
                }
                post("net.changed", quiet = true) { put("addrs", buildJsonArray { l.forEach { (a, b) -> add(buildJsonObject { put("ip", a); put("bcast", b) }) } }) }
                nsd?.restart()
            }
        }
    }
}
