package com.tecnocable.go.di

import dagger.Module
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test

class MockRepositoryModuleTest {
    @Test
    fun mockFlavorProvidesAnInstalledHiltRepositoryModule() {
        val module = MockRepositoryModule::class.java

        assertNotNull(module.getAnnotation(Module::class.java))
        assertTrue(MockRepositoryModule.Companion::class.java.declaredMethods.any { it.name == "provideDataStore" })
        assertTrue(module.declaredMethods.any { it.name == "bindAuthRepository" })
        assertTrue(module.declaredMethods.any { it.name == "bindChannelRepository" })
        assertTrue(module.declaredMethods.any { it.name == "bindProfileRepository" })
        assertTrue(module.declaredMethods.any { it.name == "bindPlaybackRepository" })
        assertTrue(module.declaredMethods.any { it.name == "bindFavoritesRepository" })
        assertTrue(module.declaredMethods.any { it.name == "bindParentalRepository" })
    }
}
