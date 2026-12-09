package com.tecnocable.go.domain.usecase

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository

class LoginUseCase(private val authRepository: AuthRepository) {
    suspend fun execute(dni: String, password: String): AppResult<Session> {
        val normalizedDni = dni.filterNot(Char::isWhitespace)
        if (normalizedDni.length != 8 || normalizedDni.any { !it.isDigit() }) {
            return AppResult.Failure(AppError.InvalidCredentials)
        }

        return authRepository.login(normalizedDni, password)
    }

    suspend operator fun invoke(dni: String, password: String): AppResult<Session> = execute(dni, password)
}
