package com.tecnocable.go.domain

import com.tecnocable.go.domain.model.MaturityLevel
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class MaturityLevelTest {
    @Test fun mapsOnlyTheFiveServerSupportedMaturityValues() {
        assertEquals(MaturityLevel.ALL, MaturityLevel.fromApiValue(0))
        assertEquals(MaturityLevel.SEVEN, MaturityLevel.fromApiValue(7))
        assertEquals(MaturityLevel.THIRTEEN, MaturityLevel.fromApiValue(13))
        assertEquals(MaturityLevel.SIXTEEN, MaturityLevel.fromApiValue(16))
        assertEquals(MaturityLevel.ADULT, MaturityLevel.fromApiValue(18))
        assertNull(MaturityLevel.fromApiValue(12))
    }
}
