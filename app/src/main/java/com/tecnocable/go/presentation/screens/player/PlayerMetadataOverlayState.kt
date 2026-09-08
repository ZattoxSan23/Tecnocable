package com.tecnocable.go.presentation.screens.player

data class PlayerMetadataOverlayState(
    val visible: Boolean,
    val generation: Long,
) {
    fun afterTimeout() = copy(visible = false)

    fun showAgain() = PlayerMetadataOverlayState(visible = true, generation = generation + 1)

    companion object {
        fun onPlaybackStarted() = PlayerMetadataOverlayState(visible = true, generation = 0)
    }
}
