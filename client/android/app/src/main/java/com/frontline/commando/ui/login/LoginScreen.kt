package com.frontline.commando.ui.login

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.frontline.commando.FrontlineApp
import com.frontline.commando.ui.components.*
import com.frontline.commando.ui.theme.*

@Composable
fun LoginScreen(
    onLoginSuccess: () -> Unit,
    viewModel: LoginViewModel = viewModel(factory = LoginViewModel.Factory(FrontlineApp.instance.api)),
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    LaunchedEffect(state.isLoggedIn) {
        if (state.isLoggedIn) onLoginSuccess()
    }

    Box(
        modifier = Modifier.fillMaxSize(),
        contentAlignment = Alignment.Center,
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 32.dp)
                .verticalScroll(rememberScrollState()),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Spacer(Modifier.height(48.dp))

            // ─── Title ────────────────────────────────────────────────
            Text(
                text = "\u2694",
                fontSize = 48.sp,
            )
            Spacer(Modifier.height(8.dp))
            Text(
                text = "FRONTLINE\nCOMMANDO",
                fontFamily = FontFamily.Monospace,
                fontSize = 28.sp,
                fontWeight = FontWeight.Bold,
                color = AmberAccent,
                letterSpacing = 6.sp,
                textAlign = TextAlign.Center,
                lineHeight = 32.sp,
            )
            Text(
                text = "DEATH OR SURVIVAL",
                fontFamily = FontFamily.Monospace,
                fontSize = 11.sp,
                letterSpacing = 8.sp,
                color = TextSecondary,
                textAlign = TextAlign.Center,
            )

            Spacer(Modifier.height(40.dp))

            // ─── Form ─────────────────────────────────────────────────
            PanelCard {
                SectionLabel("callsign")
                OutlinedTextField(
                    value = state.username,
                    onValueChange = viewModel::updateUsername,
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    textStyle = LocalTextStyle.current.copy(
                        fontFamily = FontFamily.Monospace,
                        fontSize = 14.sp,
                        letterSpacing = 2.sp,
                    ),
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
                    shape = RoundedCornerShape(4.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = AmberAccent,
                        unfocusedBorderColor = PanelBorder,
                        cursorColor = AmberAccent,
                        focusedTextColor = TextPrimary,
                        unfocusedTextColor = TextPrimary,
                    ),
                )

                Spacer(Modifier.height(12.dp))

                SectionLabel("passphrase")
                OutlinedTextField(
                    value = state.password,
                    onValueChange = viewModel::updatePassword,
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    textStyle = LocalTextStyle.current.copy(
                        fontFamily = FontFamily.Monospace,
                        fontSize = 14.sp,
                    ),
                    keyboardOptions = KeyboardOptions(
                        keyboardType = KeyboardType.Password,
                        imeAction = ImeAction.Done,
                    ),
                    shape = RoundedCornerShape(4.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = AmberAccent,
                        unfocusedBorderColor = PanelBorder,
                        cursorColor = AmberAccent,
                        focusedTextColor = TextPrimary,
                        unfocusedTextColor = TextPrimary,
                    ),
                )

                Spacer(Modifier.height(12.dp))

                SectionLabel("faction")
                val factions = listOf(
                    "iron_wolves" to "Iron Wolves",
                    "shadow_syndicate" to "Shadow Syndicate",
                    "crimson_dawn" to "Crimson Dawn",
                    "unaligned" to "Unaligned",
                )
                var expanded by remember { mutableStateOf(false) }
                ExposedDropdownMenuBox(
                    expanded = expanded,
                    onExpandedChange = { expanded = !expanded },
                ) {
                    OutlinedTextField(
                        value = factions.firstOrNull { it.first == state.faction }?.second ?: "Unaligned",
                        onValueChange = {},
                        readOnly = true,
                        modifier = Modifier
                            .fillMaxWidth()
                            .menuAnchor(),
                        trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded) },
                        singleLine = true,
                        textStyle = LocalTextStyle.current.copy(
                            fontFamily = FontFamily.Monospace,
                            fontSize = 13.sp,
                            letterSpacing = 2.sp,
                        ),
                        shape = RoundedCornerShape(4.dp),
                        colors = OutlinedTextFieldDefaults.colors(
                            focusedBorderColor = AmberAccent,
                            unfocusedBorderColor = PanelBorder,
                            focusedTextColor = TextPrimary,
                            unfocusedTextColor = TextPrimary,
                        ),
                    )
                    ExposedDropdownMenu(
                        expanded = expanded,
                        onDismissRequest = { expanded = false },
                    ) {
                        factions.forEach { (value, label) ->
                            DropdownMenuItem(
                                text = {
                                    Text(
                                        label.uppercase(),
                                        fontFamily = FontFamily.Monospace,
                                        fontSize = 12.sp,
                                        letterSpacing = 2.sp,
                                    )
                                },
                                onClick = {
                                    viewModel.updateFaction(value)
                                    expanded = false
                                },
                            )
                        }
                    }
                }

                Spacer(Modifier.height(20.dp))

                // ─── Buttons ──────────────────────────────────────────
                GameButton(
                    text = "deploy",
                    onClick = viewModel::login,
                    enabled = !state.isLoading,
                )

                Spacer(Modifier.height(8.dp))

                GameButton(
                    text = "enlist",
                    onClick = viewModel::register,
                    enabled = !state.isLoading,
                    secondary = true,
                )

                // ─── Error ────────────────────────────────────────────
                state.error?.let { err ->
                    Spacer(Modifier.height(12.dp))
                    EventLine(text = err, isGood = false)
                }
            }

            Spacer(Modifier.height(48.dp))
        }

        LoadingOverlay(visible = state.isLoading)
    }
}
