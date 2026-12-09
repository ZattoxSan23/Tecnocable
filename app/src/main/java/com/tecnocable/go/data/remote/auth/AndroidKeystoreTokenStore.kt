package com.tecnocable.go.data.remote.auth

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import dagger.hilt.android.qualifiers.ApplicationContext
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class AndroidKeystoreTokenStore @Inject constructor(
    @ApplicationContext context: Context,
) : TokenStore {
    private val preferences = context.getSharedPreferences(PREFERENCES_NAME, Context.MODE_PRIVATE)

    override suspend fun save(accessToken: String, refreshToken: String) {
        save(accessToken, refreshToken, null)
    }

    override suspend fun save(accessToken: String, refreshToken: String, sessionId: String?) {
        val editor = preferences.edit()
            .putString(ACCESS_TOKEN, encrypt(accessToken))
            .putString(REFRESH_TOKEN, encrypt(refreshToken))
        if (sessionId.isNullOrBlank()) editor.remove(SESSION_ID)
        else editor.putString(SESSION_ID, encrypt(sessionId))
        editor.apply()
    }

    override suspend fun accessToken(): String? = decryptStored(ACCESS_TOKEN)

    override suspend fun refreshToken(): String? = decryptStored(REFRESH_TOKEN)

    override fun sessionId(): String? = decryptStored(SESSION_ID)

    fun saveProfileUnlock(profileId: String, sessionId: String, token: String) {
        if (profileId.isBlank() || sessionId.isBlank() || token.isBlank()) return
        preferences.edit().putString(profileUnlockKey(profileId), encrypt("$sessionId\n$token")).apply()
    }

    fun profileUnlock(profileId: String, sessionId: String): String? {
        if (profileId.isBlank() || sessionId.isBlank()) return null
        val encoded = preferences.getString(profileUnlockKey(profileId), null) ?: return null
        val (storedSessionId, token) = runCatching { decrypt(encoded).split('\n', limit = 2) }
            .getOrNull()?.takeIf { it.size == 2 } ?: run {
                preferences.edit().remove(profileUnlockKey(profileId)).apply()
                return null
            }
        return token.takeIf { storedSessionId == sessionId && token.isNotBlank() }
    }

    fun clearProfileUnlock(profileId: String) {
        preferences.edit().remove(profileUnlockKey(profileId)).apply()
    }

    fun hasProfileUnlock(): Boolean = preferences.all.keys.any { it.startsWith(PROFILE_UNLOCK_PREFIX) }

    fun clearProfileUnlocks() {
        val editor = preferences.edit()
        preferences.all.keys.filter { it.startsWith(PROFILE_UNLOCK_PREFIX) }.forEach { editor.remove(it) }
        editor.apply()
    }

    override suspend fun clear() {
        val editor = preferences.edit().remove(ACCESS_TOKEN).remove(REFRESH_TOKEN).remove(SESSION_ID)
        preferences.all.keys.filter { it.startsWith(PROFILE_UNLOCK_PREFIX) }.forEach { editor.remove(it) }
        editor.apply()
    }

    private fun decryptStored(key: String): String? {
        val encoded = preferences.getString(key, null) ?: return null
        return runCatching { decrypt(encoded) }
            .getOrElse {
                preferences.edit().remove(key).apply()
                null
            }
    }

    private fun encrypt(value: String): String {
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, secretKey())
        val encrypted = cipher.doFinal(value.toByteArray(Charsets.UTF_8))
        val payload = cipher.iv + encrypted
        return Base64.encodeToString(payload, Base64.NO_WRAP)
    }

    private fun decrypt(encoded: String): String {
        val payload = Base64.decode(encoded, Base64.NO_WRAP)
        require(payload.size > IV_BYTES)
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.DECRYPT_MODE, secretKey(), GCMParameterSpec(TAG_BITS, payload.copyOfRange(0, IV_BYTES)))
        return cipher.doFinal(payload.copyOfRange(IV_BYTES, payload.size)).toString(Charsets.UTF_8)
    }

    private fun secretKey(): SecretKey {
        val keyStore = KeyStore.getInstance(KEYSTORE).apply { load(null) }
        (keyStore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE)
        generator.init(
            KeyGenParameterSpec.Builder(
                KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setRandomizedEncryptionRequired(true)
                .build(),
        )
        return generator.generateKey()
    }

    private fun profileUnlockKey(profileId: String): String =
        PROFILE_UNLOCK_PREFIX + Base64.encodeToString(profileId.toByteArray(Charsets.UTF_8), Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING)

    private companion object {
        const val PREFERENCES_NAME = "tecnocable_secure_tokens"
        const val ACCESS_TOKEN = "access_token"
        const val REFRESH_TOKEN = "refresh_token"
        const val SESSION_ID = "session_id"
        const val PROFILE_UNLOCK_PREFIX = "profile_unlock_"
        const val KEYSTORE = "AndroidKeyStore"
        const val KEY_ALIAS = "tecnocable_go_auth_tokens_v1"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val IV_BYTES = 12
        const val TAG_BITS = 128
    }
}
