package com.tecnocable.go.domain.model

enum class MaturityLevel(val apiValue: Int) {
    ALL(0),
    SEVEN(7),
    THIRTEEN(13),
    SIXTEEN(16),
    ADULT(18),
    ;

    companion object {
        fun fromApiValue(value: Int): MaturityLevel? = entries.firstOrNull { it.apiValue == value }

        fun defaultFor(type: ProfileType): MaturityLevel = when (type) {
            ProfileType.KIDS -> SEVEN
            ProfileType.TEEN -> SIXTEEN
            ProfileType.ADULT -> ADULT
        }
    }
}
