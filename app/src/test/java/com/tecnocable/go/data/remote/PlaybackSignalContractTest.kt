package com.tecnocable.go.data.remote

import com.tecnocable.go.domain.repository.AudienceEvent
import com.tecnocable.go.domain.repository.ConfirmRequest
import com.tecnocable.go.domain.repository.OpportunityRequest
import com.tecnocable.go.data.remote.tv.PendingAdAction
import com.tecnocable.go.data.remote.tv.belongsTo
import com.tecnocable.go.data.remote.tv.DurableAdQueue
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class PlaybackSignalContractTest {
    @Test fun lostConfirmationResponseThenRestartRetainsOneEvidenceBeforeFinish() {
        var stored = "[]"
        fun reopen() = DurableAdQueue(
            { Json.decodeFromString<List<PendingAdAction>>(stored) },
            { stored = Json.encodeToString(it) },
        )
        val evidence = PendingAdAction("account", "profile", "ad", "confirm", "2026-09-27T20:00:02Z")
        val finish = PendingAdAction("account", "profile", "ad", "finish")
        val beforeRestart = reopen()
        beforeRestart.append(evidence)
        beforeRestart.append(finish)
        // A lost response leaves evidence on disk; re-entering the screen can enqueue it again.
        val afterRestart = reopen()
        afterRestart.append(evidence.copy(observedAt = "2026-09-27T20:00:04Z"))
        afterRestart.append(finish)
        assertEquals(listOf(evidence, finish), afterRestart.batch("account", "profile"))
        afterRestart.remove(evidence)
        assertEquals(listOf(finish), reopen().batch("account", "profile"))
        afterRestart.remove(finish)
        assertTrue(reopen().batch("account", "profile").isEmpty())
    }

    @Test fun otherProfilesCannotBlockCurrentQueueAndPersistenceIsImmediate() {
        var disk = emptyList<PendingAdAction>()
        val queue = DurableAdQueue({ disk }, { disk = it })
        repeat(4) { queue.append(PendingAdAction("old", "old", "old-$it", "finish")) }
        val confirm = PendingAdAction("new", "new", "new-ad", "confirm", "now")
        val finish = PendingAdAction("new", "new", "new-ad", "finish")
        queue.append(confirm)
        queue.append(finish)
        assertEquals(listOf(confirm, finish), queue.batch("new", "new"))
        val reloaded = DurableAdQueue({ disk }, { disk = it })
        assertEquals(listOf(confirm, finish), reloaded.batch("new", "new"))
        reloaded.append(PendingAdAction("new", "new", "next-ad", "finish"))
        reloaded.remove(confirm)
        assertEquals(2, reloaded.batch("new", "new").size)
        assertEquals(finish, reloaded.batch("new", "new").first())
    }

    @Test fun permanentlyRejectedActionsDoNotBlockLaterValidDelivery() {
        var disk = emptyList<PendingAdAction>()
        val queue = DurableAdQueue({ disk }, { disk = it })
        repeat(4) { queue.append(PendingAdAction("a", "p", "bad-$it", "confirm", "bad-time")) }
        val valid = PendingAdAction("a", "p", "valid", "confirm", "2026-09-26T20:00:30Z")
        queue.append(valid)
        queue.batch("a", "p").forEach { queue.reject(it, 400) }
        assertEquals(listOf(valid), queue.batch("a", "p"))
        assertEquals(4, disk.count { it.rejectedStatus == 400 })
    }

    private val json = Json { explicitNulls = false }

    @Test fun audienceRequestUsesPlaybackSessionAndMonotonicFieldNames() {
        val value = json.encodeToString(AudienceEvent("profile", "playback", 1, 1_234, "PLAYING", true))
        assertTrue(value.contains("\"profile_id\":\"profile\""))
        assertTrue(value.contains("\"session_id\":\"playback\""))
        assertTrue(value.contains("\"elapsed_realtime_ms\":1234"))
        assertTrue(value.contains("\"foreground\":true"))
    }

    @Test fun opportunityAndConfirmationRequestsMatchServerContract() {
        assertEquals("{\"playback_id\":\"playback\"}", json.encodeToString(OpportunityRequest("playback")))
        assertEquals("{\"visible_ms\":2000,\"observed_at\":\"2026-09-26T20:00:30Z\"}",
            json.encodeToString(ConfirmRequest(2_000, "2026-09-26T20:00:30Z")))
    }

    @Test fun queuedConfirmationCannotBeSentAsAnotherAccountOrProfile() {
        val action = PendingAdAction("account-a", "profile-a", "opportunity", "confirm", "2026-09-26T20:00:30Z")
        assertTrue(action.belongsTo("account-a", "profile-a"))
        assertTrue(!action.belongsTo("account-b", "profile-a"))
        assertTrue(!action.belongsTo("account-a", "profile-b"))
    }
}
