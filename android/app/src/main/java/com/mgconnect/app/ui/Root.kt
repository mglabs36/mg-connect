@file:OptIn(ExperimentalMaterial3Api::class)

package com.mgconnect.app.ui

import android.content.Intent
import android.net.Uri
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Devices
import androidx.compose.material.icons.rounded.Lan
import androidx.compose.material.icons.rounded.NorthEast
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.QrCode2
import androidx.compose.material.icons.rounded.QrCodeScanner
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.SouthWest
import androidx.compose.material.icons.rounded.SwapVert
import androidx.compose.material.icons.rounded.Sync
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import com.mgconnect.app.MainActivity
import com.mgconnect.app.R
import com.mgconnect.app.copy
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.CoreError
import com.mgconnect.app.core.HistoryItem
import com.mgconnect.app.core.Prompt
import com.mgconnect.app.core.Qr
import com.mgconnect.app.core.State
import com.mgconnect.app.core.Transfer
import com.mgconnect.app.core.json
import com.mgconnect.app.core.str
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.decodeFromJsonElement
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put

/** Dosyaları arka planda açıp çekirdeğe verir. */
fun sendUris(device: String, uris: List<Uri>) {
    if (uris.isEmpty()) return
    Core.scope.launch {
        try {
            val items = withContext(Dispatchers.IO) { Core.inbox.items(uris) }
            Core.call("send") { put("device", device); put("items", items) }
        } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") }
    }
}

@Composable
fun Root(act: MainActivity) {
    val st by Core.state.collectAsStateWithLifecycle()
    val err by Core.error.collectAsStateWithLifecycle()
    var tab by rememberSaveable { mutableStateOf("home") }
    var device by rememberSaveable { mutableStateOf("") }
    var qr by rememberSaveable { mutableStateOf(false) }
    var manual by rememberSaveable { mutableStateOf(false) }
    var text by remember { mutableStateOf<Pair<String, String>?>(null) }
    val snack = remember { SnackbarHostState() }
    val scan = rememberLauncherForActivityResult(ScanContract()) { r -> r.contents?.let { u -> Core.post("pair.qr.scan") { put("url", u) } } }
    LaunchedEffect(Unit) { Core.toasts.collect { snack.currentSnackbarData?.dismiss(); launch { snack.showSnackbar(it) } } }
    LaunchedEffect(Unit) { Core.events.collect { if (it.str("type") == "text") text = it.str("name") to it.str("text") } }
    val dev = st.paired.firstOrNull { it.id == device }
    val go = { sc: String -> scan.launch(ScanOptions().setDesiredBarcodeFormats(ScanOptions.QR_CODE).setPrompt(sc).setBeepEnabled(false).setOrientationLocked(false)) }
    if (device.isNotEmpty() && dev != null) BackHandler { device = "" } else if (tab != "home") BackHandler { tab = "home" }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        snackbarHost = { SnackbarHost(snack) },
        bottomBar = {
            if (dev == null) NavigationBar(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest) {
                val n = st.transfers.count { it.live }
                for ((k, l, i) in listOf(Triple("home", "Cihazlar", Icons.Rounded.Devices), Triple("transfers", "Aktarımlar", Icons.Rounded.SwapVert), Triple("settings", "Ayarlar", Icons.Rounded.Settings)))
                    NavigationBarItem(tab == k, { tab = k }, { BadgedBox({ if (k == "transfers" && n > 0) Badge { Text("$n") } }) { Icon(i, null) } }, label = { Text(l) })
            }
        },
    ) { p ->
        if (err != null) { Column(Modifier.padding(p).padding(24.dp)) { Text("MG Connect başlatılamadı", style = MaterialTheme.typography.titleLarge); Dim(err!!) }; return@Scaffold }
        AnimatedContent(if (dev != null) "d$device" else tab, transitionSpec = { (fadeIn() + slideInVertically { it / 24 }) togetherWith fadeOut() }, label = "sayfa") { page ->
            when {
                page.startsWith("d") -> dev?.let { DeviceScreen(it, st, p) { device = "" } }
                page == "home" -> Home(st, p, { device = it }, { go("Diğer cihazdaki MG Connect kodunu okut") }, { qr = true }, { manual = true })
                page == "transfers" -> Transfers(st, p)
                else -> SettingsScreen(act, st, p)
            }
        }
    }

    st.prompts.firstOrNull { it.kind != "command" }?.let { PromptSheet(it) }
    if (qr) QrSheet(st) { qr = false }
    if (manual) ManualSheet { manual = false }
    if (act.shared.isNotEmpty() || act.sharedText.isNotEmpty()) SendSheet(act, st)
    if (act.pairLink.isNotEmpty()) Ask("Bu bağlantıyla eşleştirme başlatılsın mı?", "Bağlantıyı kendi cihazın göstermiyorsa vazgeç.", "Eşleştir", { act.pairLink = "" }) { val u = act.pairLink; act.pairLink = ""; Core.post("pair.qr.scan") { put("url", u) } }
    text?.let { (n, t) -> TextSheet(n, t) { text = null } }
}

