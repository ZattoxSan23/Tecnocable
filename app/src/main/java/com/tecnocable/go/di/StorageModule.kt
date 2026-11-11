package com.tecnocable.go.di

import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.local.PreferencesFavoritesStore
import com.tecnocable.go.data.local.PreferencesSessionStore
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.auth.AndroidKeystoreTokenStore
import com.tecnocable.go.data.remote.auth.ProofInvalidatingTokenStore
import com.tecnocable.go.data.remote.auth.TokenStore
import com.tecnocable.go.data.remote.tv.InMemoryParentalGrantStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileEntryStore
import com.tecnocable.go.data.remote.tv.InMemoryProfileManagementGrantStore
import dagger.Binds
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
abstract class StorageModule {
    @Binds @Singleton abstract fun bindSessionStore(store: PreferencesSessionStore): SessionStore
    @Binds @Singleton abstract fun bindFavoritesStore(store: PreferencesFavoritesStore): FavoritesStore
    companion object {
        @Provides @Singleton fun profileEntryStore(store: AndroidKeystoreTokenStore): InMemoryProfileEntryStore =
            InMemoryProfileEntryStore().also { it.attachSecureStore(store) }

        @Provides @Singleton fun tokenStore(
            store: AndroidKeystoreTokenStore,
            entry: InMemoryProfileEntryStore,
            management: InMemoryProfileManagementGrantStore,
            adult: InMemoryParentalGrantStore,
        ): TokenStore = ProofInvalidatingTokenStore(store, entry, management, adult)
    }
}
