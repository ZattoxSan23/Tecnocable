package com.tecnocable.go.domain.repository

import kotlinx.coroutines.flow.Flow

interface CatalogUpdatesRepository {
    fun observeChanges(): Flow<Unit>
}
