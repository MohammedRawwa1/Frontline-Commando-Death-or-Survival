package com.frontline.commando.ui.hub

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.frontline.commando.FrontlineApp
import com.frontline.commando.ui.components.*
import com.frontline.commando.ui.theme.*

@Composable
fun HubScreen(
    onNavigateToCampaign: () -> Unit,
    onNavigateToSurvival: () -> Unit,
    onLogout: () -> Unit,
    viewModel: HubViewModel = viewModel(factory = HubViewModel.Factory(FrontlineApp.instance.api)),
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(20.dp),
    ) {
        // ─── Top Bar ─────────────────────────────────────────────────
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = "\u2694 HQ",
                fontFamily = FontFamily.Monospace,
                fontSize = 14.sp,
                letterSpacing = 3.sp,
                color = AmberAccent,
            )
            TextButton(onClick = {
                viewModel.logout()
                onLogout()
            }) {
                Text(
                    text = "SIGNAL OFF",
                    fontFamily = FontFamily.Monospace,
                    fontSize = 10.sp,
                    letterSpacing = 2.sp,
                    color = TextSecondary,
                )
            }
        }

        Spacer(Modifier.height(16.dp))

        // ─── Player Profile ──────────────────────────────────────────
        state.player?.let { p ->
            PlayerProfileBar(
                callSign = p.username,
                faction = p.faction,
                level = p.level,
                xp = p.xp,
            )
        }

        state.error?.let { err ->
            Spacer(Modifier.height(8.dp))
            EventLine(text = err, isGood = false)
        }

        Spacer(Modifier.height(24.dp))

        // ─── Mission Report ──────────────────────────────────────────
        PanelCard {
            SectionLabel("mission report")
            OutlinedTextField(
                value = state.xpClaim.toString(),
                onValueChange = { viewModel.updateXpClaim(it.toIntOrNull() ?: 0) },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                textStyle = LocalTextStyle.current.copy(
                    fontFamily = FontFamily.Monospace,
                    fontSize = 14.sp,
                ),
            )
            Spacer(Modifier.height(8.dp))
            GameButton(
                text = "report mission",
                onClick = viewModel::reportMission,
                enabled = !state.isLoading,
            )
            state.progressResult?.let { result ->
                Spacer(Modifier.height(4.dp))
                EventLine(
                    text = result,
                    isGood = result.startsWith("Mission"),
                )
            }
        }

        Spacer(Modifier.height(12.dp))

        // ─── Game Mode Buttons ───────────────────────────────────────
        PanelCard {
            SectionLabel("operations")

            GameButton(
                text = "\u2694 campaign",
                onClick = onNavigateToCampaign,
            )
            Spacer(Modifier.height(8.dp))

            GameButton(
                text = "\uD83D\uDC80 spec ops: survival",
                onClick = onNavigateToSurvival,
                secondary = true,
            )
            Spacer(Modifier.height(8.dp))

            GameButton(
                text = "\uD83D\uDD0D find match",
                onClick = viewModel::joinMatchmaking,
                color = GreenAccent,
            )
            state.matchmakingStatus?.let { status ->
                Spacer(Modifier.height(4.dp))
                EventLine(
                    text = status,
                    isGood = status.contains("Contact"),
                )
            }
        }

        Spacer(Modifier.height(24.dp))

        // ─── Faction Emblem ──────────────────────────────────────────
        state.player?.let { p ->
            val emblem = when (p.faction) {
                "iron_wolves" -> "\uD83D\uDC3A IRON WOLVES"
                "shadow_syndicate" -> "\uD83D\uDD76\uFE0F SHADOW SYNDICATE"
                "crimson_dawn" -> "\uD83C\uDF19 CRIMSON DAWN"
                else -> "\u2753 UNALIGNED"
            }
            Text(
                text = emblem,
                fontFamily = FontFamily.Monospace,
                fontSize = 11.sp,
                letterSpacing = 4.sp,
                color = TextDim,
                modifier = Modifier.fillMaxWidth(),
                textAlign = TextAlign.Center,
            )
        }
    }
}
