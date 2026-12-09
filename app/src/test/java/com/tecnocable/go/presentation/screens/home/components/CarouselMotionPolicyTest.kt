package com.tecnocable.go.presentation.screens.home.components

import org.junit.Assert.assertEquals
import org.junit.Test

class CarouselMotionPolicyTest {
    @Test fun disablesExpansionWhenSystemAnimationsAreOff() {
        assertEquals(0, carouselExpansionDuration(0f))
        assertEquals(0, carouselExpansionDuration(-1f))
    }

    @Test fun usesSharedDurationWhenAnimationsAreEnabled() {
        assertEquals(180, carouselExpansionDuration(1f))
    }
}
