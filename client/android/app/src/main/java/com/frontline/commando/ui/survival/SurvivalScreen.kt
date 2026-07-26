package com.frontline.commando.ui.survival

import androidx.compose.animation.*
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
fun SurvivalScreen(
    onBack: () -> Unit,
    viewModel: SurvivalViewModel = viewModel(factory = SurvivalViewModel.Factory(FrontlineApp.instance.api)),
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(top = 12.dp),
    ) {
        // ─── Top Bar ─────────────────────────────────────────────────
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            TextButton(onClick = onBack) {
                Text(
                    text = "\u2190 BACK TO HQ",
                    fontFamily = FontFamily.Monospace,
                    fontSize = 10.sp,
                    letterSpacing = 2.sp,
                    color = TextSecondary,
                )
            }
            Text(
                text = "SPEC OPS",
                fontFamily = FontFamily.Monospace,
                fontSize = 12.sp,
                letterSpacing = 4.sp,
                color = AmberAccent,
            )
        }

        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp),
        ) {
            Spacer(Modifier.height(16.dp))

            // ─── Status ───────────────────────────────────────────────
            state.state?.let { st ->
                PanelCard {
                    Text(
                        text = if (st.active) {
                            "\u26A1 RUN ACTIVE - WAVE ${st.wave} CLEARED"
                        } else {
                            "\uD83D\uDCA4 NO ACTIVE RUN"
                        },
                        fontFamily = FontFamily.Monospace,
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Bold,
                        color = if (st.active) GreenAccent else TextSecondary,
                        letterSpacing = 2.sp,
                        modifier = Modifier.fillMaxWidth(),
                        textAlign = TextAlign.Center,
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        text = "BEST WAVE: ${st.bestWave}",
                        fontFamily = FontFamily.Monospace,
                        fontSize = 11.sp,
                        letterSpacing = 2.sp,
                        color = TextDim,
                        modifier = Modifier.fillMaxWidth(),
                        textAlign = TextAlign.Center,
                    )
                }

                Spacer(Modifier.height(16.dp))

                // ─── Loadout Selector ─────────────────────────────────
                if (!st.active) {
                    PanelCard {
                        SectionLabel("loadout")

                        val loadouts = listOf(
                            Triple("assault", "ASSAULT", "Balanced firepower"),
                            Triple("stealth", "STEALTH", "Consistent, lower risk"),
                            Triple("demolitions", "DEMOLITIONS", "High damage, high variance"),
                        )

                        loadouts.forEach { (value, label, desc) ->
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(vertical = 4.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                RadioButton(
                                    selected = state.selectedLoadout == value,
                                    onClick = { viewModel.updateLoadout(value) },
                                    colors = RadioButtonDefaults.colors(
                                        selectedColor = AmberAccent,
                                        unselectedColor = PanelBorder,
                                    ),
                                )
                                Column(modifier = Modifier.padding(start = 8.dp)) {
                                    Text(
                                        text = label,
                                        fontFamily = FontFamily.Monospace,
                                        fontSize = 12.sp,
                                        letterSpacing = 2.sp,
                                        color = TextPrimary,
                                    )
                                    Text(
                                        text = desc,
                                        fontFamily = FontFamily.Monospace,
                                        fontSize = 10.sp,
                                        color = TextDim,
                                    )
                                }
                            }
                        }

                        Spacer(Modifier.height(8.dp))
                        GameButton(
                            text = "start run",
                            onClick = viewModel::startRun,
                            enabled = !state.isLoading,
                        )
                    }

                    Spacer(Modifier.height(16.dp))
                } else {
                    // ─── Active Run Controls ──────────────────────────
                    GameButton(
                        text = "hold the next wave",
                        onClick = viewModel::nextWave,
                        enabled = !state.isLoading,
                        color = RedAccent,
                    )
                }
            }

            Spacer(Modifier.height(16.dp))

            // ─── Events Log ────────────────────────────────────────────
            state.events.forEach { event ->
                AnimatedVisibility(
                    visible = true,
                    enter = slideInVertically() + fadeIn(),
                ) {
                    EventLine(text = event.text, isGood = event.isGood)
                }
            }
        }

        state.error?.let { err ->
            EventLine(text = err, isGood = false)
        }
    }
}
