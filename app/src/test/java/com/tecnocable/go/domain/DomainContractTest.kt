package com.tecnocable.go.domain

import com.tecnocable.go.core.result.AppError
import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.Episode
import com.tecnocable.go.domain.model.Movie
import com.tecnocable.go.domain.model.Plan
import com.tecnocable.go.domain.model.PlaybackInfo
import com.tecnocable.go.domain.model.Season
import com.tecnocable.go.domain.model.Series
import com.tecnocable.go.domain.model.Session
import com.tecnocable.go.domain.model.StreamType
import com.tecnocable.go.domain.model.User
import com.tecnocable.go.domain.repository.AuthRepository
import com.tecnocable.go.domain.usecase.LoginUseCase
import java.io.File
import java.lang.reflect.InvocationTargetException
import java.lang.reflect.Proxy
import java.time.Instant
import kotlin.coroutines.Continuation
import kotlin.coroutines.EmptyCoroutineContext
import kotlin.coroutines.startCoroutine
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emptyFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Assert.fail
import org.junit.Test

class DomainContractTest {
    @Test
    fun exposesTheM1DomainModelAndResultContracts() {
        val classNames = listOf(
            "com.tecnocable.go.domain.model.User",
            "com.tecnocable.go.domain.model.Profile",
            "com.tecnocable.go.domain.model.ProfileType",
            "com.tecnocable.go.domain.model.Plan",
            "com.tecnocable.go.domain.model.Category",
            "com.tecnocable.go.domain.model.Program",
            "com.tecnocable.go.domain.model.Channel",
            "com.tecnocable.go.domain.model.Movie",
            "com.tecnocable.go.domain.model.Series",
            "com.tecnocable.go.domain.model.Season",
            "com.tecnocable.go.domain.model.Episode",
            "com.tecnocable.go.domain.model.PlayableContent",
            "com.tecnocable.go.domain.model.HomeItem",
            "com.tecnocable.go.domain.model.HomeSection",
            "com.tecnocable.go.domain.model.PlaybackInfo",
            "com.tecnocable.go.domain.model.StreamType",
            "com.tecnocable.go.domain.model.PlaybackProgress",
            "com.tecnocable.go.domain.model.Session",
            "com.tecnocable.go.domain.model.ParentalGrant",
            "com.tecnocable.go.core.result.AppResult",
            "com.tecnocable.go.core.result.AppError",
            "com.tecnocable.go.domain.repository.AuthRepository",
            "com.tecnocable.go.domain.repository.ChannelRepository",
            "com.tecnocable.go.domain.repository.ProfileRepository",
            "com.tecnocable.go.domain.repository.PlaybackRepository",
            "com.tecnocable.go.domain.repository.FavoritesRepository",
            "com.tecnocable.go.domain.repository.ParentalRepository",
        )

        classNames.forEach(::requiredClass)
    }

    @Test
    fun planRejectsConcurrentStreamLimitBelowOne() {
        val plan = requiredClass("com.tecnocable.go.domain.model.Plan")

        assertConstructorRejects(plan, "plan", "Plan", 0)
    }

    @Test
    fun playbackProgressRejectsNegativeOrOutOfRangeValuesAndOnlyAcceptsOnDemand() {
        val progress = requiredClass("com.tecnocable.go.domain.model.PlaybackProgress")
        val onDemand = requiredClass("com.tecnocable.go.domain.model.PlayableContent\$Movie")
            .getConstructor(String::class.java)
            .newInstance("movie-1")
        val live = requiredClass("com.tecnocable.go.domain.model.PlayableContent\$LiveChannel")
            .getConstructor(String::class.java)
            .newInstance("channel-1")
        val constructor = progress.constructors.single { it.parameterCount == 5 }
        val now = Instant.parse("2026-01-01T00:00:00Z")

        assertInvocationRejects { constructor.newInstance("profile-1", onDemand, -1L, 10L, now) }
        assertInvocationRejects { constructor.newInstance("profile-1", onDemand, 11L, 10L, now) }
        assertInvocationRejects { constructor.newInstance("profile-1", onDemand, 0L, -1L, now) }
        assertInvocationRejects { constructor.newInstance("profile-1", live, 0L, 10L, now) }
    }

