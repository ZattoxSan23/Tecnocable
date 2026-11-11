package com.tecnocable.go.di

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStoreFile
import com.tecnocable.go.BuildConfig
import com.tecnocable.go.data.remote.auth.AuthRemoteDataSource
import com.tecnocable.go.data.remote.auth.RemoteAuthRepository
import com.tecnocable.go.data.remote.auth.RemoteDeviceAuthorizationRepository
import com.tecnocable.go.data.remote.auth.RetrofitAuthRemoteDataSource
import com.tecnocable.go.data.remote.auth.TecnocableGoAuthApi
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import com.tecnocable.go.data.remote.tv.LocalFavoritesRepository
import com.tecnocable.go.data.remote.tv.RemoteChannelRepository
import com.tecnocable.go.data.remote.tv.RemoteCatalogUpdatesRepository
import com.tecnocable.go.data.remote.tv.RemoteAdvertisingRepository
import com.tecnocable.go.data.remote.tv.RemotePlaybackSignalsRepository
import com.tecnocable.go.data.remote.tv.PlaybackSignalsApi
import com.tecnocable.go.data.remote.tv.RemoteMovieRepository
import com.tecnocable.go.data.remote.tv.RemotePlaybackProgressRepository
import com.tecnocable.go.data.remote.tv.RemotePlaybackRepository
import com.tecnocable.go.data.remote.tv.RemoteParentalRepository
import com.tecnocable.go.data.remote.tv.RemoteProfileManagementRepository
import com.tecnocable.go.data.remote.tv.RemotePreviewThumbnailRepository
import com.tecnocable.go.data.remote.tv.HttpPreviewManifestLoader
import com.tecnocable.go.data.remote.tv.PreviewManifestLoader
import com.tecnocable.go.data.remote.tv.RemoteProfileRepository
import com.tecnocable.go.data.remote.tv.RemoteSeriesRepository
import com.tecnocable.go.data.remote.tv.RemoteTopMoviesRepository
import com.tecnocable.go.data.remote.tv.RetrofitTvRemoteDataSource
import com.tecnocable.go.data.remote.tv.TecnocableGoTvApi
import com.tecnocable.go.data.remote.tv.TvRemoteDataSource
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.repository.AdvertisingRepository
import com.tecnocable.go.domain.repository.PlaybackSignalsRepository
import com.tecnocable.go.domain.repository.DeviceAuthorizationRepository
import com.tecnocable.go.domain.repository.FavoritesRepository
import com.tecnocable.go.domain.repository.ChannelRepository
import com.tecnocable.go.domain.repository.CatalogUpdatesRepository
import com.tecnocable.go.domain.repository.MovieRepository
import com.tecnocable.go.domain.repository.PlaybackProgressRepository
import com.tecnocable.go.domain.repository.ParentalRepository
import com.tecnocable.go.domain.repository.PlaybackRepository
import com.tecnocable.go.domain.repository.PreviewThumbnailRepository
import com.tecnocable.go.domain.repository.ProfileRepository
import com.tecnocable.go.domain.repository.ProfileManagementRepository
import com.tecnocable.go.domain.repository.SeriesRepository
import com.tecnocable.go.domain.repository.TopMoviesRepository
import dagger.Binds
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.HttpUrl.Companion.toHttpUrl
import com.tecnocable.go.data.remote.auth.SessionAuthenticator
import com.tecnocable.go.data.local.SessionStore
import okhttp3.logging.HttpLoggingInterceptor
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

