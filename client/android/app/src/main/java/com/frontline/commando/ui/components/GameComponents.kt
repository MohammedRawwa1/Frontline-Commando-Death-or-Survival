package com.frontline.commando.ui.components

import androidx.compose.animation.core.*
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.frontline.commando.ui.theme.*

// ─── GameButton ───────────────────────────────────────────────────────

@Composable
fun GameButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    color: Color = AmberAccent,
    secondary: Boolean = false,
) {
    val containerColor = if (secondary) PanelBorder else color
    val contentColor = if (secondary) TextPrimary else Color.White

    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = modifier
            .fillMaxWidth()
            .height(52.dp),
        shape = RoundedCornerShape(4.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = containerColor,
            contentColor = contentColor,
            disabledContainerColor = PanelBorder.copy(alpha = 0.5f),
            disabledContentColor = TextDim,
        ),
        elevation = ButtonDefaults.buttonElevation(defaultElevation = 0.dp),
    ) {
        Text(
            text = text.uppercase(),
            fontFamily = FontFamily.Monospace,
            fontSize = 13.sp,
            letterSpacing = 2.sp,
            fontWeight = FontWeight.Bold,
        )
    }
}

// ─── Panel Card ───────────────────────────────────────────────────────

@Composable
fun PanelCard(
    modifier: Modifier = Modifier,
    content: @Composable ColumnScope.() -> Unit,
) {
    Surface(
        modifier = modifier
            .fillMaxWidth()
            .border(1.dp, PanelBorder, RoundedCornerShape(6.dp)),
        shape = RoundedCornerShape(6.dp),
        color = PanelDark,
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            content = content,
        )
    }
}

// ─── Section Label ───────────────────────────────────────────────────

@Composable
fun SectionLabel(text: String) {
    Text(
        text = text.uppercase(),
        fontFamily = FontFamily.Monospace,
        fontSize = 11.sp,
        letterSpacing = 2.sp,
        color = TextSecondary,
        modifier = Modifier.padding(bottom = 6.dp),
    )
}

// ─── Status Value ─────────────────────────────────────────────────────

@Composable
fun StatusValue(text: String, color: Color = TextPrimary) {
    Text(
        text = text,
        fontFamily = FontFamily.Monospace,
        fontSize = 14.sp,
        letterSpacing = 1.sp,
        color = color,
    )
}

// ─── Player Profile Bar ──────────────────────────────────────────────

@Composable
fun PlayerProfileBar(
    callSign: String,
    faction: String,
    level: Int,
    xp: Int,
    modifier: Modifier = Modifier,
) {
    PanelCard(modifier) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column {
                Text(
                    text = callSign.uppercase(),
                    fontFamily = FontFamily.Monospace,
                    fontSize = 16.sp,
                    fontWeight = FontWeight.Bold,
                    color = AmberAccent,
                    letterSpacing = 3.sp,
                )
                Text(
                    text = faction.replace("_", " ").uppercase(),
                    fontFamily = FontFamily.Monospace,
                    fontSize = 10.sp,
                    letterSpacing = 2.sp,
                    color = TextSecondary,
                )
            }
            Column(horizontalAlignment = Alignment.End) {
                Text(
                    text = "LVL $level",
                    fontFamily = FontFamily.Monospace,
                    fontSize = 20.sp,
                    fontWeight = FontWeight.Bold,
                    color = GreenAccent,
                )
                Text(
                    text = "$xp XP",
                    fontFamily = FontFamily.Monospace,
                    fontSize = 11.sp,
                    color = TextSecondary,
                )
            }
        }
        // XP progress bar
        Spacer(Modifier.height(8.dp))
        val progress = (xp % 1000) / 1000f
        LinearProgressIndicator(
            progress = { progress },
            modifier = Modifier
                .fillMaxWidth()
                .height(4.dp),
            color = AmberAccent,
            trackColor = PanelBorder,
        )
    }
}