@Composable
fun Title(t: String, note: String = "") = Column(Modifier.padding(bottom = 6.dp)) {
    Text(t, style = MaterialTheme.typography.headlineMedium)
    if (note.isNotEmpty()) Dim(note)
}

val PaddingValues.page get() = PaddingValues(start = 18.dp, end = 18.dp, top = calculateTopPadding() + 18.dp, bottom = calculateBottomPadding() + 24.dp)

@Composable
private fun Home(st: State, p: PaddingValues, open: (String) -> Unit, scan: () -> Unit, showQr: () -> Unit, manual: () -> Unit) {
    val on = st.paired.count { it.connected }
    LazyColumn(Modifier.fillMaxSize(), contentPadding = p.page, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item {
            Row(Modifier.padding(bottom = 10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Image(painterResource(R.drawable.logo), null, Modifier.size(38.dp, 32.dp))
                Column { Text("MG Connect", style = MaterialTheme.typography.titleLarge); Dim(if (on > 0) "$on cihaz bağlı" else "Bağlı cihaz yok") }
            }
        }
        if (st.paired.isEmpty()) item {
            Panel(pad = 22.dp) {
                Text("Bilgisayarını ekle", style = MaterialTheme.typography.titleLarge)
                Dim("Bilgisayarda MG Connect'i aç, “QR ile eşleştir”e bas ve kodu buradan okut. İki cihaz da aynı Wi-Fi ağında olmalı.", Modifier.padding(top = 6.dp, bottom = 18.dp))
                MainButton("QR kodu okut", Modifier.fillMaxWidth(), Icons.Rounded.QrCodeScanner, onClick = scan)
            }
        }
        items(st.paired, { it.id }) { d ->
            Panel(Modifier.animateItem(), { open(d.id) }) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    OsBadge(d.os, d.connected)
                    Column(Modifier.weight(1f).padding(horizontal = 14.dp)) {
                        Text(d.name, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                            Pulse(d.connected)
                            Dim(if (d.connected) listOfNotNull("Bağlı", d.info?.battery?.let { "pil %$it" }).joinToString(", ") else "Çevrimdışı, " + ago(d.lastSeen), lines = 1)
                        }
                    }
                    if (d.connected) SendButton(d.id)
                }
            }
        }
        items(st.transfers, { it.id }) { TransferCard(it, Modifier.animateItem()) }
        item {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) { Section("Yakındaki cihazlar"); if (st.nearby.isEmpty() && on == 0) CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp) }
            if (st.nearby.isEmpty()) Dim("Aranıyor. Cihaz görünmüyorsa QR kodu ya da IP adresiyle ekleyebilirsin.")
        }
        items(st.nearby, { it.id }) { d ->
            Panel(Modifier.animateItem(), pad = 14.dp) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    OsBadge(d.os, false, 42.dp)
                    Column(Modifier.weight(1f).padding(horizontal = 12.dp)) { Text(d.name, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis); Dim(d.addr, lines = 1) }
                    FilledTonalButton({ Core.post("pair.start") { put("device", d.id) } }) { Text("Eşleştir") }
                }
            }
        }
        item {
            Column(Modifier.padding(top = 6.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                if (st.paired.isNotEmpty()) FilledTonalButton(scan, Modifier.fillMaxWidth().height(48.dp)) { Icon(Icons.Rounded.QrCodeScanner, null, Modifier.size(20.dp)); Gap(8.dp); Text("QR kodu okut") }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    FilledTonalButton(showQr, Modifier.weight(1.25f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 10.dp, vertical = 8.dp)) { Icon(Icons.Rounded.QrCode2, null, Modifier.size(20.dp)); Gap(6.dp); Text("Kodumu göster", maxLines = 1, softWrap = false, overflow = TextOverflow.Ellipsis) }
                    FilledTonalButton(manual, Modifier.weight(1f).heightIn(min = 48.dp), contentPadding = PaddingValues(horizontal = 10.dp, vertical = 8.dp)) { Icon(Icons.Rounded.Lan, null, Modifier.size(20.dp)); Gap(6.dp); Text("IP ile ekle", maxLines = 1, softWrap = false, overflow = TextOverflow.Ellipsis) }
                }
            }
        }
        if (st.history.isNotEmpty()) item { Section("Son aktarımlar") }
        items(st.history.take(4), { "h" + it.id + it.finished }) { HistoryRow(it) }
    }
}

