package com.mgconnect.app

import android.Manifest
import android.content.ClipboardManager
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.content.IntentCompat
import androidx.core.content.edit
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.str
import com.mgconnect.app.ui.MGTheme
import com.mgconnect.app.ui.Root
import com.mgconnect.app.ui.isDark
import com.mgconnect.app.ui.themeOf
import kotlinx.coroutines.launch
import kotlinx.serialization.json.put

class MainActivity : ComponentActivity() {
    var theme by mutableStateOf("system")
    /** Paylaş menüsünden gelen ve cihaz seçilmesini bekleyen içerik */
    var shared by mutableStateOf<List<Uri>>(emptyList())
    var sharedText by mutableStateOf("")
    var pairLink by mutableStateOf("")
    private val askNotif = registerForActivityResult(ActivityResultContracts.RequestPermission()) { }
    private val askStorage = registerForActivityResult(ActivityResultContracts.RequestPermission()) { if (it) Core.folderChanged() }
    private val clipListener = ClipboardManager.OnPrimaryClipChangedListener { pushClip() }

    override fun onCreate(b: Bundle?) {
        super.onCreate(b)
        theme = themeOf(this)
        if (b == null) read(intent)
        if (Build.VERSION.SDK_INT >= 33 && b == null) askNotif.launch(Manifest.permission.POST_NOTIFICATIONS)
        if (Build.VERSION.SDK_INT == 29 && b == null && checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) != android.content.pm.PackageManager.PERMISSION_GRANTED) askStorage.launch(Manifest.permission.WRITE_EXTERNAL_STORAGE)
        setContent {
            val dark = isDark(theme)
            LaunchedEffect(dark) {
                val s = if (dark) SystemBarStyle.dark(android.graphics.Color.TRANSPARENT) else SystemBarStyle.light(android.graphics.Color.TRANSPARENT, 0x40000000)
                enableEdgeToEdge(s, s)
            }
            MGTheme(theme) { Root(this) }
        }
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                Core.events.collect { if (it.str("type") == "clip") copy(this@MainActivity, it.str("text")) }
            }
        }
    }

    fun pickTheme(t: String) { theme = t; getSharedPreferences("mgc", MODE_PRIVATE).edit { putString("tema", t) } }

    override fun onNewIntent(i: Intent) { super.onNewIntent(i); setIntent(i); read(i) }

    private fun read(i: Intent) {
        when (i.action) {
            Intent.ACTION_SEND -> {
                val u = IntentCompat.getParcelableExtra(i, Intent.EXTRA_STREAM, Uri::class.java)
                if (u != null) shared = listOf(u) else sharedText = i.getStringExtra(Intent.EXTRA_TEXT) ?: ""
            }
            Intent.ACTION_SEND_MULTIPLE -> shared = IntentCompat.getParcelableArrayListExtra(i, Intent.EXTRA_STREAM, Uri::class.java) ?: emptyList()
            Intent.ACTION_VIEW -> i.data?.takeIf { it.scheme == "mgconnect" }?.let { pairLink = it.toString() }
        }
    }

    private fun pushClip() { clip(this)?.let { t -> Core.post("clip.local", true) { put("text", t) } } }

    override fun onStart() {
        super.onStart()
        visible = true
        Core.visible(true)
        ConnService.apply(this)
        Core.post("refresh", true)
    }
    override fun onStop() { visible = false; Core.visible(false); super.onStop() }

    // Android panoyu yalnızca pencere odaktayken okutur
    override fun onWindowFocusChanged(has: Boolean) {
        super.onWindowFocusChanged(has)
        val m = getSystemService(ClipboardManager::class.java)
        m.removePrimaryClipChangedListener(clipListener)
        if (has) {
            m.addPrimaryClipChangedListener(clipListener)
            if (Core.state.value.devices.any { it.connected && it.perms["clipboard"] == true }) pushClip()
        }
    }

    companion object { var visible = false }
}