    @Test
    fun loginRejectsDniWithLettersWithoutCallingRepository() {
        val repository = RecordingAuthRepository(AppResult.Success(testSession()))

        val result = runSuspend { LoginUseCase(repository).execute("1234AB78", "secret") }

        assertEquals(AppResult.Failure(AppError.InvalidCredentials), result)
        assertEquals(0, repository.loginCalls)
    }

    @Test
    fun loginRejectsSevenDigitDniWithoutCallingRepository() {
        val repository = RecordingAuthRepository(AppResult.Success(testSession()))

        val result = runSuspend { LoginUseCase(repository).execute("1234567", "secret") }

        assertEquals(AppResult.Failure(AppError.InvalidCredentials), result)
        assertEquals(0, repository.loginCalls)
    }

    @Test
    fun loginRejectsNineDigitDniWithoutCallingRepository() {
        val repository = RecordingAuthRepository(AppResult.Success(testSession()))

        val result = runSuspend { LoginUseCase(repository).execute("123456789", "secret") }

        assertEquals(AppResult.Failure(AppError.InvalidCredentials), result)
        assertEquals(0, repository.loginCalls)
    }

    @Test
    fun loginNormalizesWhitespaceAndPropagatesTheRepositorySuccess() {
        val expected = AppResult.Success(testSession())
        val repository = RecordingAuthRepository(expected)

        val actual = runSuspend { LoginUseCase(repository).execute(" 1234 5678 ", "secret") }

        assertSame(expected, actual)
        assertEquals(1, repository.loginCalls)
        assertEquals("12345678", repository.receivedDni)
    }

    @Test
    fun movieAllowsPartialCatalogMetadata() {
        val movie = Movie(
            id = "movie-1",
            title = "Movie",
            description = null,
            posterUrl = null,
            backdropUrl = null,
            year = null,
            durationSeconds = null,
            ageRating = null,
            genres = emptyList(),
            cast = emptyList(),
            director = null,
            isAdult = false,
        )

        assertNull(movie.description)
        assertNull(movie.posterUrl)
        assertNull(movie.backdropUrl)
        assertNull(movie.year)
        assertNull(movie.durationSeconds)
        assertNull(movie.ageRating)
        assertNull(movie.director)
    }

    @Test
    fun seriesAllowsPartialCatalogMetadata() {
        val series = Series(
            id = "series-1",
            title = "Series",
            description = null,
            posterUrl = null,
            backdropUrl = null,
            year = null,
            ageRating = null,
            genres = emptyList(),
            cast = emptyList(),
            isAdult = false,
        )

        assertNull(series.description)
        assertNull(series.posterUrl)
        assertNull(series.backdropUrl)
        assertNull(series.year)
        assertNull(series.ageRating)
    }

    @Test
    fun seasonAndEpisodeAllowPartialCatalogMetadata() {
        val season = Season("season-1", "series-1", 1, null)
        val episode = Episode("episode-1", "season-1", 1, "Episode", null, null, null)

        assertNull(season.title)
        assertNull(episode.description)
        assertNull(episode.durationSeconds)
        assertNull(episode.thumbnailUrl)
    }

    @Test
    fun playbackInfoAllowsUnknownExpiration() {
        val playbackInfo = PlaybackInfo("https://example.test/stream", null, StreamType.HLS)

        assertNull(playbackInfo.expiresAt)
    }

