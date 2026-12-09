package com.tecnocable.go.core.result

sealed interface AppError {
    data object InvalidCredentials : AppError
    data object NetworkUnavailable : AppError
    data object Unauthorized : AppError
    data object CustomerInactive : AppError
    data object ServiceSuspended : AppError
    data object ServiceCancelled : AppError
    data object ServiceExpired : AppError
    data object ContentUnavailable : AppError
    data object PlaybackFailed : AppError
    data object ConcurrentStreamLimit : AppError
    data object ParentalAuthorizationRequired : AppError
    data object ProfileUnlockRequired : AppError
    data object PlaybackNotFound : AppError
    data object ParentalPinInvalid : AppError
    data object ParentalSetupRequired : AppError
    data object ProfileLimitReached : AppError
    data object ProfileValidationFailed : AppError
    data object ProfileManagementUnavailable : AppError
    data class Unknown(val cause: Throwable) : AppError
}
