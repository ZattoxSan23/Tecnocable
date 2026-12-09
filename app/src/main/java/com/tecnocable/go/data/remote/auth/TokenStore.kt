package com.tecnocable.go.data.remote.auth

interface TokenStore {
    suspend fun save(accessToken: String, refreshToken: String)
    suspend fun save(accessToken: String, refreshToken: String, sessionId: String?) {
        save(accessToken, refreshToken)
    }
    suspend fun accessToken(): String?
    suspend fun refreshToken(): String?
    fun sessionId(): String? = null
    suspend fun clear()
}
