package com.mgconnect.app.core

import android.content.ContentValues
import android.content.Context
import android.net.Uri
import android.os.ParcelFileDescriptor
import android.provider.MediaStore
import android.provider.OpenableColumns
import android.system.Os
import android.system.OsConstants
import android.webkit.MimeTypeMap
import androidx.core.content.edit
import androidx.core.net.toUri
import androidx.documentfile.provider.DocumentFile
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.io.File
import android.Manifest
import android.content.pm.PackageManager
import android.media.MediaScannerConnection
import android.os.Build
import android.os.Environment
import android.provider.DocumentsContract

/** Gelen dosyaları telefonun genel klasörüne taşır, gidenleri çekirdeğe açar. */
class Inbox(private val ctx: Context) {
    private val prefs = ctx.getSharedPreferences("mgc", Context.MODE_PRIVATE)
    var folder: Uri?
        get() = prefs.getString("klasor", null)?.toUri()
        set(v) = prefs.edit { putString("klasor", v?.toString()) }
    val folderName get() = folder?.let { u -> runCatching { DocumentFile.fromTreeUri(ctx, u)?.name }.getOrNull() } ?: "İndirilenler / MG Connect"

    private val staging = File(ctx.getExternalFilesDir(null) ?: ctx.filesDir, "gelen")

