package com.mgconnect.app.ui

import android.content.Intent
import android.os.PowerManager
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.core.content.edit
import androidx.lifecycle.compose.LifecycleResumeEffect
import com.mgconnect.app.ConnService
import com.mgconnect.app.MainActivity
import com.mgconnect.app.NotifListener
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.State
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject
import java.text.DateFormat
import java.util.Date

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun SettingsScreen(act: MainActivity, st: State, p: PaddingValues) {
    var name by rememberSaveable(st.self.name) { mutableStateOf(st.self.name) }
    var folder by remember { mutableStateOf(Core.inbox.folderName) }
    var bg by remember { mutableStateOf(ConnService.wanted(act)) }
    var listen by remember { mutableStateOf(false) }
    var battery by remember { mutableStateOf(true) }
    LifecycleResumeEffect(Unit) {
        listen = NotifListener.allowed(act)
        battery = act.getSystemService(PowerManager::class.java).isIgnoringBatteryOptimizations(act.packageName)
        onPauseOrDispose { }
    }
    val pick = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocumentTree()) { u ->
        if (u != null) {
            act.contentResolver.takePersistableUriPermission(u, Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
            Core.inbox.folder = u
            Core.folderChanged()
            folder = Core.inbox.folderName
        }
    }
    LazyColumn(Modifier.fillMaxSize(), contentPadding = p.page, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item { Title("Ayarlar") }
        item {
            Panel {
                OutlinedTextField(name, { name = it.take(40) }, Modifier.fillMaxWidth(), label = { Text("Bu telefonun adı") }, singleLine = true, trailingIcon = { if (name.isNotBlank() && name != st.self.name) TextButton({ Core.post("settings") { putJsonObject("set") { put("name", name) } } }) { Text("Kaydet") } })
                Dim("Adres: ${st.self.addrs.orEmpty().joinToString(", ").ifEmpty { "Wi-Fi yok" }}, kapı ${st.self.port}", Modifier.padding(top = 8.dp))
            }
        }
        item {
            Panel {
                Section("Görünüm")
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) { listOf("system" to "Sistemle aynı", "light" to "Açık", "dark" to "Koyu", "black" to "Gerçek siyah").forEach { (k, t) -> FilterChip(act.theme == k, { act.pickTheme(k) }, { Text(t) }) } }
            }
        }
        item {
            Panel {
                Section("Gelen dosyalar")
                Row(verticalAlignment = Alignment.CenterVertically) { Dim(folder, Modifier.weight(1f)); TextButton({ pick.launch(null) }) { Text("Klasör seç") } }
            }
        }
        item {
            Panel {
                Section("Arka plan")
                SwitchRow("Arka planda bağlı kal", "Uygulama kapalıyken dosya alabilmek için sürekli bir bildirim gösterir", bg) { bg = it; act.getSharedPreferences("mgc", 0).edit { putBoolean("arkaplan", it) }; ConnService.apply(act) }
                if (!battery) { Dim("Pil iyileştirmesi açık. Telefon bağlantıyı bir süre sonra kesebilir."); TextButton({ runCatching { act.startActivity(Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS)) } }) { Text("Pil ayarını aç") } }
            }
        }
        item {
            Panel {
                Section("Bildirimleri bilgisayarda gösterme")
                Dim(if (listen) "Erişim verilmiş. Hangi bilgisayara gideceğini cihazın İzinler sekmesinden seç." else "Android bunun için bildirim erişimi ister.")
                TextButton({ runCatching { act.startActivity(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS)) } }) { Text("Bildirim erişimi ayarı") }
                val apps = st.settings.notifApps.orEmpty().toList().sortedBy { it.second.name.lowercase() }
                if (apps.isNotEmpty()) Dim("Bildirimi gelen uygulamalar burada listelenir, istemediklerini kapat:")
                apps.forEach { (k, a) -> SwitchRow(a.name, "", a.on) { v -> Core.post("settings") { putJsonObject("set") { putJsonObject("notifApps") { putJsonObject(k) { put("name", a.name); put("on", v) } } } } } }
            }
        }
        if (st.log.isNotEmpty()) item {
            Panel {
                Section("Bağlantı geçmişi")
                val f = DateFormat.getDateTimeInstance(DateFormat.SHORT, DateFormat.SHORT)
                st.log.takeLast(12).reversed().forEach { l ->
                    Row(Modifier.fillMaxWidth().padding(vertical = 4.dp)) {
                        Text(l.name + ", " + when (l.kind) { "connected" -> "bağlandı"; "disconnected" -> "koptu"; "paired" -> "eşleşti"; "unpaired" -> "eşleştirme kaldırıldı"; "text" -> "metin gönderdi"; else -> l.kind }, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium)
                        Dim(f.format(Date(l.time * 1000)))
                    }
                }
            }
        }
        // Zipa derlerken başka sürüm verebilir, kurulu uygulamanın kendi bilgisi okunur
        item { Dim("MG Connect ${act.packageManager.getPackageInfo(act.packageName, 0).versionName}") }
    }
}
