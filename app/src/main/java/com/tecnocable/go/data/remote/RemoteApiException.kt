package com.tecnocable.go.data.remote

class RemoteApiException(val statusCode: Int, val errorCode: String?) : RuntimeException("Tecnocable GO API request failed")