// ─── Squad Display ───────────────────────────────────────────────────

@Composable
fun SquadDisplay(
    alive: List<String>,
    modifier: Modifier = Modifier,
) {
    val roster = listOf("ghost", "viper", "doc")
    Row(
        modifier = modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceEvenly,
    ) {
        roster.forEach { name ->
            val isAlive = alive.contains(name)
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                Text(
                    text = when (name) {
                        "ghost" -> "\uD83D\uDC7B"
                        "viper" -> "\uD83D\uDC0D"
                        "doc" -> "\u2695\uFE0F"
                        else -> "?"
                    },
                    fontSize = 24.sp,
                    modifier = Modifier.alpha(if (isAlive) 1f else 0.35f),
                )
                Text(
                    text = name.uppercase(),
                    fontFamily = FontFamily.Monospace,
                    fontSize = 10.sp,
                    letterSpacing = 2.sp,
                    color = if (isAlive) TextPrimary else RedAccent,
                )
            }
        }
    }
}

// ─── Countdown Timer Bar ─────────────────────────────────────────────

@Composable
fun CountdownBar(
    totalMs: Int,
    onExpired: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val animatable = remember { Animatable(1f) }
    var expired by remember { mutableStateOf(false) }

    LaunchedEffect(totalMs) {
        expired = false
        animatable.snapTo(1f)
        animatable.animateTo(
            targetValue = 0f,
            animationSpec = tween(
                durationMillis = totalMs,
                easing = LinearEasing,
            ),
        )
        if (!expired) {
            expired = true
            onExpired()
        }
    }

    val barColor = when {
        animatable.value > 0.5f -> GreenAccent
        animatable.value > 0.25f -> AmberAccent
        else -> RedAccent
    }

    Column(modifier) {
        LinearProgressIndicator(
            progress = { animatable.value },
            modifier = Modifier
                .fillMaxWidth()
                .height(6.dp),
            color = barColor,
            trackColor = PanelBorder,
        )
        Text(
            text = "${(totalMs * animatable.value / 1000).toInt()}s",
            fontFamily = FontFamily.Monospace,
            fontSize = 10.sp,
            color = TextDim,
            modifier = Modifier
                .fillMaxWidth()
                .padding(top = 2.dp),
            textAlign = TextAlign.End,
        )
    }
}

// ─── Loading Overlay ─────────────────────────────────────────────────

@Composable
fun LoadingOverlay(visible: Boolean) {
    if (visible) {
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(TacticalBlack.copy(alpha = 0.7f)),
            contentAlignment = Alignment.Center,
        ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                CircularProgressIndicator(
                    color = AmberAccent,
                    strokeWidth = 3.dp,
                )
                Spacer(Modifier.height(12.dp))
                Text(
                    text = "TRANSMITTING...",
                    fontFamily = FontFamily.Monospace,
                    fontSize = 11.sp,
                    letterSpacing = 3.sp,
                    color = TextSecondary,
                )
            }
        }
    }
}

// ─── Intel Counter ───────────────────────────────────────────────────

@Composable
fun IntelCounter(collected: Int, total: Int) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Text(
            text = "\uD83D\uDCE1",
            fontSize = 14.sp,
        )
        Spacer(Modifier.width(6.dp))
        Text(
            text = "INTEL $collected/$total",
            fontFamily = FontFamily.Monospace,
            fontSize = 11.sp,
            letterSpacing = 2.sp,
            color = SteelBlue,
        )
    }
}

// ─── Event Log Line ──────────────────────────────────────────────────

@Composable
fun EventLine(text: String, isGood: Boolean = false) {
    Text(
        text = "\u26A0 $text",
        fontFamily = FontFamily.Monospace,
        fontSize = 12.sp,
        color = if (isGood) GreenAccent else RedAccent,
        letterSpacing = 1.sp,
        modifier = Modifier.padding(vertical = 2.dp),
    )
}
