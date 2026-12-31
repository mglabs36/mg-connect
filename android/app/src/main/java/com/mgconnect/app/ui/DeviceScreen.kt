@file:OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)

package com.mgconnect.app.ui

import android.graphics.BitmapFactory
import android.util.Base64
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.NavigateBefore
import androidx.compose.material.icons.automirrored.rounded.NavigateNext
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.automirrored.rounded.VolumeOff
import androidx.compose.material.icons.automirrored.rounded.VolumeUp
import androidx.compose.material.icons.rounded.Bedtime
import androidx.compose.material.icons.rounded.ContentPaste
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PhotoLibrary
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.SkipNext
import androidx.compose.material.icons.rounded.SkipPrevious
import androidx.compose.material.icons.rounded.Sync
import androidx.compose.material.icons.rounded.TvOff
import androidx.compose.material.icons.rounded.Videocam
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.FilledTonalIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.PrimaryScrollableTabRow
import androidx.compose.material3.Slider
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.mgconnect.app.clip
import com.mgconnect.app.core.Command
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.CoreError
import com.mgconnect.app.core.Device
import com.mgconnect.app.core.Players
import com.mgconnect.app.core.Rules
import com.mgconnect.app.core.Speed
import com.mgconnect.app.core.State
import com.mgconnect.app.core.Volume
import com.mgconnect.app.core.json
import com.mgconnect.app.core.str
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObjectBuilder
import kotlinx.serialization.json.decodeFromJsonElement
import kotlinx.serialization.json.encodeToJsonElement
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject

