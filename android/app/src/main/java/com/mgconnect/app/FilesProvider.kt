package com.mgconnect.app

import android.database.Cursor
import android.database.MatrixCursor
import android.os.CancellationSignal
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract
import android.provider.DocumentsContract.Document
import android.provider.DocumentsContract.Root
import android.provider.DocumentsProvider
import android.webkit.MimeTypeMap
import com.mgconnect.app.core.Core
import java.io.File
import java.io.FileNotFoundException

/** Eşitleme klasörünü telefonun Dosyalar uygulamasında "MG Connect" olarak gösterir. */
class FilesProvider : DocumentsProvider() {
    private val root get() = (Core.syncDir ?: File(context!!.getExternalFilesDir(null) ?: context!!.filesDir, "Eşitleme")).apply { mkdirs() }.canonicalFile
    private val rootCols = arrayOf(Root.COLUMN_ROOT_ID, Root.COLUMN_DOCUMENT_ID, Root.COLUMN_TITLE, Root.COLUMN_SUMMARY, Root.COLUMN_ICON, Root.COLUMN_FLAGS, Root.COLUMN_AVAILABLE_BYTES)
    private val docCols = arrayOf(Document.COLUMN_DOCUMENT_ID, Document.COLUMN_DISPLAY_NAME, Document.COLUMN_MIME_TYPE, Document.COLUMN_SIZE, Document.COLUMN_LAST_MODIFIED, Document.COLUMN_FLAGS)
    override fun onCreate() = true

    private fun open(id: String): File {
        val f = File(root, id.removePrefix("kok/")).canonicalFile
        if (f != root && !f.path.startsWith(root.path + File.separator)) throw FileNotFoundException(id)
        return f
    }
    private fun id(f: File) = "kok/" + f.canonicalFile.relativeTo(root).path
    private fun mime(f: File) = if (f.isDirectory) Document.MIME_TYPE_DIR else MimeTypeMap.getSingleton().getMimeTypeFromExtension(f.extension.lowercase()) ?: "application/octet-stream"
    private fun children(d: String) = DocumentsContract.buildChildDocumentsUri(context!!.packageName + ".dosyalar", d)
    private fun changed(f: File) = context!!.contentResolver.notifyChange(children(id(f)), null)

    private fun add(c: MatrixCursor, f: File) {
        c.newRow().add(Document.COLUMN_DOCUMENT_ID, id(f)).add(Document.COLUMN_DISPLAY_NAME, if (f == root) "MG Connect" else f.name).add(Document.COLUMN_MIME_TYPE, mime(f)).add(Document.COLUMN_SIZE, f.length())
            .add(Document.COLUMN_LAST_MODIFIED, f.lastModified())
            .add(Document.COLUMN_FLAGS, Document.FLAG_SUPPORTS_DELETE or Document.FLAG_SUPPORTS_RENAME or if (f.isDirectory) Document.FLAG_DIR_SUPPORTS_CREATE else Document.FLAG_SUPPORTS_WRITE)
    }

    override fun queryRoots(p: Array<out String>?): Cursor = MatrixCursor(p ?: rootCols).apply {
        newRow().add(Root.COLUMN_ROOT_ID, "kok").add(Root.COLUMN_DOCUMENT_ID, "kok/").add(Root.COLUMN_TITLE, "MG Connect").add(Root.COLUMN_SUMMARY, "Eşitleme klasörü").add(Root.COLUMN_ICON, R.mipmap.ic_launcher)
            .add(Root.COLUMN_FLAGS, Root.FLAG_SUPPORTS_CREATE or Root.FLAG_LOCAL_ONLY or Root.FLAG_SUPPORTS_IS_CHILD).add(Root.COLUMN_AVAILABLE_BYTES, root.usableSpace)
    }
    override fun queryDocument(d: String, p: Array<out String>?): Cursor = MatrixCursor(p ?: docCols).also { add(it, open(d)) }
    override fun queryChildDocuments(d: String, p: Array<out String>?, s: String?): Cursor = MatrixCursor(p ?: docCols).also { c ->
        open(d).listFiles()?.filter { !it.name.startsWith(".mg") }?.forEach { add(c, it) }
        c.setNotificationUri(context!!.contentResolver, children(d))
    }
    override fun isChildDocument(parent: String, d: String) = open(d).path.startsWith(open(parent).path + File.separator)
    override fun openDocument(d: String, mode: String, s: CancellationSignal?): ParcelFileDescriptor = ParcelFileDescriptor.open(open(d), ParcelFileDescriptor.parseMode(mode))
    override fun createDocument(parent: String, mime: String, name: String): String {
        val dir = open(parent)
        val n = name.replace('/', '_')
        var f = File(dir, n)
        var i = 1
        while (f.exists()) f = File(dir, n.substringBeforeLast('.') + " (${i++})" + if ('.' in n) "." + n.substringAfterLast('.') else "")
        if (!(if (mime == Document.MIME_TYPE_DIR) f.mkdir() else f.createNewFile())) throw FileNotFoundException(name)
        changed(dir)
        return id(f)
    }
    override fun deleteDocument(d: String) {
        val f = open(d)
        if (f == root || !f.deleteRecursively()) throw FileNotFoundException(d)
        changed(f.parentFile!!)
    }
    override fun renameDocument(d: String, name: String): String {
        val f = open(d)
        val t = File(f.parentFile, name.replace('/', '_'))
        if (f == root || t.exists() || !f.renameTo(t)) throw FileNotFoundException(name)
        changed(t.parentFile!!)
        return id(t)
    }
}