    @Test
    fun requestPlaybackPreservesTheLiveChannelReference() {
        val playbackRepository = requiredClass("com.tecnocable.go.domain.repository.PlaybackRepository")
        val requestPlayback = requiredClass("com.tecnocable.go.domain.usecase.RequestPlaybackUseCase")
        val live = requiredClass("com.tecnocable.go.domain.model.PlayableContent\$LiveChannel")
            .getConstructor(String::class.java)
            .newInstance("channel-1")
        var capturedContent: Any? = null
        val repository = Proxy.newProxyInstance(playbackRepository.classLoader, arrayOf(playbackRepository)) { _, method, arguments ->
            if (method.name == "requestPlayback") capturedContent = arguments!![0]
            null
        }
        val useCase = requestPlayback.constructors.single { it.parameterCount == 1 }.newInstance(repository)

        invokeSuspend(
            useCase.javaClass.methods.single { it.name == "execute" && it.parameterCount == 3 },
            useCase,
            live,
            "profile-1",
        )

        assertSame(live, capturedContent)
    }

    @Test
    fun domainSourcesDoNotImportExternalFrameworks() {
        val sourceRoot = File("src/main/java/com/tecnocable/go/domain")
        val sourceFiles = sourceRoot.walkTopDown().filter { it.isFile && it.extension == "kt" }.toList()

        assertFalse("Domain source files must exist", sourceFiles.isEmpty())
        val forbiddenImports = listOf("android.", "androidx.", "retrofit", "dagger", "media3", "compose")
        sourceFiles.forEach { source ->
            val imports = source.readLines().filter { it.startsWith("import ") }.joinToString("\n").lowercase()
            forbiddenImports.forEach { forbidden ->
                assertFalse("${source.path} imports $forbidden", imports.contains(forbidden))
            }
        }
    }

    private fun requiredClass(name: String): Class<*> = runCatching { Class.forName(name) }.getOrElse {
        throw AssertionError("Expected contract $name to exist", it)
    }

    private fun assertConstructorRejects(type: Class<*>, vararg arguments: Any) {
        assertInvocationRejects { type.constructors.single { it.parameterCount == arguments.size }.newInstance(*arguments) }
    }

    private fun assertInvocationRejects(block: () -> Unit) {
        try {
            block()
            fail("Expected constructor to reject invalid data")
        } catch (error: InvocationTargetException) {
            assertEquals(IllegalArgumentException::class.java, error.cause!!::class.java)
        } catch (error: IllegalArgumentException) {
            // Reflection rejects a LiveChannel because PlaybackProgress accepts OnDemand only.
        }
    }

    private fun invokeSuspend(method: java.lang.reflect.Method, target: Any, vararg arguments: Any): Any? {
        var completion: Result<Any?>? = null
        val continuation = object : Continuation<Any?> {
            override val context = EmptyCoroutineContext

            override fun resumeWith(result: Result<Any?>) {
                completion = result
            }
        }
        val immediateResult = method.invoke(target, *arguments, continuation)
        return completion?.getOrThrow() ?: immediateResult
    }

    private fun <T> runSuspend(block: suspend () -> T): T {
        var completion: Result<T>? = null
        block.startCoroutine(
            object : Continuation<T> {
                override val context = EmptyCoroutineContext

                override fun resumeWith(result: Result<T>) {
                    completion = result
                }
            },
        )
        return completion!!.getOrThrow()
    }

    private fun testSession() = Session(
        user = User("user-1", "User", Plan("plan-1", "Plan", 1)),
        activeProfileId = "profile-1",
    )

    private class RecordingAuthRepository(
        private val loginResult: AppResult<Session>,
    ) : AuthRepository {
        var loginCalls = 0
        var receivedDni: String? = null

        override fun observeSession(): Flow<Session?> = emptyFlow()

        override suspend fun login(dni: String, password: String): AppResult<Session> {
            loginCalls++
            receivedDni = dni
            return loginResult
        }

        override suspend fun logout(): AppResult<Unit> = AppResult.Success(Unit)
    }
}