@Module
@InstallIn(SingletonComponent::class)
abstract class RemoteRepositoryModule {
	@Binds @Singleton abstract fun bindAdvertising(repository: RemoteAdvertisingRepository): AdvertisingRepository
    @Binds @Singleton abstract fun bindTrailerTelemetry(repository: com.tecnocable.go.data.remote.tv.RemoteTrailerTelemetry): com.tecnocable.go.domain.repository.TrailerTelemetry
    @Binds @Singleton abstract fun bindPlaybackSignals(repository: RemotePlaybackSignalsRepository): PlaybackSignalsRepository
    @Binds @Singleton abstract fun bindAuth(repository: RemoteAuthRepository): AuthRepository
    @Binds @Singleton abstract fun bindDeviceAuthorization(repository: RemoteDeviceAuthorizationRepository): DeviceAuthorizationRepository
    @Binds @Singleton abstract fun bindChannels(repository: RemoteChannelRepository): ChannelRepository
    @Binds @Singleton abstract fun bindCatalogUpdates(repository: RemoteCatalogUpdatesRepository): CatalogUpdatesRepository
    @Binds @Singleton abstract fun bindMovies(repository: RemoteMovieRepository): MovieRepository
    @Binds @Singleton abstract fun bindSeries(repository: RemoteSeriesRepository): SeriesRepository
    @Binds @Singleton abstract fun bindProfiles(repository: RemoteProfileRepository): ProfileRepository
    @Binds @Singleton abstract fun bindProfileManagement(repository: RemoteProfileManagementRepository): ProfileManagementRepository
    @Binds @Singleton abstract fun bindTopMovies(repository: RemoteTopMoviesRepository): TopMoviesRepository
    @Binds @Singleton abstract fun bindPlayback(repository: RemotePlaybackRepository): PlaybackRepository
    @Binds @Singleton abstract fun bindPreviewThumbnails(repository: RemotePreviewThumbnailRepository): PreviewThumbnailRepository
    @Binds @Singleton abstract fun bindPreviewManifestLoader(loader: HttpPreviewManifestLoader): PreviewManifestLoader
    @Binds @Singleton abstract fun bindPlaybackProgress(repository: RemotePlaybackProgressRepository): PlaybackProgressRepository
    @Binds @Singleton abstract fun bindFavorites(repository: LocalFavoritesRepository): FavoritesRepository
    @Binds @Singleton abstract fun bindParental(repository: RemoteParentalRepository): ParentalRepository

    companion object {
        @Provides @Singleton fun dataStore(@ApplicationContext context: Context): DataStore<Preferences> = PreferenceDataStoreFactory.create(
            corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
            produceFile = { context.preferencesDataStoreFile("tecnocable_go.preferences_pb") },
        )
        @Provides @Singleton fun json() = Json { ignoreUnknownKeys = true; explicitNulls = false }
        @Provides @Singleton fun httpClient(entry: InMemoryProfileEntryStore, tokens: TokenStore, json: Json, sessions: SessionStore): OkHttpClient = OkHttpClient.Builder().apply {
            authenticator(SessionAuthenticator(tokens, json, BuildConfig.API_BASE_URL.toHttpUrl(), sessions))
            addInterceptor { chain ->
                val request = chain.request()
                val profileId = request.header("X-Profile-ID")
                val token = profileId?.let { id -> tokens.sessionId()?.let { sessionId -> entry.tokenFor(id, sessionId) } }
                chain.proceed(if (token == null) request else request.newBuilder().header("X-Profile-Unlock", token).build())
            }
            if (BuildConfig.DEBUG) addInterceptor(HttpLoggingInterceptor().setLevel(HttpLoggingInterceptor.Level.BASIC))
        }.build()
        @Provides @Singleton fun retrofit(client: OkHttpClient, json: Json): Retrofit = Retrofit.Builder()
            .baseUrl(BuildConfig.API_BASE_URL)
            .client(client)
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
        @Provides fun authApi(retrofit: Retrofit): TecnocableGoAuthApi = retrofit.create(TecnocableGoAuthApi::class.java)
        @Provides fun tvApi(retrofit: Retrofit): TecnocableGoTvApi = retrofit.create(TecnocableGoTvApi::class.java)
        @Provides fun playbackSignalsApi(retrofit: Retrofit): PlaybackSignalsApi = retrofit.create(PlaybackSignalsApi::class.java)
        @Provides @Singleton fun authRemote(api: TecnocableGoAuthApi, json: Json): AuthRemoteDataSource = RetrofitAuthRemoteDataSource(api, json)
        @Provides @Singleton fun tvRemote(api: TecnocableGoTvApi, tokens: TokenStore, json: Json, grants: InMemoryParentalGrantStore, entry: InMemoryProfileEntryStore, management: InMemoryProfileManagementGrantStore): TvRemoteDataSource = RetrofitTvRemoteDataSource(api, tokens, json, grants, entry, management)
    }
}
