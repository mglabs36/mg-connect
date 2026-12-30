package com.mgconnect.app.ui

import android.content.Context
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Laptop
import androidx.compose.material.icons.rounded.Smartphone
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import java.text.NumberFormat

val Brand = Brush.linearGradient(listOf(Color(0xFF2F62F0), Color(0xFF7A3FF0)))
val BarBrush = Brush.horizontalGradient(listOf(Color(0xFF1FA5FF), Color(0xFF8A4BFF)))
val Good = Color(0xFF2FC896)

private val Dark = darkColorScheme(
    primary = Color(0xFF7DA3FF), onPrimary = Color(0xFF04102E), primaryContainer = Color(0xFF223468), onPrimaryContainer = Color(0xFFDCE5FF), secondary = Color(0xFFB794FF), onSecondary = Color(0xFF1D0A45),
    secondaryContainer = Color(0xFF2A2F4A), onSecondaryContainer = Color(0xFFE3E7FA), background = Color(0xFF0D101B), onBackground = Color(0xFFF1F3FB), surface = Color(0xFF0D101B), onSurface = Color(0xFFF1F3FB),
    surfaceVariant = Color(0xFF20253A), onSurfaceVariant = Color(0xFFA3ABC4), surfaceContainerLowest = Color(0xFF0A0C15), surfaceContainerLow = Color(0xFF161A29), surfaceContainer = Color(0xFF161A29), surfaceContainerHigh = Color(0xFF1C2134),
    surfaceContainerHighest = Color(0xFF252B42), outline = Color(0xFF5B6380), outlineVariant = Color(0xFF282E45), error = Color(0xFFFF8595), onError = Color(0xFF43000D),
)
private val Black = Dark.copy(background = Color.Black, surface = Color.Black, surfaceContainerLowest = Color.Black, surfaceContainerLow = Color(0xFF0C0D12), surfaceContainer = Color(0xFF0C0D12), surfaceContainerHigh = Color(0xFF14151C), surfaceContainerHighest = Color(0xFF1E2029), surfaceVariant = Color(0xFF17181F))
private val Light = lightColorScheme(
    primary = Color(0xFF2B5BE0), onPrimary = Color.White, primaryContainer = Color(0xFFDDE6FF), onPrimaryContainer = Color(0xFF0B235F), secondary = Color(0xFF7038D8), secondaryContainer = Color(0xFFE6E9F6), onSecondaryContainer = Color(0xFF1C2238),
    background = Color(0xFFF4F5FA), onBackground = Color(0xFF141829), surface = Color(0xFFF4F5FA), onSurface = Color(0xFF141829), surfaceVariant = Color(0xFFE9ECF6), onSurfaceVariant = Color(0xFF596179), surfaceContainerLowest = Color.White,
    surfaceContainerLow = Color.White, surfaceContainer = Color.White, surfaceContainerHigh = Color(0xFFFBFBFE), surfaceContainerHighest = Color(0xFFE6E9F4), outline = Color(0xFF7A829B), outlineVariant = Color(0xFFDDE1EE), error = Color(0xFFC4263F),
)

fun themeOf(c: Context) = c.getSharedPreferences("mgc", Context.MODE_PRIVATE).getString("tema", "system") ?: "system"

@Composable
fun isDark(mode: String) = mode == "dark" || mode == "black" || mode == "system" && isSystemInDarkTheme()

@Composable
fun MGTheme(mode: String, content: @Composable () -> Unit) {
    val t = Typography()
    MaterialTheme(
        colorScheme = if (mode == "black") Black else if (isDark(mode)) Dark else Light,
        shapes = Shapes(small = RoundedCornerShape(12.dp), medium = RoundedCornerShape(18.dp), large = RoundedCornerShape(24.dp), extraLarge = RoundedCornerShape(28.dp)),
        typography = t.copy(
            headlineMedium = t.headlineMedium.copy(fontWeight = FontWeight.Bold, letterSpacing = (-.5).sp), titleLarge = t.titleLarge.copy(fontWeight = FontWeight.Bold),
            titleMedium = t.titleMedium.copy(fontWeight = FontWeight.SemiBold), bodyMedium = t.bodyMedium.copy(lineHeight = 20.sp),
        ),
        content = content,
    )
}

fun size(n: Number): String {
    var v = n.toDouble()
    val u = listOf("B", "KB", "MB", "GB", "TB")
    var i = 0
    while (v >= 1000 && i < 4) { v /= 1000; i++ }
    return NumberFormat.getInstance().apply { maximumFractionDigits = if (i > 1 && v < 100) 1 else 0 }.format(v) + " " + u[i]
}
fun eta(s: Double) = when {
    s < 0 || s.isNaN() || s.isInfinite() -> "hesaplanıyor"
    s < 60 -> "${maxOf(1, s.toInt())} sn"
    s < 3600 -> "${(s / 60).toInt()} dk ${(s % 60).toInt()} sn"
    else -> "${(s / 3600).toInt()} sa ${(s % 3600 / 60).toInt()} dk"
}
fun ago(t: Long): String {
    val d = System.currentTimeMillis() / 1000 - t
    return when {
        d < 60 -> "az önce"
        d < 3600 -> "${d / 60} dk önce"
        d < 86400 -> "${d / 3600} sa önce"
        else -> java.text.DateFormat.getDateInstance(java.text.DateFormat.SHORT).format(java.util.Date(t * 1000))
    }
}

