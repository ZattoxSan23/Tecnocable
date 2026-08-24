package com.tecnocable.go.domain

import java.io.File
import java.lang.reflect.InvocationTargetException
import java.lang.reflect.Proxy
import java.time.Instant
import kotlin.coroutines.Continuation
import kotlin.coroutines.EmptyCoroutineContext
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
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
    fun loginNormalizesWhitespaceAndRejectsInvalidDniWithoutCallingRepository() {
        val authRepository = requiredClass("com.tecnocable.go.domain.repository.AuthRepository")
        val loginUseCase = requiredClass("com.tecnocable.go.domain.usecase.LoginUseCase")
        var invocations = 0
        var receivedDni: String? = null
        val repository = Proxy.newProxyInstance(authRepository.classLoader, arrayOf(authRepository)) { _, method, arguments ->
            if (method.name == "login") {
                invocations++
                receivedDni = arguments!![0] as String
            }
            null
        }
        val useCase = loginUseCase.constructors.single { it.parameterCount == 1 }.newInstance(repository)
        val execute = useCase.javaClass.methods.single { it.name == "execute" && it.parameterCount == 3 }

        val invalidResult = invokeSuspend(execute, useCase, "12 34AB", "secret")!!

        assertEquals("com.tecnocable.go.core.result.AppResult\$Failure", invalidResult.javaClass.name)
        assertEquals(
            "com.tecnocable.go.core.result.AppError\$InvalidCredentials",
            invalidResult.javaClass.methods.single { it.name == "getError" }.invoke(invalidResult).javaClass.name,
        )
        assertEquals(0, invocations)

        invokeSuspend(execute, useCase, " 1234 5678 ", "secret")

        assertEquals(1, invocations)
        assertEquals("12345678", receivedDni)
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
}
