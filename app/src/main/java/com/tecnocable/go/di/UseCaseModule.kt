package com.tecnocable.go.di

import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.usecase.LoginUseCase
import com.tecnocable.go.domain.usecase.ObserveSessionUseCase
import com.tecnocable.go.domain.usecase.RequestPlaybackUseCase
import com.tecnocable.go.domain.usecase.ValidateParentalPinUseCase
import com.tecnocable.go.domain.usecase.RestoreSessionUseCase
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent

@Module
@InstallIn(SingletonComponent::class)
object UseCaseModule {
    @Provides fun provideLoginUseCase(repository: AuthRepository) = LoginUseCase(repository)
    @Provides fun provideObserveSessionUseCase(repository: AuthRepository) = ObserveSessionUseCase(repository)
    @Provides fun provideRestoreSessionUseCase(auth: AuthRepository, profiles: ProfileRepository) = RestoreSessionUseCase(auth, profiles)
    @Provides fun provideRequestPlaybackUseCase(repository: PlaybackRepository) = RequestPlaybackUseCase(repository)
    @Provides fun provideValidateParentalPinUseCase(repository: ParentalRepository) = ValidateParentalPinUseCase(repository)
}