@Composable
private fun SendButton(id: String) {
    val pick = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { sendUris(id, it) }
    IconButton({ pick.launch(arrayOf("*/*")) }, Modifier.clip(RoundedCornerShape(14.dp)).background(Brand)) { Icon(Icons.AutoMirrored.Rounded.Send, "Dosya gönder", tint = Color.White, modifier = Modifier.size(20.dp)) }
}

@Composable
fun TransferCard(t: Transfer, m: Modifier = Modifier) = Panel(m, pad = 16.dp) {
    val out = t.dir == "out"
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(if (t.kind == "sync") Icons.Rounded.Sync else if (out) Icons.Rounded.NorthEast else Icons.Rounded.SouthWest, null, tint = if (out) MaterialTheme.colorScheme.secondary else MaterialTheme.colorScheme.primary)
        Column(Modifier.weight(1f).padding(horizontal = 12.dp)) {
            Text(t.name, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            Dim(when (t.state) {
                "offered" -> if (out) "${t.peer} onaylasın diye bekleniyor" else "Onayını bekliyor"
                "queued" -> "Sırada"
                "paused" -> "Duraklatıldı"
                "waiting" -> "Bağlantı bekleniyor, kaldığı yerden sürecek"
                "done" -> "Tamamlandı"
                "failed" -> t.err
                "cancelled" -> "İptal edildi"
                "rejected" -> "Kabul edilmedi"
                else -> t.peer + if (t.count > 1) ", ${t.doneCount}/${t.count} dosya" else ""
            }, lines = 2)
        }
        if (t.state in listOf("active", "queued", "waiting")) IconButton({ Core.post("transfer.pause") { put("id", t.id) } }) { Icon(Icons.Rounded.Pause, "Duraklat") }
        if (t.state == "paused") IconButton({ Core.post("transfer.resume") { put("id", t.id) } }) { Icon(Icons.Rounded.PlayArrow, "Sürdür") }
        if (t.live) IconButton({ Core.post("transfer.cancel") { put("id", t.id) } }) { Icon(Icons.Rounded.Close, "İptal et") }
    }
    val v = if (t.total > 0) t.done.toFloat() / t.total else if (t.state == "done") 1f else 0f
    ProgressLine(v, t.state == "active", Modifier.padding(top = 12.dp, bottom = 8.dp))
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        Dim("%${(v * 100).toInt()}, ${size(t.done)} / ${size(t.total)}")
        if (t.state == "active") Dim("${size(t.speed)}/sn, ${eta(t.eta)}")
    }
}

@Composable
fun HistoryRow(h: HistoryItem) {
    val c = LocalContext.current
    val uri = remember(h.id) { if (h.dir == "in" && h.state == "done" && h.count == 1) Core.inbox.opened(h.id) else null }
    Panel(pad = 14.dp, onClick = uri?.let { u -> {
        val i = Intent(Intent.ACTION_VIEW).setDataAndType(u, c.contentResolver.getType(u) ?: Core.inbox.mime(h.name)).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        runCatching { c.startActivity(i) }.onFailure { Core.toasts.tryEmit("Bu dosyayı açacak uygulama yok ya da dosya silinmiş") }
        Unit
    } }) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            val ok = h.state == "done"
            Icon(if (h.dir == "out") Icons.Rounded.NorthEast else Icons.Rounded.SouthWest, null, Modifier.size(20.dp), tint = if (!ok) MaterialTheme.colorScheme.error else if (h.dir == "out") MaterialTheme.colorScheme.secondary else MaterialTheme.colorScheme.primary)
            Column(Modifier.weight(1f).padding(start = 14.dp)) {
                Text(h.name, maxLines = 1, overflow = TextOverflow.MiddleEllipsis, fontWeight = FontWeight.Medium)
                Dim("${h.peer}, " + (if (ok) size(h.total) else h.err.ifEmpty { if (h.state == "cancelled") "iptal edildi" else "kabul edilmedi" }) + ", " + ago(h.finished), lines = 2)
            }
        }
    }
}

