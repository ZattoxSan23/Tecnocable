package com.tecnocable.go.presentation.screens.trailer

/** One attempt. Readiness is deliberately not a playback signal. Call on the UI thread. */
class TrailerLifecycle(private val emit: (String, String?) -> Unit) {
    private var opened = false
    private var started = false
    private var terminal = false
    fun open() { if (!opened) { opened = true; emit("OPEN", null) } }
    // Provider playback state does not certify that the device rendered a visible frame.
    fun start() { if (opened && !started && !terminal) { started = true; emit("START", null) } }
    fun end() { if (started && !terminal) { terminal = true; emit("END", null) } }
    fun error(code: String) { if (opened && !terminal) { terminal = true; emit("ERROR", code) } }
    fun youtubeState(state: Int) { when (state) { 1 -> start(); 0 -> end() } }
    fun close() = error("EXIT")
}

/** Recheck parent access before handing the video to an installed external app. */
internal suspend fun openExternalTrailer(
    authorize: suspend () -> Boolean,
    launch: () -> Unit,
    lifecycle: TrailerLifecycle,
): Boolean {
    if (!authorize()) return false
    launch()
    lifecycle.error("EXTERNAL")
    return true
}
