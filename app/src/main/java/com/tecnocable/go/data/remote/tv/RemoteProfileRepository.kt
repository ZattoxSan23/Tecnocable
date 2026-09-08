package com.tecnocable.go.data.remote.tv

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.data.local.SessionStore
import com.tecnocable.go.data.remote.RemoteApiException
import com.tecnocable.go.data.remote.auth.ProfileDto
import com.tecnocable.go.domain.model.Profile
import com.tecnocable.go.domain.model.ProfileType
import com.tecnocable.go.domain.repository.ProfileRepository
import java.io.IOException
import javax.inject.Inject
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.first

class RemoteProfileRepository @Inject constructor(
    private val remote: TvRemoteDataSource,
    private val sessions: SessionStore,
) : ProfileRepository {
    override suspend fun getProfiles(): AppResult<List<Profile>> = try {
        val session = sessions.observeSession().first() ?: return AppResult.Failure(AppError.Unauthorized)
        AppResult.Success(remote.profiles().map { it.toDomain(session.user.id) })
    } catch (error: CancellationException) {
        throw error
    } catch (_: IOException) {
        AppResult.Failure(AppError.NetworkUnavailable)
    } catch (error: RemoteApiException) {
        AppResult.Failure(
            if (error.statusCode == 401) AppError.Unauthorized else AppError.Unknown(error),
        )
    } catch (error: Throwable) {
        AppResult.Failure(AppError.Unknown(error))
    }

    override suspend fun getActiveProfile(): AppResult<Profile> {
        val session = sessions.observeSession().first() ?: return AppResult.Failure(AppError.Unauthorized)
        return when (val profiles = getProfiles()) {
            is AppResult.Failure -> profiles
            is AppResult.Success -> profiles.value.firstOrNull { it.id == session.activeProfileId }?.let { AppResult.Success(it) }
                ?: AppResult.Failure(AppError.Unauthorized)
        }
    }

    override suspend fun setActiveProfile(profileId: String): AppResult<Unit> = when (val profiles = getProfiles()) {
        is AppResult.Failure -> profiles
        is AppResult.Success -> if (profiles.value.none { it.id == profileId }) AppResult.Failure(AppError.Unauthorized)
        else { sessions.setActiveProfileId(profileId); AppResult.Success(Unit) }
    }

    private fun ProfileDto.toDomain(userId: String) = Profile(id, userId, name, if (type == "KIDS") ProfileType.KIDS else ProfileType.ADULT, avatarUrl.orEmpty())
}