@Composable
private fun Transfers(st: State, p: PaddingValues) = LazyColumn(Modifier.fillMaxSize(), contentPadding = p.page, verticalArrangement = Arrangement.spacedBy(10.dp)) {
    item { Title("Aktarımlar") }
    items(st.transfers, { it.id }) { TransferCard(it, Modifier.animateItem()) }
    if (st.transfers.isEmpty() && st.history.isEmpty()) item { Dim("Henüz aktarım yok. Başka bir uygulamadaki paylaş menüsünden de MG Connect'i seçebilirsin.") }
    if (st.history.isNotEmpty()) item { Row(verticalAlignment = Alignment.CenterVertically) { Box(Modifier.weight(1f)) { Section("Geçmiş") }; TextButton({ Core.post("history.clear") }) { Text("Temizle") } } }
    items(st.history, { it.id + it.finished }) { HistoryRow(it) }
}

// ---- alttan açılan pencereler ----

@Composable
fun Sheet(onClose: () -> Unit, content: @Composable () -> Unit) = ModalBottomSheet(onClose, sheetState = rememberModalBottomSheetState(true), containerColor = MaterialTheme.colorScheme.surfaceContainerLow) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 24.dp).padding(bottom = 24.dp).navigationBarsPadding(), verticalArrangement = Arrangement.spacedBy(14.dp)) { content() }
}

@Composable
fun Ask(title: String, note: String, yes: String, close: () -> Unit, ok: () -> Unit) = Sheet(close) {
    Text(title, style = MaterialTheme.typography.titleLarge)
    Dim(note)
    MainButton(yes, Modifier.fillMaxWidth(), onClick = ok)
    TextButton(close, Modifier.fillMaxWidth()) { Text("Vazgeç") }
}

@Composable
private fun PromptSheet(q: Prompt) = Sheet({ Core.answer(q.id, false) }) {
    if (q.kind == "pair") {
        Text("${q.name} ile eşleştir", style = MaterialTheme.typography.titleLarge)
        Dim(if (q.waiting) "Karşı cihazda da onaylanması bekleniyor." else if (q.code.isEmpty()) "Bu telefondaki QR kodunu okuttu. Cihaz seninse onayla." else "Aşağıdaki kod diğer cihazda da aynıysa onayla. Farklıysa reddet.")
        if (q.code.isNotEmpty()) Row(Modifier.fillMaxWidth().padding(vertical = 8.dp).semantics { contentDescription = "Kod " + q.code.toList().joinToString(" ") }, horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally)) {
            q.code.forEach { Box(Modifier.size(46.dp, 60.dp).clip(RoundedCornerShape(14.dp)).background(MaterialTheme.colorScheme.surfaceContainerHighest), contentAlignment = Alignment.Center) { Text("$it", fontSize = 30.sp, fontWeight = FontWeight.Bold) } }
        }
        if (q.waiting) CircularProgressIndicator(Modifier.size(28.dp)) else MainButton(if (q.code.isEmpty()) "Eşleştir" else "Kod aynı, eşleştir", Modifier.fillMaxWidth()) { Core.answer(q.id, true) }
    } else {
        Text("${q.name} dosya gönderiyor", style = MaterialTheme.typography.titleLarge)
        Dim((if (q.count > 1) "${q.count} dosya, " else "") + "toplam ${size(q.total)}")
        Column { q.files.forEach { Text(it, maxLines = 1, overflow = TextOverflow.MiddleEllipsis) }; if (q.count > q.files.size) Dim("ve ${q.count - q.files.size} dosya daha") }
        Dim("Kaydedileceği yer: ${Core.inbox.folderName}")
        MainButton("Kabul et", Modifier.fillMaxWidth()) { Core.answer(q.id, true) }
    }
    TextButton({ Core.answer(q.id, false) }, Modifier.fillMaxWidth()) { Text(if (q.waiting) "Vazgeç" else "Reddet") }
}

