package com.mgconnect.app

import android.app.Notification
import android.app.NotificationManager
import android.app.Service
import android.content.BroadcastReceiver
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.IBinder
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import android.widget.Toast
import androidx.activity.ComponentActivity
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.Notices
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonObject

/** Uygulama ekranda değilken bağlantıyı ve aktarımları ayakta tutar. */
class ConnService : Service() {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
    override fun onBind(i: Intent?): IBinder? = null
    override fun onCreate() {
        super.onCreate()
        startForeground(Notices.RUN, Notices.running(this, Core.state.value), ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE)
        scope.launch {
            var last = 0L
            var key = ""
            Core.state.collect { s ->
                // Sistem çok sık bildirim güncellemesini yutar
                val k = s.paired.filter { it.connected }.joinToString { it.name + it.can("clipboard") } + (s.transfers.firstOrNull { it.state == "active" }?.id ?: "")
                val now = System.currentTimeMillis()
                if (k != key || now - last > 1000 && s.transfers.any { it.state == "active" }) {
                    key = k; last = now
                    getSystemService(NotificationManager::class.java).notify(Notices.RUN, Notices.running(this@ConnService, s))
                }
            }
        }
    }
    override fun onStartCommand(i: Intent?, f: Int, id: Int) = START_STICKY
    override fun onDestroy() { scope.cancel(); super.onDestroy() }

    companion object {
        fun wanted(c: Context) = c.getSharedPreferences("mgc", Context.MODE_PRIVATE).getBoolean("arkaplan", true)
        fun apply(c: Context) { val i = Intent(c, ConnService::class.java); if (wanted(c)) c.startForegroundService(i) else c.stopService(i) }
    }
}

/** Bildirimdeki düğmeler */
class ActionReceiver : BroadcastReceiver() {
    override fun onReceive(c: Context, i: Intent) {
        val id = i.getStringExtra("id") ?: ""
        when (i.action) {
            "evet" -> Core.answer(id, true)
            "hayir" -> Core.answer(id, false)
            "iptal" -> Core.post("transfer.cancel") { put("id", id) }
            "kopyala" -> { copy(c, i.getStringExtra("text") ?: ""); c.getSystemService(NotificationManager::class.java).cancel(3) }
        }
    }
}

fun copy(c: Context, t: String) = c.getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText("MG Connect", t))

/** Panodaki metin. Parola gibi gizli işaretlenen içerik verilmez. */
fun clip(c: Context): String? {
    val d = c.getSystemService(ClipboardManager::class.java).primaryClip ?: return null
    if (d.description.extras?.getBoolean("android.content.extra.IS_SENSITIVE") == true) return null
    return if (d.itemCount > 0) d.getItemAt(0).coerceToText(c)?.toString()?.takeIf { it.isNotEmpty() } else null
}

/** Panoyu okuyabilmek için bir anlığına öne gelen görünmez ekran */
class ClipActivity : ComponentActivity() {
    private var done = false
    override fun onWindowFocusChanged(has: Boolean) {
        super.onWindowFocusChanged(has)
        if (!has || done) return
        done = true
        val t = clip(this)
        val to = Core.state.value.paired.filter { it.connected && it.can("clipboard") }
        val say = when {
            t == null -> "Panoda gönderilebilecek metin yok"
            to.isEmpty() -> "Pano paylaşımı açık bağlı cihaz yok"
            else -> { to.forEach { d -> Core.post("clip.send") { put("device", d.id); put("text", t) } }; "Pano gönderildi" }
        }
        Toast.makeText(this, say, Toast.LENGTH_SHORT).show()
        finish()
    }
}

/** Telefon bildirimlerini izin verilen bilgisayarlara iletir. */
class NotifListener : NotificationListenerService() {
    private val sent = HashMap<String, Int>()
    override fun onNotificationPosted(s: StatusBarNotification) {
        if (s.packageName == packageName || Core.state.value.devices.none { it.connected && it.perms["notifications"] == true }) return
        val n = s.notification
        if (s.isOngoing || n.flags and Notification.FLAG_GROUP_SUMMARY != 0 || n.visibility == Notification.VISIBILITY_SECRET) return
        val r = Ranking()
        // Sessiz bildirimler masaüstünü doldurmasın
        if (currentRanking.getRanking(s.key, r) && r.importance < NotificationManager.IMPORTANCE_DEFAULT) return
        val title = n.extras.getCharSequence(Notification.EXTRA_TITLE)?.toString() ?: ""
        val text = (n.extras.getCharSequence(Notification.EXTRA_BIG_TEXT) ?: n.extras.getCharSequence(Notification.EXTRA_TEXT))?.toString() ?: ""
        if (title.isEmpty() && text.isEmpty()) return
        val h = (title + "\u0000" + text).hashCode()
        if (sent[s.key] == h) return
        if (sent.size > 500) sent.clear()
        sent[s.key] = h
        val app = runCatching { packageManager.getApplicationLabel(packageManager.getApplicationInfo(s.packageName, 0)).toString() }.getOrDefault(s.packageName)
        Core.post("notif", true) { putJsonObject("notif") { put("key", s.key); put("pkg", s.packageName); put("app", app); put("title", title.take(300)); put("text", text.take(900)) } }
    }
    override fun onNotificationRemoved(s: StatusBarNotification) { if (sent.remove(s.key) != null) Core.post("notif.gone", true) { put("id", s.key) } }

    companion object {
        fun allowed(c: Context) = c.getSystemService(NotificationManager::class.java).isNotificationListenerAccessGranted(ComponentName(c, NotifListener::class.java))
    }
}
