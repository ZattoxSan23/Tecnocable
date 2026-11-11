package com.tecnocable.go.di

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStoreFile
import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.local.PreferencesFavoritesStore
import com.tecnocable.go.data.local.PreferencesSessionStore
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.mock.MockAuthRepository
import com.tecnocable.go.data.mock.MockChannelRepository
import com.tecnocable.go.data.mock.MockFavoritesRepository
import com.tecnocable.go.data.mock.MockParentalRepository
import com.tecnocable.go.data.mock.MockPlaybackRepository
import com.tecnocable.go.data.mock.MockPlaybackSignalsRepository
import com.tecnocable.go.data.mock.MockProfileManagementRepository
import com.tecnocable.go.data.mock.MockProfileRepository
import com.tecnocable.go.data.mock.MockTopMoviesRepository
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import com.tecnocable.go.domain.repository.TopMoviesRepository
import dagger.Binds
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
abstract class MockRepositoryModule {
    @Binds
    @Singleton
    abstract fun bindSessionStore(store: PreferencesSessionStore): SessionStore

    @Binds
    @Singleton
    abstract fun bindFavoritesStore(store: PreferencesFavoritesStore): FavoritesStore

    @Binds
    @Singleton
    abstract fun bindAuthRepository(repository: MockAuthRepository): AuthRepository

    @Binds
    @Singleton
    abstract fun bindChannelRepository(repository: MockChannelRepository): ChannelRepository

    @Binds
    @Singleton
    abstract fun bindProfileRepository(repository: MockProfileRepository): ProfileRepository

    @Binds
    @Singleton
    abstract fun bindProfileManagementRepository(repository: MockProfileManagementRepository): ProfileManagementRepository

    @Binds
    @Singleton
    abstract fun bindTopMoviesRepository(repository: MockTopMoviesRepository): TopMoviesRepository

    @Binds
    @Singleton
    abstract fun bindPlaybackRepository(repository: MockPlaybackRepository): PlaybackRepository

    @Binds @Singleton abstract fun bindPlaybackSignals(repository: MockPlaybackSignalsRepository): PlaybackSignalsRepository

    @Binds
    @Singleton
    abstract fun bindFavoritesRepository(repository: MockFavoritesRepository): FavoritesRepository

    @Binds
    @Singleton
    abstract fun bindParentalRepository(repository: MockParentalRepository): ParentalRepository

    companion object {
        @Provides @Singleton fun trailerTelemetry(): com.tecnocable.go.domain.repository.TrailerTelemetry = com.tecnocable.go.domain.repository.TrailerTelemetry { _, _ -> }
        @Provides
        @Singleton
        fun provideDataStore(@ApplicationContext context: Context): DataStore<Preferences> =
            PreferenceDataStoreFactory.create(
                corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
                produceFile = { context.preferencesDataStoreFile("tecnocable_mock.preferences_pb") },
            )
    }
}