@Composable
fun DeviceScreen(d: Device, st: State, p: PaddingValues, back: () -> Unit) {
    var tab by rememberSaveable { mutableStateOf("share") }
    var camera by remember { mutableStateOf(false) }
    val tabs = buildList {
        add("share" to "Paylaş")
        if (d.has("media") || d.has("volume")) add("remote" to "Kumanda")
        if (d.has("screen")) add("screen" to "Ekran")
        add("info" to "Bilgi"); add("perms" to "İzinler")
    }
    if (camera) { CameraScreen(d) { camera = false }; return }
    Column(Modifier.fillMaxSize().padding(top = p.calculateTopPadding())) {
        Row(Modifier.padding(start = 6.dp, end = 18.dp, top = 8.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(back) { Icon(Icons.AutoMirrored.Rounded.ArrowBack, "Geri") }
            OsBadge(d.os, d.connected, 44.dp)
            Column(Modifier.padding(start = 12.dp)) {
                Text(d.name, style = MaterialTheme.typography.titleLarge, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Row(verticalAlignment = Alignment.CenterVertically) { Pulse(d.connected); Dim(if (d.connected) " Bağlı" else " Çevrimdışı") }
            }
        }
        PrimaryScrollableTabRow(tabs.indexOfFirst { it.first == tab }.coerceAtLeast(0), containerColor = MaterialTheme.colorScheme.background, edgePadding = 12.dp) { tabs.forEach { (k, t) -> Tab(tab == k, { tab = k }, text = { Text(t) }) } }
        LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(18.dp, 18.dp, 18.dp, p.calculateBottomPadding() + 24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            when (tab) {
                "share" -> item { Share(d, st) { camera = true } }
                "remote" -> item { Remote(d) }
                "screen" -> item { Screen(d) }
                "info" -> item { InfoTab(d) }
                "perms" -> item { Perms(d, back) }
            }
        }
    }
}

@Composable
private fun Action(t: String, i: ImageVector, on: Boolean, m: Modifier = Modifier, f: () -> Unit) = FilledTonalButton(f, m.height(50.dp), enabled = on, shape = MaterialTheme.shapes.medium) { Icon(i, null, Modifier.size(20.dp)); Gap(8.dp); Text(t, maxLines = 1) }

@Composable
private fun Share(d: Device, st: State, camera: () -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    val c = LocalContext.current
    val files = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { sendUris(d.id, it) }
    val media = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia()) { sendUris(d.id, it) }
    var text by rememberSaveable { mutableStateOf("") }
    MainButton("Dosya gönder", Modifier.fillMaxWidth(), Icons.AutoMirrored.Rounded.Send, d.connected) { files.launch(arrayOf("*/*")) }
    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Action("Fotoğraf", Icons.Rounded.PhotoLibrary, d.connected, Modifier.weight(1f)) { media.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo)) }
        Action("Pano", Icons.Rounded.ContentPaste, d.connected, Modifier.weight(1f)) { clip(c)?.let { t -> Core.post("clip.send") { put("device", d.id); put("text", t) } } ?: Core.toasts.tryEmit("Panoda gönderilebilecek metin yok") }
    }
    if (d.has("camera.view")) Action("Kamerayı bilgisayarda göster", Icons.Rounded.Videocam, d.connected && d.can("camera"), Modifier.fillMaxWidth(), camera)
    if (d.perms["sync"] == true) Action(if (d.sync?.busy == true) "Eşitleniyor…" else "Klasörü şimdi eşitle", Icons.Rounded.Sync, d.connected && d.sync?.busy != true, Modifier.fillMaxWidth()) { Core.post("sync.now") { put("device", d.id) } }
    if (d.perms["sync"] == true) Dim(when {
        d.connected && !d.can("sync") -> "${d.name} cihazında da bu telefon için “Klasör eşitleme” iznini aç."
        else -> "Klasör: " + (if (Core.syncDir?.path?.contains("/Download/") == true) "İndirilenler / MG Connect / Eşitleme" else "Dosyalar uygulamasında MG Connect") +
            (d.sync?.last?.takeIf { it > 0 }?.let { ". Son eşitleme " + ago(it) } ?: "") + ". Dosya koyduktan sonra düğmeye basarsan hemen gider."
    })
    d.sync?.err?.takeIf { it.isNotEmpty() }?.let { Text(it, color = MaterialTheme.colorScheme.error) }
    val send = { if (text.isNotBlank()) { val t = text; Core.scope.launch { try { Core.call("text") { put("device", d.id); put("text", t) }; text = ""; Core.toasts.tryEmit("Gönderildi") } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") } } } }
    OutlinedTextField(text, { text = it }, Modifier.fillMaxWidth(), label = { Text("Metin ya da bağlantı") }, enabled = d.connected, maxLines = 5, shape = MaterialTheme.shapes.medium,
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Send), keyboardActions = KeyboardActions(onSend = { send() }), trailingIcon = { IconButton({ send() }, enabled = text.isNotBlank()) { Icon(Icons.AutoMirrored.Rounded.Send, "Gönder") } })
    st.transfers.filter { it.device == d.id }.forEach { TransferCard(it) }
}

@Composable
private fun NoPerm(t: String) = Dim("$t için bilgisayardaki MG Connect'te bu telefonun izinlerini aç.")

@Composable
private fun Remote(d: Device) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    var pl by remember { mutableStateOf(Players()) }
    var vol by remember { mutableStateOf<Volume?>(null) }
    var drag by remember { mutableStateOf<Float?>(null) }
    var cmds by remember { mutableStateOf<List<Command>>(emptyList()) }
    var sure by remember { mutableStateOf<Triple<String, String, String>?>(null) }
    val sc = rememberCoroutineScope()
    val run = { m: String, f: JsonObjectBuilder.() -> Unit -> sc.launch { try { Core.remote(d.id, m, f) } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") } } }
    LaunchedEffect(d.connected, d.granted) {
        if (!d.connected) return@LaunchedEffect
        if (d.can("commands")) runCatching { cmds = json.decodeFromJsonElement(Core.remote(d.id, "commands.list")) }
        while (isActive) {
            if (d.can("media")) runCatching { pl = json.decodeFromJsonElement(Core.remote(d.id, "media.get")) }
            if (d.can("volume") && drag == null) runCatching { vol = json.decodeFromJsonElement(Core.remote(d.id, "volume.get")) }
            delay(2500)
        }
    }
    Panel {
        Section("Oynatma")
        if (!d.can("media")) NoPerm("Kumanda") else {
            val cur = pl.players.firstOrNull { it.playing } ?: pl.players.firstOrNull()
            Text(cur?.title?.ifEmpty { cur.name } ?: "Açık oynatıcı yok", style = MaterialTheme.typography.titleLarge, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (cur != null) Dim(listOf(cur.artist, cur.name).filter { it.isNotEmpty() }.joinToString(", "), lines = 1)
            val cmd = { k: String -> sc.launch { try { Core.remote(d.id, "media.cmd") { put("cmd", k); put("player", cur?.id ?: "") }; delay(350); pl = json.decodeFromJsonElement(Core.remote(d.id, "media.get")) } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") } }; Unit }
            Row(Modifier.fillMaxWidth().padding(top = 14.dp), Arrangement.spacedBy(18.dp, Alignment.CenterHorizontally), Alignment.CenterVertically) {
                val on = cur != null && d.connected
                FilledTonalIconButton({ cmd("prev") }, Modifier.size(56.dp), on) { Icon(Icons.Rounded.SkipPrevious, "Önceki") }
                FilledIconButton({ cmd("toggle") }, Modifier.size(76.dp), on) { Icon(if (cur?.playing == true) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, if (cur?.playing == true) "Duraklat" else "Oynat", Modifier.size(36.dp)) }
                FilledTonalIconButton({ cmd("next") }, Modifier.size(56.dp), on) { Icon(Icons.Rounded.SkipNext, "Sonraki") }
            }
        }
    }
    Panel {
        Section("Ses")
        if (!d.can("volume")) NoPerm("Ses") else Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton({ vol?.let { v -> vol = v.copy(muted = !v.muted); run("volume.set") { put("muted", !v.muted) } } }) { Icon(if (vol?.muted == true) Icons.AutoMirrored.Rounded.VolumeOff else Icons.AutoMirrored.Rounded.VolumeUp, "Sessize al") }
            Slider(drag ?: vol?.level?.toFloat() ?: 0f, { drag = it }, Modifier.weight(1f), enabled = vol != null && d.connected, onValueChangeFinished = {
                drag?.let { v -> sc.launch { try { vol = json.decodeFromJsonElement(Core.remote(d.id, "volume.set") { put("level", v) }) } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") }; drag = null } }
            })
            Text("%${((drag ?: vol?.level?.toFloat() ?: 0f) * 100).toInt()}", Modifier.padding(start = 10.dp))
        }
    }
    if (d.has("presenter")) Panel {
        Section("Sunum")
        if (!d.can("presenter")) NoPerm("Sunum kumandası") else {
            val key = { k: String -> run("presenter.key") { put("key", k) }; Unit }
            Row(Modifier.padding(vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                FilledTonalButton({ key("prev") }, Modifier.weight(1f).height(110.dp), d.connected, MaterialTheme.shapes.large) { Icon(Icons.AutoMirrored.Rounded.NavigateBefore, "Önceki slayt", Modifier.size(44.dp)) }
                FilledTonalButton({ key("next") }, Modifier.weight(1.6f).height(110.dp), d.connected, MaterialTheme.shapes.large) { Icon(Icons.AutoMirrored.Rounded.NavigateNext, "Sonraki slayt", Modifier.size(44.dp)) }
            }
            FlowRow { TextButton({ key("start") }, enabled = d.connected) { Text("Başlat (F5)") }; TextButton({ key("black") }, enabled = d.connected) { Text("Ekranı karart") }; TextButton({ key("end") }, enabled = d.connected) { Text("Bitir") } }
        }
    }
    if (d.has("power")) Panel {
        Section("Bilgisayar")
        if (!d.can("power")) NoPerm("Kilit ve uyku") else FlowRow(Modifier.padding(top = 6.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Action("Kilitle", Icons.Rounded.Lock, d.connected) { run("power.lock") {} }
            Action("Ekranı kapat", Icons.Rounded.TvOff, d.connected) { run("power.screenOff") {} }
            Action("Uyut", Icons.Rounded.Bedtime, d.connected) { sure = Triple("Bilgisayar uyutulsun mu?", "Uyanana kadar bağlantı kesilir ve süren aktarımlar bekler.", "power.suspend") }
        }
    }
    if (d.has("commands")) Panel {
        Section("Komutlar")
        if (!d.can("commands")) NoPerm("Komutlar") else if (cmds.isEmpty()) Dim("Bilgisayardaki MG Connect ayarlarından komut ekleyebilirsin.")
        else cmds.forEach { k -> FilledTonalButton({ sure = Triple("“${k.name}” çalıştırılsın mı?", if (k.confirm) "Bilgisayarda da onay istenecek." else "", k.id) }, Modifier.fillMaxWidth().padding(top = 8.dp), d.connected) { Text(k.name) } }
    }
    sure?.let { (t, n, k) -> Ask(t, n, "Evet", { sure = null }) { sure = null; if (k == "power.suspend") run(k) {} else run("commands.run") { put("id", k) } } }
}

@Composable
private fun Screen(d: Device) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    var img by remember { mutableStateOf<ImageBitmap?>(null) }
    var busy by remember { mutableStateOf(false) }
    var auto by rememberSaveable { mutableStateOf(false) }
    var err by remember { mutableStateOf("") }
    var zoom by remember { mutableFloatStateOf(1f) }
    var off by remember { mutableStateOf(Offset.Zero) }
    val sc = rememberCoroutineScope()
    suspend fun load() {
        busy = true
        try {
            val s = Core.remote(d.id, "screen.get").jsonObject.str("jpeg")
            img = withContext(Dispatchers.Default) { Base64.decode(s, Base64.DEFAULT).let { BitmapFactory.decodeByteArray(it, 0, it.size)?.asImageBitmap() } }
            err = ""
        } catch (e: CoreError) { err = e.message ?: ""; auto = false }
        busy = false
    }
    LaunchedEffect(auto, d.connected) { while (auto && d.connected && isActive) { load(); delay(1200) } }
    if (!d.can("screen")) { NoPerm("Ekran görüntüsü"); return@Column }
    img?.let {
        Box(Modifier.fillMaxWidth().clipToBounds().pointerInput(Unit) { detectTransformGestures { _, pan, z, _ -> zoom = (zoom * z).coerceIn(1f, 6f); off = if (zoom == 1f) Offset.Zero else off + pan } }) {
            Image(it, "Bilgisayarın ekranı", Modifier.fillMaxWidth().graphicsLayer { scaleX = zoom; scaleY = zoom; translationX = off.x; translationY = off.y }, contentScale = ContentScale.FillWidth)
        }
    }
    if (err.isNotEmpty()) Text(err, color = MaterialTheme.colorScheme.error)
    MainButton(if (img == null) "Ekran görüntüsü al" else "Yenile", Modifier.fillMaxWidth(), Icons.Rounded.Refresh, d.connected && !busy) { sc.launch { load() } }
    SwitchRow("Kendiliğinden yenile", "Birkaç saniyede bir yeni görüntü alır. Canlı video değildir.", auto, d.connected) { auto = it }
}

@Composable
private fun InfoTab(d: Device) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    var sp by remember { mutableStateOf<Speed?>(null) }
    var busy by remember { mutableStateOf(false) }
    val sc = rememberCoroutineScope()
    Panel {
        val i = d.info
        for ((k, v) in listOf(
            "Sistem" to (i?.system?.ifEmpty { null } ?: d.model.ifEmpty { d.os }), "Pil" to (i?.battery?.let { "%$it" + if (i.charging) ", şarj oluyor" else "" } ?: "bilinmiyor"),
            "Depolama" to (if (i != null && i.total > 0) "${size(i.free)} boş, toplam ${size(i.total)}" else "bilinmiyor"), "Adres" to d.addr.ifEmpty { "yok" }, "Gecikme" to if (d.connected && d.rtt > 0) "%.1f ms".format(d.rtt) else "yok", "Son görülme" to if (d.connected) "şu an bağlı" else ago(d.lastSeen),
        )) Row(Modifier.fillMaxWidth().padding(vertical = 7.dp)) { Dim(k, Modifier.weight(.36f)); Text(v, Modifier.weight(.64f)) }
    }
    Panel {
        Section("Ağ hız testi")
        Dim("İki cihaz arasındaki gerçek hızı şifreli bağlantı üzerinden ölçer, yaklaşık 6 saniye sürer.")
        sp?.let { s -> Row(Modifier.fillMaxWidth().padding(top = 14.dp), Arrangement.SpaceBetween) { listOf("Gönderme" to "${size(s.up)}/sn", "Alma" to "${size(s.down)}/sn", "Gecikme" to "%.1f ms".format(s.rtt)).forEach { (k, v) -> Column { Text(v, style = MaterialTheme.typography.titleMedium); Dim(k) } } } }
        FilledTonalButton({ busy = true; sc.launch { try { sp = json.decodeFromJsonElement(Core.call("speed") { put("device", d.id) }) } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") }; busy = false } }, Modifier.padding(top = 14.dp), d.connected && !busy) {
            if (busy) { CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp); Gap(10.dp) }; Text(if (busy) "Ölçülüyor" else "Testi başlat")
        }
    }
}

@Composable
private fun Perms(d: Device, back: () -> Unit) = Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
    val c = LocalContext.current
    var ask by remember { mutableStateOf(false) }
    var mb by rememberSaveable(d.id) { mutableStateOf(d.rules.maxMB.toString()) }
    var ex by rememberSaveable(d.id) { mutableStateOf(d.rules.exts.orEmpty().joinToString(", ")) }
    val rules = { r: Rules -> Core.post("device.rules") { put("device", d.id); put("rules", json.encodeToJsonElement(r)) } }
    val set = { k: String, v: Boolean -> Core.post("device.perms") { put("device", d.id); putJsonObject("perms") { put(k, v) } } }
    Panel {
        Section("Bu telefonda neler yapabilir")
        for ((k, t, n) in listOf(
            Triple("files", "Dosya gönderme", "Gelen her dosya yine sana sorulur"), Triple("text", "Metin ve bağlantı gönderme", ""), Triple("info", "Pil ve depolama bilgisi", ""),
            Triple("clipboard", "Pano paylaşımı", "MG Connect ekrandayken kendiliğinden, arka planda bildirimdeki “Panoyu gönder” düğmesiyle çalışır"),
            Triple("notifications", "Telefon bildirimlerini alma", "Android ayrıca bildirim erişimi ister"), Triple("sync", "Klasör eşitleme", "Eşitleme klasöründeki dosyalar iki cihazda aynı tutulur. İki cihazda da açık olmalı. Silme aktarılmaz"),
        )) SwitchRow(t, n, d.perms[k] == true) { v ->
            set(k, v)
            if (k == "notifications" && v && !com.mgconnect.app.NotifListener.allowed(c)) runCatching { c.startActivity(android.content.Intent(android.provider.Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS)) }
        }
    }
    Panel {
        Section("Otomatik dosya alma")
        SwitchRow("Sormadan kabul et", "", d.rules.auto) { rules(d.rules.copy(auto = it)) }
        if (d.rules.auto) {
            OutlinedTextField(mb, { mb = it.filter(Char::isDigit).take(8) }, Modifier.fillMaxWidth(), label = { Text("En büyük boyut (MB), 0 sınırsız") }, singleLine = true)
            OutlinedTextField(ex, { ex = it }, Modifier.fillMaxWidth().padding(top = 8.dp), label = { Text("Yalnızca bu türler, boş bırakırsan hepsi") }, placeholder = { Text("jpg, mp4, pdf") }, singleLine = true)
            TextButton({ rules(Rules(true, mb.toLongOrNull() ?: 0, ex.split(",").map { it.trim() }.filter { it.isNotEmpty() })); Core.toasts.tryEmit("Kaydedildi") }) { Text("Kaydet") }
        }
    }
    TextButton({ ask = true }, colors = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.error)) { Text("Eşleştirmeyi kaldır") }
    if (ask) Ask("Eşleştirme kaldırılsın mı?", "${d.name} artık bu telefona bağlanamaz. Alınan dosyalar silinmez.", "Kaldır", { ask = false }) { ask = false; Core.post("device.unpair") { put("device", d.id) }; back() }
}
