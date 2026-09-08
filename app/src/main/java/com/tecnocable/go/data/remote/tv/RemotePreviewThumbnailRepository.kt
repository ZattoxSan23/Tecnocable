package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.PreviewThumbnailCue
import com.tecnocable.go.domain.repository.PreviewThumbnailRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException

class RemotePreviewThumbnailRepository @Inject constructor(
    private val loader: PreviewManifestLoader,
) : PreviewThumbnailRepository {
    override suspend fun load(manifestUrl: String): AppResult<List<PreviewThumbnailCue>> = try {
        AppResult.Success(loader.load(manifestUrl))
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }
}