@Composable
private fun QrSheet(st: State, close: () -> Unit) {
    var rows by remember { mutableStateOf<List<String>>(emptyList()) }
    var err by remember { mutableStateOf("") }
    LaunchedEffect(Unit) { try { rows = json.decodeFromJsonElement<Qr>(Core.call("pair.qr.show")).rows } catch (e: CoreError) { err = e.message ?: "" } }
    val end = { Core.post("pair.qr.hide", true); close() }
    LaunchedEffect(st.prompts.any { it.kind == "pair" }) { if (st.prompts.any { it.kind == "pair" }) close() }
    Sheet(end) {
        Text("Bu telefonu eşleştir", style = MaterialTheme.typography.titleLarge)
        Dim("Diğer telefonda MG Connect'i açıp bu kodu okut. Kod 3 dakika geçerli ve tek kullanımlık.")
        if (err.isNotEmpty()) Text(err, color = MaterialTheme.colorScheme.error)
        Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
            androidx.compose.foundation.Canvas(Modifier.width(270.dp).aspectRatio(1f).clip(RoundedCornerShape(24.dp)).background(Color.White).padding(20.dp).semantics { contentDescription = "Eşleştirme QR kodu" }) {
                val n = rows.size
                if (n > 0) { val s = size.width / n; rows.forEachIndexed { y, r -> r.forEachIndexed { x, c -> if (c == '1') drawRect(Color(0xFF0C1126), Offset(x * s, y * s), Size(s + .6f, s + .6f)) } } }
            }
        }
        TextButton(end, Modifier.fillMaxWidth()) { Text("Kapat") }
    }
}

@Composable
private fun ManualSheet(close: () -> Unit) {
    var ip by rememberSaveable { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var err by remember { mutableStateOf("") }
    val sc = rememberCoroutineScope()
    Sheet(close) {
        Text("IP adresiyle ekle", style = MaterialTheme.typography.titleLarge)
        Dim("Diğer cihazın adresi, oradaki MG Connect ayarlarında yazar.")
        OutlinedTextField(ip, { ip = it.trim(); err = "" }, Modifier.fillMaxWidth(), label = { Text("Adres") }, placeholder = { Text("192.168.1.20") }, singleLine = true, isError = err.isNotEmpty(), supportingText = if (err.isEmpty()) null else ({ Text(err) }))
        MainButton(if (busy) "Aranıyor…" else "Bağlan", Modifier.fillMaxWidth(), enabled = !busy && ip.isNotEmpty()) {
            busy = true
            sc.launch {
                try {
                    val id = Core.call("peer.add") { put("host", ip.substringBefore(':')); put("port", ip.substringAfter(':', "").toIntOrNull() ?: 0) }.jsonPrimitive.content
                    Core.call("pair.start") { put("device", id) }
                    close()
                } catch (_: CoreError) { err = "Cihaza ulaşılamadı. Adresi ve ağı denetle." }
                busy = false
            }
        }
    }
}

@Composable
private fun SendSheet(act: MainActivity, st: State) {
    val end = { act.shared = emptyList(); act.sharedText = "" }
    val l = st.paired.filter { it.connected }
    Sheet(end) {
        Text("Hangi cihaza gönderilsin?", style = MaterialTheme.typography.titleLarge)
        Dim(if (act.shared.isNotEmpty()) "${act.shared.size} dosya" else act.sharedText.take(120))
        if (l.isEmpty()) Dim("Bağlı cihaz yok. Bilgisayarda MG Connect açık olmalı; bağlanınca burada görünür.")
        l.forEach { d ->
            Panel(onClick = {
                val u = act.shared
                val t = act.sharedText
                end()
                if (u.isNotEmpty()) sendUris(d.id, u) else Core.scope.launch { try { Core.call("text") { put("device", d.id); put("text", t) }; Core.toasts.tryEmit("Gönderildi") } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: "") } }
            }, pad = 12.dp) { Row(verticalAlignment = Alignment.CenterVertically) { OsBadge(d.os, true, 42.dp); Text(d.name, Modifier.padding(start = 14.dp), style = MaterialTheme.typography.titleMedium) } }
        }
        TextButton(end, Modifier.fillMaxWidth()) { Text("Vazgeç") }
    }
}

@Composable
private fun TextSheet(name: String, t: String, close: () -> Unit) {
    val c = LocalContext.current
    val u = t.trim().takeIf { Regex("https?://\\S+").matches(it) }
    Sheet(close) {
        Text(if (u != null) "$name bağlantı gönderdi" else "$name metin gönderdi", style = MaterialTheme.typography.titleLarge)
        Text(t.take(2000), maxLines = 10, overflow = TextOverflow.Ellipsis, textAlign = TextAlign.Start)
        if (u != null) MainButton("Bağlantıyı aç", Modifier.fillMaxWidth()) { runCatching { c.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(u))) }; close() }
        FilledTonalButton({ copy(c, t); close() }, Modifier.fillMaxWidth().height(48.dp)) { Text("Kopyala") }
    }
}
