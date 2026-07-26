package com.frontline.commando.auth

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey

/**
 * Access tokens live only in EncryptedSharedPreferences backed by the
 * Android Keystore - never plain SharedPreferences, files, or logs.
 */
class TokenStore(context: Context) {

    private val prefs = EncryptedSharedPreferences.create(
        context,
        "frontline_secure_prefs",
        MasterKey.Builder(context).setKeyScheme(MasterKey.KeyScheme.AES256_GCM).build(),
        EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
        EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
    )

    fun save(token: String) = prefs.edit().putString(KEY, token).apply()

    fun load(): String? = prefs.getString(KEY, null)

    fun clear() = prefs.edit().remove(KEY).apply()

    private companion object {
        const val KEY = "access_token"
    }
}
