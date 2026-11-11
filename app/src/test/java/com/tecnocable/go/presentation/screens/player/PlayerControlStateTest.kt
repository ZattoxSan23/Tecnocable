package com.tecnocable.go.presentation.screens.player

import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import com.tecnocable.go.domain.model.VideoPresentation
import org.junit.Assert.assertFalse
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class PlayerControlStateTest {
    @Test fun reversingHeldSeekRestoresPrecision() {
        var state = beginScrubbing(100_000L, 3_600_000L, true, 10_000L)
        for (now in 250L..3_250L step 250L) state = state.moveForInput(1, now)
        assertEquals(state.targetMs - 10_000L, state.moveForInput(-1, 3_300L).targetMs)
    }

    @Test fun mediaPlayPauseWorksWithVisibleControls() {
        assertEquals(PlayerKeyDecision.TogglePlay,
            reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.MediaPlayPause, true, false))
    }
	@Test fun focusedIntroOwnsRemoteConfirmationBeforeThePlaybackRoot() {
		assertTrue(shouldPassConfirmationToMarker(true, Key.DirectionCenter))
		assertTrue(shouldPassConfirmationToMarker(true, Key.Enter))
		assertFalse(shouldPassConfirmationToMarker(false, Key.DirectionCenter))
		assertFalse(shouldPassConfirmationToMarker(true, Key.DirectionRight))
	}

	@Test fun openingSettingsKeepsControlsVisibleAndRemembersTheRequestedSection() {
		val settings = PlayerInteractionState(controlsVisible = true)
			.openSettings(PlayerOptionsSection.SPEED)

		assertEquals(PlayerInteractionMode.SETTINGS, settings.mode)
		assertTrue(settings.controlsVisible)
		assertEquals(PlayerOptionsSection.SPEED, settings.optionsSection)
	}

	@Test fun `hidden chrome does not poll the player clock`() {
		assertFalse(shouldPollPlayerChrome(controlsVisible = false))
		assertTrue(shouldPollPlayerChrome(controlsVisible = true))
	}

	@Test fun visibleChromeLetsRightReachTheFocusedTransportControl() {
		val state = PlayerInteractionState(controlsVisible = true)

		assertEquals(
			PlayerKeyDecision.PassThrough,
			reducePlayerKey(state, Key.DirectionRight, seekable = true, isLive = false),
		)
	}

	@Test fun visibleChromeLetsVerticalDpadReachItsFocusedControls() {
		val hidden = PlayerInteractionState()
		val visible = PlayerInteractionState(controlsVisible = true)

		assertEquals(PlayerKeyDecision.ShowControls, reducePlayerKey(hidden, Key.DirectionUp, true, false))
		assertEquals(PlayerKeyDecision.PassThrough, reducePlayerKey(visible, Key.DirectionUp, true, false))
		assertEquals(PlayerKeyDecision.PassThrough, reducePlayerKey(visible, Key.DirectionDown, true, false))
	}

	@Test fun visibleChromeNavigationRenewsAutoHideOnlyOnKeyDown() {
		val visible = PlayerInteractionState(controlsVisible = true)
		assertTrue(shouldResetChromeAutoHide(visible, Key.DirectionRight, KeyEventType.KeyDown))
		assertTrue(shouldResetChromeAutoHide(visible, Key.DirectionCenter, KeyEventType.KeyDown))
		assertFalse(shouldResetChromeAutoHide(visible, Key.DirectionRight, KeyEventType.KeyUp))
		assertFalse(shouldResetChromeAutoHide(PlayerInteractionState(), Key.DirectionRight, KeyEventType.KeyDown))
	}

	@Test fun scrubbingConsumesVerticalKeysAndNeverNavigatesControls() {
		val scrubbing = PlayerInteractionState(PlayerInteractionMode.SCRUBBING, controlsVisible = true)

		assertEquals(PlayerKeyDecision.Consumed, reducePlayerKey(scrubbing, Key.DirectionUp, true, false))
		assertEquals(PlayerKeyDecision.HideControls, reducePlayerKey(scrubbing, Key.DirectionDown, true, false))
		assertEquals(PlayerKeyDecision.MoveScrub(10_000L), reducePlayerKey(scrubbing, Key.DirectionRight, true, false))
		assertEquals(PlayerKeyDecision.CommitScrub, reducePlayerKey(scrubbing, Key.DirectionCenter, true, false))
		assertEquals(PlayerKeyDecision.CancelScrub, reducePlayerKey(scrubbing, Key.Escape, true, false))
	}

	@Test fun liveWithoutDvrConsumesHorizontalKeysWithoutSeeking() {
		assertEquals(
			PlayerKeyDecision.Consumed,
			reducePlayerKey(PlayerInteractionState(), Key.DirectionRight, seekable = false, isLive = true),
		)
	}

	@Test fun bufferingMessageWaitsForSevenHundredMilliseconds() {
		assertFalse(shouldShowBufferingMessage(699L))
		assertTrue(shouldShowBufferingMessage(700L))
	}

	@Test fun liveWindowReportedAsSeekableStillDoesNotScrub() {
		assertEquals(
			PlayerKeyDecision.Consumed,
			reducePlayerKey(PlayerInteractionState(), Key.DirectionRight, seekable = true, isLive = true),
		)
	}

	@Test fun backExitsVodAfterControlsAreHidden() {
		assertEquals(
			PlayerKeyDecision.HideControls,
			reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.Back, true, false),
		)
		assertEquals(
			PlayerKeyDecision.Exit,
			reducePlayerKey(PlayerInteractionState(controlsVisible = false), Key.Back, true, false),
		)
	}

	@Test fun backFromExplicitExitDetailsReturnsToPlayback() {
		assertEquals(
			PlayerKeyDecision.ReturnToPlayback,
			reducePlayerKey(PlayerInteractionState(PlayerInteractionMode.EXIT_DETAILS), Key.Back, true, false),
		)
	}

	@Test fun backFromLivePlayerExitsAfterControlsAreHidden() {
		assertEquals(
			PlayerKeyDecision.HideControls,
			reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.Back, true, true),
		)
		assertEquals(
			PlayerKeyDecision.Exit,
			reducePlayerKey(PlayerInteractionState(controlsVisible = false), Key.Back, true, true),
		)
	}

	@Test fun centerFromExitDetailsReturnsToPlayback() {
		assertEquals(
			PlayerKeyDecision.ReturnToPlayback,
			reducePlayerKey(
				PlayerInteractionState(PlayerInteractionMode.EXIT_DETAILS),
				Key.DirectionCenter,
				seekable = true,
				isLive = false,
			),
		)
	}

	@Test fun controlHeaderKeepsEpisodeContextAndOnlyKnownPresentationBadges() {
		val header = playerControlHeader(
			PlayerContent(
				id = "episode-4",
				title = "El episodio cuatro",
				description = null,
				ageRating = "+16",
				rating = null,
				artworkUrl = null,
				logoUrl = null,
				currentProgram = null,
				isLive = false,
				seriesTitle = "La serie",
				seasonNumber = 2,
				episodeNumber = 4,
				videoPresentation = VideoPresentation("4K", "Dolby Vision"),
			),
		)

		assertEquals("La serie · T2:E4", header.context)
		assertEquals("El episodio cuatro", header.title)
		assertEquals(listOf("4K", "Dolby Vision"), header.presentationBadges)
	}

	@Test fun escapeIsRecognizedAsPlayerBackKey() {
		assertTrue(Key.Escape.isPlayerBackKey())
		assertTrue(Key.Back.isPlayerBackKey())
		assertFalse(Key.DirectionLeft.isPlayerBackKey())
	}

	@Test fun upShowsPlayerControlsWithoutMovieInformation() {
		val hidden = PlayerOverlayState()
		val controls = hidden.reduce(PlayerOverlayCommand.ShowControls)
		assertTrue(controls.controlsVisible)
		assertEquals(controls, controls.reduce(PlayerOverlayCommand.Seek))
		assertEquals(hidden, controls.reduce(PlayerOverlayCommand.HideAll))
	}

	@Test fun scrubbingAccumulatesTargetWithoutChangingOrigin() {
		val started = beginScrubbing(
			currentPositionMs = 60_000L,
			durationMs = 120_000L,
			wasPlaying = true,
			deltaMs = 10_000L,
		)

		val moved = started.moveBy(20_000L)

		assertEquals(60_000L, moved.originMs)
		assertEquals(90_000L, moved.targetMs)
		assertTrue(moved.resumeAfterCommit)
	}

	@Test fun scrubbingClampsTargetToMediaBounds() {
		val started = beginScrubbing(5_000L, 100_000L, wasPlaying = false, deltaMs = -10_000L)

		assertEquals(0L, started.targetMs)
		assertEquals(100_000L, started.moveBy(200_000L).targetMs)
		assertFalse(started.resumeAfterCommit)
	}

	@Test fun heldSeekAcceleratesWithoutSkippingInitialPrecision() {
		assertEquals(10_000L, scrubStepForHold(0L))
		assertEquals(10_000L, scrubStepForHold(999L))
		assertEquals(30_000L, scrubStepForHold(1_000L))
		assertEquals(60_000L, scrubStepForHold(3_000L))
	}

	@Test fun seekAccelerationResetsAfterInputGap() {
		val started = beginScrubbing(60_000L, 600_000L, true, 10_000L, startedAtMs = 1_000L)
		val held = listOf(1_100L, 1_300L, 1_600L, 1_900L, 2_200L, 2_500L)
			.fold(started) { state, now -> state.moveForInput(direction = 1, nowMs = now) }
		val afterGap = held.moveForInput(direction = 1, nowMs = 3_000L)

		assertEquals(170_000L, held.targetMs)
		assertEquals(180_000L, afterGap.targetMs)
		assertEquals(3_000L, afterGap.startedAtMs)
	}

    @Test fun nonSeekableLiveHidesVodOnlyControls() {
        val controls = playerControlCapabilities(isLive = true, isSeekable = false)

        assertFalse(controls.showSeek)
        assertFalse(controls.showSpeed)
        assertTrue(controls.showLiveBadge)
    }

    @Test fun seekableLiveWindowStillHidesVodOnlyControls() {
        val controls = playerControlCapabilities(isLive = true, isSeekable = true)

        assertFalse(controls.showSeek)
        assertFalse(controls.showSpeed)
        assertTrue(controls.showLiveBadge)
    }

    @Test fun seekableVodShowsSeekAndSpeed() {
        val controls = playerControlCapabilities(isLive = false, isSeekable = true)

        assertTrue(controls.showSeek)
        assertTrue(controls.showSpeed)
        assertFalse(controls.showLiveBadge)
    }
}