    /**
     * Çekirdeğin yazacağı klasör. Olabiliyorsa dosya doğrudan son yerine iner, kopyalanmaz ve iki kat yer kaplamaz.
     * Android o klasöre doğrudan yazdırmıyorsa (SD kart, bazı seçilmiş klasörler) önce uygulamanın alanına iner, sonra taşınır.
     */
    fun target(): File {
        val u = folder
        val d = if (u == null) File(Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS), "MG Connect") else runCatching {
            DocumentsContract.getTreeDocumentId(u).takeIf { it.startsWith("primary:") }?.let { File(Environment.getExternalStorageDirectory(), it.removePrefix("primary:")) }
        }.getOrNull()
        if (d != null && writable(d)) { File(staging, ".mgconnect-parts").deleteRecursively(); return d }
        return staging.apply { mkdirs() }
    }
    private fun writable(d: File): Boolean {
        if (Build.VERSION.SDK_INT == 29 && ctx.checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) != PackageManager.PERMISSION_GRANTED) return false
        return runCatching {
            val p = File(d, ".mgconnect-parts").apply { mkdirs() }
            val a = File(p, "deneme-${System.nanoTime()}.part")
            val b = File(d, a.name)
            a.writeText("x")
            (a.renameTo(b) && b.readText() == "x").also { a.delete(); b.delete() }
        }.getOrDefault(false)
    }

    /**
     * Eşitleme klasörü. Android 10'da İndirilenler'in altındadır, telefonun kendi Dosyalar uygulaması da gösterir.
     * Sonraki Android'ler başka uygulamanın oraya koyduğu dosyayı bize göstermez, orada uygulamanın kendi alanı kullanılır.
     */
    fun syncDir(): File {
        val own = File(ctx.getExternalFilesDir(null) ?: ctx.filesDir, "Eşitleme")
        if (Build.VERSION.SDK_INT != 29) return own
        val d = File(Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS), "MG Connect/Eşitleme")
        if (!writable(d)) return own
        // Önceki sürümün gizli alandaki dosyaları yeni yerine taşınır, aynı adlı farklı dosyanın üzerine yazılmaz
        own.walkTopDown().onEnter { it.name != ".mgconnect-parts" }.filter { it.isFile }.toList().forEach { f ->
            runCatching {
                var t = File(d, f.relativeTo(own).path)
                t.parentFile?.mkdirs()
                if (t.exists()) t = File(t.parentFile, "${f.nameWithoutExtension} (eski ${f.lastModified()})" + if (f.extension.isEmpty()) "" else ".${f.extension}")
                val time = f.lastModified()
                if (!f.renameTo(t)) { f.copyTo(t); check(t.length() == f.length()); f.delete() }
                t.setLastModified(time)
            }
        }
        return d
    }

    /** Eşitlemeyle gelenler galeride ve bilgisayara takılınca da görünsün */
    fun scanSync(d: File) {
        if (d.path.startsWith((ctx.getExternalFilesDir(null) ?: ctx.filesDir).path)) return
        val since = System.currentTimeMillis() - 3600_000
        val l = d.walkTopDown().onEnter { it.name != ".mgconnect-parts" }.filter { it.isFile && Os.stat(it.path).st_ctime * 1000 > since }.take(500).map { it.path }.toList()
        if (l.isNotEmpty()) MediaScannerConnection.scanFile(ctx, l.toTypedArray(), null, null)
    }

    fun mime(name: String) = MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substringAfterLast('.', "").lowercase()) ?: "application/octet-stream"
    fun opened(transfer: String): Uri? = prefs.getString("d:$transfer", null)?.toUri()

    /** Çekirdek dosyayı önce uygulamanın kendi alanına yazar. Var olan dosyanın üzerine yazılmaz, Android yeni ad verir. */
    @Synchronized fun take(o: JsonObject) {
        val f = File(o.str("path"))
        val rel = o.str("name")
        if (!f.isFile) return
        val t = o.str("transfer")
        if (!f.path.startsWith(staging.path + File.separator)) {
            // Zaten yerinde: yalnızca telefonun dosya listesine eklenir
            MediaScannerConnection.scanFile(ctx, arrayOf(f.path), null) { _, u -> if (u != null) remember(t, u) }
            return
        }
        val u = try {
            toTree(f, rel) ?: toDownloads(f, rel)
        } catch (e: Exception) {
            Core.toasts.tryEmit("${f.name} taşınamadı: ${e.message}. Dosya uygulamanın içinde duruyor.")
            return
        }
        f.delete()
        remember(t, u)
    }

    @Synchronized private fun remember(t: String, u: Uri) {
        val keys = (prefs.getString("dl", "") ?: "").split(",").filter { it.isNotEmpty() && it != t } + t
        prefs.edit { putString("d:$t", u.toString()); putString("dl", keys.takeLast(200).joinToString(",")); keys.dropLast(200).forEach { remove("d:$it") } }
    }

    private fun toTree(f: File, rel: String): Uri? {
        var d = folder?.let { DocumentFile.fromTreeUri(ctx, it) }?.takeIf { it.canWrite() } ?: return null
        val parts = rel.split("/")
        for (p in parts.dropLast(1)) d = d.findFile(p)?.takeIf { it.isDirectory } ?: d.createDirectory(p) ?: return null
        val t = d.createFile(mime(parts.last()), parts.last()) ?: return null
        return write(f, t.uri)
    }

    private fun toDownloads(f: File, rel: String): Uri {
        val dir = rel.substringBeforeLast('/', "")
        val v = ContentValues().apply {
            put(MediaStore.MediaColumns.DISPLAY_NAME, rel.substringAfterLast('/')); put(MediaStore.MediaColumns.MIME_TYPE, mime(rel))
            put(MediaStore.MediaColumns.RELATIVE_PATH, "Download/MG Connect" + if (dir.isEmpty()) "" else "/$dir"); put(MediaStore.MediaColumns.IS_PENDING, 1)
        }
        val u = ctx.contentResolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v) ?: error("depolama yanıt vermedi")
        write(f, u)
        ctx.contentResolver.update(u, ContentValues().apply { put(MediaStore.MediaColumns.IS_PENDING, 0) }, null, null)
        return u
    }

    private fun write(f: File, u: Uri): Uri {
        try {
            val n = ctx.contentResolver.openOutputStream(u, "w")!!.use { o -> f.inputStream().use { it.copyTo(o, 1 shl 20) } }
            check(n == f.length()) { "eksik kopyalandı" }
        } catch (e: Exception) { runCatching { ctx.contentResolver.delete(u, null, null) }; throw e }
        return u
    }

    /** Seçilen dosyaları kopyalamadan, açık dosya olarak çekirdeğe verir. */
    fun items(uris: List<Uri>): JsonArray = buildJsonArray {
        uris.forEach { u ->
            var name = u.lastPathSegment?.substringAfterLast('/') ?: "dosya"
            var time = 0L
            runCatching {
                ctx.contentResolver.query(u, null, null, null, null)?.use { c ->
                    if (c.moveToFirst()) {
                        c.getColumnIndex(OpenableColumns.DISPLAY_NAME).takeIf { it >= 0 }?.let { c.getString(it) }?.let { name = it }
                        c.getColumnIndex("last_modified").takeIf { it >= 0 }?.let { time = c.getLong(it) }
                    }
                }
            }
            val p = runCatching { ctx.contentResolver.openFileDescriptor(u, "r") }.getOrNull()
            val seek = p != null && runCatching { OsConstants.S_ISREG(Os.fstat(p.fileDescriptor).st_mode) && Os.lseek(p.fileDescriptor, 0, OsConstants.SEEK_SET) == 0L }.getOrDefault(false)
            val fd = if (seek) p!!.detachFd() else {
                p?.close()
                // Buluttan akan içerik geri sarılamaz, önce geçici dosyaya alınır. Dosya açıkken silindiği için geride kalmaz.
                val t = File.createTempFile("gonder", null, ctx.cacheDir)
                val s = runCatching { ctx.contentResolver.openInputStream(u) }.getOrNull() ?: throw CoreError("$name okunamadı")
                s.use { i -> t.outputStream().use { i.copyTo(it, 1 shl 20) } }
                ParcelFileDescriptor.open(t, ParcelFileDescriptor.MODE_READ_ONLY).also { t.delete() }.detachFd()
            }
            add(buildJsonObject { put("fd", fd); put("name", name); put("mtime", time) })
        }
    }
}
