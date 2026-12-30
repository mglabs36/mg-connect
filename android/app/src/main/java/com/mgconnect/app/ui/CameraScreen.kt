package com.mgconnect.app.ui

import android.Manifest
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Matrix
import android.view.WindowManager
import androidx.activity.compose.BackHandler
import androidx.activity.compose.LocalActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageAnalysis
import androidx.camera.core.Preview
import androidx.camera.core.resolutionselector.ResolutionSelector
import androidx.camera.core.resolutionselector.ResolutionStrategy
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.lifecycle.awaitInstance
import androidx.camera.view.PreviewView
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.mgconnect.app.core.Core
import com.mgconnect.app.core.CoreError
import com.mgconnect.app.core.Device
import com.mgconnect.app.core.Native
import com.mgconnect.app.core.str
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put
import java.io.ByteArrayOutputStream
import java.util.concurrent.Executors

/** Kamerayı bilgisayarda canlı gösterir. Görüntü yalnızca bu ekran açıkken gider. */
@Composable
fun CameraScreen(d: Device, close: () -> Unit) {
    val c = LocalContext.current
    val owner = LocalLifecycleOwner.current
    val act = LocalActivity.current
    var ok by remember { mutableStateOf(c.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) }
    var id by remember { mutableStateOf("") }
    var front by remember { mutableStateOf(false) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { if (it) ok = true else { Core.toasts.tryEmit("Kamera izni verilmedi"); close() } }
    val view = remember { PreviewView(c) }
    val exec = remember { Executors.newSingleThreadExecutor() }
    BackHandler { close() }
    LaunchedEffect(Unit) { if (!ok) ask.launch(Manifest.permission.CAMERA) }
    LaunchedEffect(ok) { if (ok) try { id = Core.call("stream.open") { put("device", d.id) }.jsonPrimitive.content } catch (e: CoreError) { Core.toasts.tryEmit(e.message ?: ""); close() } }
    LaunchedEffect(id) { if (id.isNotEmpty()) Core.events.collect { if (it.str("type") == "camera.end" && it.str("stream") == id) close() } }
    LaunchedEffect(id, front) {
        if (id.isEmpty()) return@LaunchedEffect
        val key = id.toByteArray()
        val p = ProcessCameraProvider.awaitInstance(c)
        val pre = Preview.Builder().build().apply { surfaceProvider = view.surfaceProvider }
        val an = ImageAnalysis.Builder().setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST)
            .setResolutionSelector(ResolutionSelector.Builder().setResolutionStrategy(ResolutionStrategy(android.util.Size(1280, 720), ResolutionStrategy.FALLBACK_RULE_CLOSEST_LOWER_THEN_HIGHER)).build()).build()
        var last = 0L
        an.setAnalyzer(exec) { img ->
            img.use {
                val now = System.nanoTime()
                if (now - last < 45_000_000) return@use // en çok 22 kare/sn
                last = now
                var b = it.toBitmap()
                val r = it.imageInfo.rotationDegrees
                if (r != 0) b = Bitmap.createBitmap(b, 0, 0, b.width, b.height, Matrix().apply { postRotate(r.toFloat()) }, true)
                val o = ByteArrayOutputStream(200_000)
                b.compress(Bitmap.CompressFormat.JPEG, 70, o)
                Native.sendFrame(key, o.toByteArray())
            }
        }
        try {
            p.unbindAll()
            p.bindToLifecycle(owner, if (front) CameraSelector.DEFAULT_FRONT_CAMERA else CameraSelector.DEFAULT_BACK_CAMERA, pre, an)
        } catch (e: Exception) { Core.toasts.tryEmit("Kamera açılamadı: ${e.message}"); close() }
    }
    DisposableEffect(Unit) {
        act?.window?.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        onDispose {
            act?.window?.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            runCatching { ProcessCameraProvider.getInstance(c).get().unbindAll() }
            exec.shutdown()
            if (id.isNotEmpty()) Core.post("stream.close", true) { put("id", id) }
        }
    }
    Box(Modifier.fillMaxSize().background(Color.Black)) {
        AndroidView({ view }, Modifier.fillMaxSize())
        Text("${d.name} üzerinde gösteriliyor", Modifier.align(Alignment.TopCenter).statusBarsPadding().padding(12.dp).clip(RoundedCornerShape(12.dp)).background(Color(0xAA000000)).padding(horizontal = 14.dp, vertical = 8.dp), color = Color.White)
        Row(Modifier.align(Alignment.BottomCenter).navigationBarsPadding().padding(24.dp), Arrangement.spacedBy(12.dp)) { FilledTonalButton({ front = !front }) { Text("Kamerayı çevir") }; FilledTonalButton(close) { Text("Durdur") } }
    }
}
