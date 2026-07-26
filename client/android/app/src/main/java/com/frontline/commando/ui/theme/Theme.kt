package com.frontline.commando.ui.theme

import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

// ─── Palette ────────────────────────────────────────────────────────────
// Tactical / military palette — dark, high-contrast, amber accents

val TacticalBlack = Color(0xFF0D1117)
val PanelDark = Color(0xFF161C26)
val PanelBorder = Color(0xFF2A3444)
val AmberAccent = Color(0xFFE0563A)       // warning / alert / active
val GreenAccent = Color(0xFF4CAF7D)       // survival / mission passed
val RedAccent = Color(0xFFE05A5A)         // casualties / danger
val SteelBlue = Color(0xFF1E88E5)         // intel / data
val TextPrimary = Color(0xFFC9D4E3)
val TextSecondary = Color(0xFF7A8A9E)
val TextDim = Color(0xFF4A5568)
val SurfaceOverlay = Color(0x1AFFFFFF)

private val TacticalColorScheme = darkColorScheme(
    primary = AmberAccent,
    onPrimary = Color.White,
    secondary = GreenAccent,
    onSecondary = Color.White,
    tertiary = SteelBlue,
    background = TacticalBlack,
    onBackground = TextPrimary,
    surface = PanelDark,
    onSurface = TextPrimary,
    surfaceVariant = Color(0xFF1C2533),
    onSurfaceVariant = TextSecondary,
    error = RedAccent,
    onError = Color.White,
    outline = PanelBorder,
)

@Composable
fun FrontlineCommandoTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = TacticalColorScheme,
        typography = Typography(), // defaults; customize per screen if needed
        content = content,
    )
}
