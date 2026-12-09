package com.tecnocable.go.presentation.screens.splash

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SplashMotionPolicyTest {
    @Test fun disablesRotationWhenSystemAnimationsAreOff() {
        assertFalse(splashMotionEnabled(0f))
        assertFalse(splashMotionEnabled(-1f))
    }

    @Test fun keepsRotationWhenSystemAnimationsAreOn() {
        assertTrue(splashMotionEnabled(1f))
    }
}
