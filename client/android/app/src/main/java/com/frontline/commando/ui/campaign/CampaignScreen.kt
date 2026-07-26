package com.frontline.commando.ui.campaign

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

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CampaignScreen(
    onBack: () -> Unit,
    viewModel: CampaignViewModel = viewModel(factory = CampaignViewModel.Factory(FrontlineApp.instance.api)),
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
            Row(verticalAlignment = Alignment.CenterVertically) {
                var showDifficulty by remember { mutableStateOf(false) }
                val difficulties = listOf("recruit", "regular", "hardened", "veteran")
                var selectedDifficulty by remember { mutableStateOf("regular") }

                TextButton(onClick = { showDifficulty = !showDifficulty }) {
                    Text(
                        text = "[${selectedDifficulty.uppercase()}]",
                        fontFamily = FontFamily.Monospace,
                        fontSize = 10.sp,
                        letterSpacing = 2.sp,
                        color = AmberAccent,
                    )
                }
                DropdownMenu(
                    expanded = showDifficulty,
                    onDismissRequest = { showDifficulty = false },
                ) {
                    difficulties.forEach { diff ->
                        DropdownMenuItem(
                            text = {
                                Text(
                                    diff.uppercase(),
                                    fontFamily = FontFamily.Monospace,
                                    fontSize = 12.sp,
                                )
                            },
                            onClick = {
                                selectedDifficulty = diff
                                showDifficulty = false
                            },
                        )
                    }
                }

                TextButton(onClick = { viewModel.restart(selectedDifficulty) }) {
                    Text(
                        text = "RESTART",
                        fontFamily = FontFamily.Monospace,
                        fontSize = 10.sp,
                        letterSpacing = 2.sp,
                        color = RedAccent,
                    )
                }
            }
        }

        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp),
        ) {
            state.story?.let { st ->
                // ─── Act Header ──────────────────────────────────────────
                Text(
                    text = (st.act + "  [${st.difficulty.uppercase()}]"),
                    fontFamily = FontFamily.Monospace,
                    fontSize = 10.sp,
                    letterSpacing = 3.sp,
                    color = AmberAccent,
                )

                Spacer(Modifier.height(4.dp))

                // ─── Title ──────────────────────────────────────────────
                Text(
                    text = st.title.uppercase(),
                    fontFamily = FontFamily.Monospace,
                    fontSize = 22.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 4.sp,
                    color = TextPrimary,
                )

                Spacer(Modifier.height(8.dp))

                // ─── Squad + Intel row ──────────────────────────────────
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    SquadDisplay(alive = st.squad)
                    IntelCounter(collected = st.intel, total = st.intelTotal)
                }

                Spacer(Modifier.height(12.dp))

                // ─── Briefing with typewriter effect ────────────────────
                var displayedText by remember(st.title, st.act) {
                    mutableStateOf("")
                }
                LaunchedEffect(st.title, st.act) {
                    displayedText = ""
                    st.briefing.forEachIndexed { index, _ ->
                        displayedText = st.briefing.substring(0, index + 1)
                        kotlinx.coroutines.delay(18) // 18ms/char balances readability + perf
                    }
                }
                Text(
                    text = displayedText,
                    fontFamily = FontFamily.Monospace,
                    fontSize = 13.sp,
                    lineHeight = 22.sp,
                    color = TextPrimary,
                )

                Spacer(Modifier.height(16.dp))

                // ─── Timer ─────────────────────────────────────────────
                if (st.timedMs > 0 && !st.ended) {
                    CountdownBar(
                        totalMs = st.timedMs,
                        onExpired = { viewModel.choose("timeout") },
                    )
                    Spacer(Modifier.height(8.dp))
                }

                // ─── Choices or Ending ──────────────────────────────────
                if (st.ended) {
                    PanelCard {
                        Text(
                            text = "ENDING: ${st.ending.uppercase()}",
                            fontFamily = FontFamily.Monospace,
                            fontSize = 14.sp,
                            fontWeight = FontWeight.Bold,
                            color = when (st.ending) {
                                "survival" -> GreenAccent
                                "pyrrhic" -> AmberAccent
                                "death" -> RedAccent
                                else -> TextPrimary
                            },
                            letterSpacing = 3.sp,
                            modifier = Modifier.fillMaxWidth(),
                            textAlign = TextAlign.Center,
                        )
                        Spacer(Modifier.height(8.dp))
                        GameButton(
                            text = "play again",
                            onClick = { viewModel.restart("regular") },
                        )
                    }
                } else {
                    st.choices.forEach { choice ->
                        GameButton(
                            text = if (choice.locked && choice.minLevel > 1) {
                                "${choice.label} [LVL ${choice.minLevel}]"
                            } else {
                                choice.label
                            },
                            onClick = { viewModel.choose(choice.id) },
                            enabled = !choice.locked && !state.isChoosing,
                            secondary = !choice.locked,
                        )
                        Spacer(Modifier.height(6.dp))
                    }
                }
            }

            // ─── Events Log ────────────────────────────────────────────
            state.events.forEach { event ->
                AnimatedVisibility(
                    visible = true,
                    enter = slideInVertically() + fadeIn(),
                ) {
                    EventLine(text = event.text, isGood = event.isGain)
                }
            }
        }

        state.error?.let { err ->
            EventLine(text = err, isGood = false)
        }
    }
}