@Composable
fun Panel(modifier: Modifier = Modifier, onClick: (() -> Unit)? = null, pad: Dp = 18.dp, content: @Composable ColumnScope.() -> Unit) {
    val m = modifier.fillMaxWidth()
    val c = MaterialTheme.colorScheme.surfaceContainerLow
    val b = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant.copy(alpha = .6f))
    if (onClick != null) Surface(onClick, m, shape = MaterialTheme.shapes.large, color = c, border = b) { Column(Modifier.padding(pad), content = content) }
    else Surface(m, shape = MaterialTheme.shapes.large, color = c, border = b) { Column(Modifier.padding(pad), content = content) }
}

/** Marka geçişli ana düğme */
@Composable
fun MainButton(text: String, modifier: Modifier = Modifier, icon: ImageVector? = null, enabled: Boolean = true, onClick: () -> Unit) {
    Box(
        modifier.clip(RoundedCornerShape(16.dp)).background(Brand, alpha = if (enabled) 1f else .4f).clickable(enabled, role = Role.Button, onClick = onClick).height(52.dp).padding(horizontal = 20.dp),
        contentAlignment = Alignment.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (icon != null) Icon(icon, null, Modifier.size(20.dp), tint = Color.White)
            Text(text, color = Color.White, fontWeight = FontWeight.SemiBold, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

@Composable
fun OsBadge(os: String, on: Boolean, s: Dp = 48.dp) {
    val b = if (on) Brush.verticalGradient(listOf(Color(0xFF3F6BFF).copy(alpha = .28f), Color(0xFFA04BFF).copy(alpha = .28f))) else Brush.verticalGradient(List(2) { MaterialTheme.colorScheme.surfaceContainerHighest })
    Box(Modifier.size(s).clip(RoundedCornerShape(s * .31f)).background(b), contentAlignment = Alignment.Center) {
        Icon(if (os == "linux") Icons.Rounded.Laptop else Icons.Rounded.Smartphone, null, Modifier.size(s * .5f), tint = if (on) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

/** Bağlıyken yayılan halka */
@Composable
fun Pulse(on: Boolean) {
    val c = if (on) Good else MaterialTheme.colorScheme.outline
    val p = if (on) rememberInfiniteTransition(label = "nabiz").animateFloat(0f, 1f, infiniteRepeatable(tween(2200), RepeatMode.Restart), label = "nabiz").value else 0f
    Canvas(Modifier.size(18.dp)) {
        if (on) drawCircle(c.copy(alpha = (1 - p) * .7f), size.minDimension * (.2f + p * .3f), style = Stroke(1.5.dp.toPx()))
        drawCircle(c, size.minDimension * .2f)
    }
}

@Composable
fun ProgressLine(value: Float, active: Boolean, modifier: Modifier = Modifier) {
    val v by animateFloatAsState(value.coerceIn(0f, 1f), tween(260), label = "ilerleme")
    val track = MaterialTheme.colorScheme.surfaceContainerHighest
    Canvas(modifier.fillMaxWidth().height(8.dp)) {
        val r = CornerRadius(size.height / 2)
        drawRoundRect(track, cornerRadius = r)
        if (v > 0) drawRoundRect(BarBrush, size = Size(maxOf(size.height, size.width * v), size.height), cornerRadius = r, alpha = if (active) 1f else .45f)
    }
}

@Composable
fun SwitchRow(title: String, note: String = "", value: Boolean, enabled: Boolean = true, onChange: (Boolean) -> Unit) {
    Row(Modifier.fillMaxWidth().clickable(enabled, role = Role.Switch) { onChange(!value) }.padding(vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f).padding(end = 14.dp)) {
            Text(title, style = MaterialTheme.typography.bodyLarge)
            if (note.isNotEmpty()) Text(note, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Switch(value, null, enabled = enabled)
    }
}

@Composable
fun Dim(t: String, modifier: Modifier = Modifier, lines: Int = Int.MAX_VALUE) = Text(t, modifier, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, maxLines = lines, overflow = TextOverflow.Ellipsis)

@Composable
fun Section(t: String) = Text(t, Modifier.padding(top = 10.dp, bottom = 2.dp), style = MaterialTheme.typography.titleMedium)

@Composable
fun Gap(d: Dp) = Box(Modifier.size(d).width(d))

@Composable
fun Dot(c: Color) = Box(Modifier.size(8.dp).clip(CircleShape).background(c))
