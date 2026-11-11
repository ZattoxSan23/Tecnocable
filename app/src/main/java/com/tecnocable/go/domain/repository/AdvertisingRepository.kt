package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.AdContext
import com.tecnocable.go.domain.model.AdPlacement
import com.tecnocable.go.domain.model.BannerAd

interface AdvertisingRepository { suspend fun active(profileId: String, placement: AdPlacement, context: AdContext): AppResult<BannerAd?> }
