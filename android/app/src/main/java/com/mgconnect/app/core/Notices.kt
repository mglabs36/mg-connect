package com.mgconnect.app.core

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.drawable.Icon
import android.os.Build
import android.text.format.Formatter
import com.mgconnect.app.ActionReceiver
import com.mgconnect.app.ClipActivity
import com.mgconnect.app.MainActivity
import com.mgconnect.app.R
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.decodeFromJsonElement

object Notices {
    const val RUN = 1
    private const val FLAGS = PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT

    fun channels(c: Context) = c.getSystemService(NotificationManager::class.java).createNotificationChannels(listOf(
        NotificationChannel("bagli", "Arka planda bağlantı", NotificationManager.IMPORTANCE_LOW).apply { setShowBadge(false) },
        NotificationChannel("soru", "Eşleştirme ve dosya soruları", NotificationManager.IMPORTANCE_HIGH),
        NotificationChannel("gelen", "Gelen dosya ve metinler", NotificationManager.IMPORTANCE_DEFAULT),
    ))

    private fun open(c: Context) = PendingIntent.getActivity(c, 0, Intent(c, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP), FLAGS)
    private fun act(c: Context, a: String, id: String, text: String = "") =
        PendingIntent.getBroadcast(c, (a + id).hashCode(), Intent(c, ActionReceiver::class.java).setAction(a).putExtra("id", id).putExtra("text", text), FLAGS)
    private fun button(c: Context, t: String, p: PendingIntent) = Notification.Action.Builder(Icon.createWithResource(c, R.drawable.ic_stat), t, p).build()
    private fun base(c: Context, ch: String, title: String, text: String) = Notification.Builder(c, ch).setSmallIcon(R.drawable.ic_stat).setColor(0xFF5B8CFF.toInt())
        .setContentTitle(title).setContentText(text).setStyle(Notification.BigTextStyle().bigText(text)).setContentIntent(open(c)).setAutoCancel(true)

    private fun show(c: Context, id: Int, n: Notification) {
        if (Build.VERSION.SDK_INT >= 33 && c.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) return
        c.getSystemService(NotificationManager::class.java).notify(id, n)
    }

    fun running(c: Context, s: State): Notification {
        val on = s.paired.filter { it.connected }
        val t = s.transfers.firstOrNull { it.state == "active" }
        val b = Notification.Builder(c, "bagli").setSmallIcon(R.drawable.ic_stat).setColor(0xFF5B8CFF.toInt()).setOngoing(true).setOnlyAlertOnce(true).setShowWhen(false).setContentIntent(open(c))
        if (t != null) {
            b.setContentTitle(t.name).setContentText((if (t.dir == "out") "Gönderiliyor, " else "Alınıyor, ") + Formatter.formatShortFileSize(c, t.speed.toLong()) + "/sn")
            b.setProgress(100, if (t.total > 0) (t.done * 100 / t.total).toInt() else 0, false)
            b.addAction(button(c, "İptal et", act(c, "iptal", t.id)))
        } else {
            b.setContentTitle(if (on.isEmpty()) "Cihaz bekleniyor" else on.joinToString(", ") { it.name } + " bağlı").setContentText(if (on.isEmpty()) "Aynı ağdaki cihaz kendiliğinden bağlanır" else "Dosya ve pano paylaşımına hazır")
            if (on.any { it.can("clipboard") }) b.addAction(button(c, "Panoyu gönder", PendingIntent.getActivity(c, 7, Intent(c, ClipActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK), FLAGS)))
        }
        return b.build()
    }

    fun on(c: Context, o: JsonObject) {
        val nm = c.getSystemService(NotificationManager::class.java)
        when (o.str("type")) {
            "prompt" -> {
                if (MainActivity.visible) return
                val p = json.decodeFromJsonElement<Prompt>(o["prompt"]!!)
                val b = if (p.kind == "pair") base(c, "soru", "${p.name} eşleşmek istiyor", if (p.code.isEmpty()) "Bu telefondaki QR kodunu okuttu." else "İki cihazdaki kod aynı mı? ${p.code}")
                else base(c, "soru", "${p.name} dosya gönderiyor", "${p.text}, ${Formatter.formatShortFileSize(c, p.total)}")
                b.addAction(button(c, "Reddet", act(c, "hayir", p.id))).addAction(button(c, if (p.kind == "pair") "Eşleştir" else "Kabul et", act(c, "evet", p.id)))
                show(c, p.id.hashCode(), b.build())
            }
            "prompt.gone" -> nm.cancel(o.str("id").hashCode())
            "text" -> if (!MainActivity.visible) show(c, 3, base(c, "gelen", o.str("name") + " metin gönderdi", o.str("text").take(500)).addAction(button(c, "Kopyala", act(c, "kopyala", "", o.str("text").take(100_000)))).build())
            "transfer.end" -> if (o.str("dir") == "in" && o.str("kind") != "sync" && o.str("state") == "done" && !MainActivity.visible)
                show(c, o.str("id").hashCode(), base(c, "gelen", "Dosya alındı", o.str("name")).build())
        }
    }
}
