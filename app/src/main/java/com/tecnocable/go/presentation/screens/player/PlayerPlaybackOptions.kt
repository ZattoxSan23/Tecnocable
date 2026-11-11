package com.tecnocable.go.presentation.screens.player

enum class PlayerOptionsSection { SPEED, AUDIO_AND_SUBTITLES, MORE_OPTIONS }

data class PlayerSpeedOption(
    val speed: Float,
    val isNormal: Boolean = speed == 1f,
)

fun tvSpeedOptions(): List<PlayerSpeedOption> = listOf(
    PlayerSpeedOption(.5f),
    PlayerSpeedOption(.75f),
    PlayerSpeedOption(1f),
    PlayerSpeedOption(1.25f),
    PlayerSpeedOption(1.5f),
    PlayerSpeedOption(2f),
)

fun isSelectedSpeed(current: Float, option: Float): Boolean =
    kotlin.math.abs(current - option) < .01f

fun canOfferPlaybackSpeed(isLive: Boolean, commandAvailable: Boolean): Boolean =
    !isLive && commandAvailable
