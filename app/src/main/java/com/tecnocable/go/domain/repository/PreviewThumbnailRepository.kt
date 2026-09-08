package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PreviewThumbnailCue

fun interface PreviewThumbnailRepository {
    suspend fun load(manifestUrl: String): AppResult<List<PreviewThumbnailCue>>
}
