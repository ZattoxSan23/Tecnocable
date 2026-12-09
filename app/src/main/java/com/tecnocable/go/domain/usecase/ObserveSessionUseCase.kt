package com.tecnocable.go.domain.usecase

import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.repository.AuthRepository
import kotlinx.coroutines.flow.Flow

class ObserveSessionUseCase(private val authRepository: AuthRepository) {
    fun execute(): Flow<Session?> = authRepository.observeSession()

    operator fun invoke(): Flow<Session?> = execute()
}
