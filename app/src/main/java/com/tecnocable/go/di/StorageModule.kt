package com.tecnocable.go.di

import com.tecnocable.go.data.local.FavoritesStore
import com.tecnocable.go.data.local.PreferencesFavoritesStore
import com.tecnocable.go.data.local.PreferencesSessionStore
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.auth.AndroidKeystoreTokenStore
import com.tecnocable.go.data.remote.auth.TokenStore
import dagger.Binds
import dagger.Module
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
abstract class StorageModule {
    @Binds @Singleton abstract fun bindSessionStore(store: PreferencesSessionStore): SessionStore
    @Binds @Singleton abstract fun bindFavoritesStore(store: PreferencesFavoritesStore): FavoritesStore
    @Binds @Singleton abstract fun bindTokenStore(store: AndroidKeystoreTokenStore): TokenStore
}
