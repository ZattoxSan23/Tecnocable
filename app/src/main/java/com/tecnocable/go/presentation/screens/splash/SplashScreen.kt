package com.tecnocable.go.presentation.screens.splash

import android.provider.Settings
import androidx.compose.foundation.background
import androidx.compose.foundation.Canvas
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.hilt.lifecycle.viewmodel.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import com.tecnocable.go.presentation.theme.TecnocableColors
import com.tecnocable.go.presentation.theme.TecnocableSpacing
import com.tecnocable.go.R

@Composable
fun SplashRoute(
    onDestination: (SplashDestination) -> Unit,
    viewModel: SplashViewModel = hiltViewModel(),
) {
    val destination by viewModel.destination.collectAsStateWithLifecycle()
    LaunchedEffect(destination) {
        destination?.let(onDestination)
    }
    SplashScreen()
}

@Composable
fun SplashScreen() {
    val context = LocalContext.current
    val motionEnabled = splashMotionEnabled(Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f))
    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .padding(TecnocableSpacing.xxl),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = stringResource(R.string.brand_name),
                color = MaterialTheme.colorScheme.onBackground,
                style = MaterialTheme.typography.displayLarge,
            )
            Spacer(Modifier.width(TecnocableSpacing.xs))
            Text(
                text = stringResource(R.string.brand_go),
                color = TecnocableColors.Cyan500,
                style = MaterialTheme.typography.displayLarge,
            )
        }
        Text(
            modifier = Modifier.padding(top = TecnocableSpacing.md),
            text = stringResource(R.string.splash_checking_session),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            style = MaterialTheme.typography.bodyMedium,
        )
        val loadingDescription = stringResource(R.string.loading)
        val indicatorColor = MaterialTheme.colorScheme.primary
        val rotation = if (motionEnabled) rememberInfiniteTransition(label = "splash-loading").animateFloat(
            initialValue = 0f,
            targetValue = 360f,
            animationSpec = infiniteRepeatable(tween(1000, easing = LinearEasing)),
            label = "splash-rotation",
        ).value else 0f
        Canvas(
            modifier = Modifier
                .padding(top = TecnocableSpacing.sm)
                .size(28.dp)
                .semantics { stateDescription = loadingDescription },
        ) {
            drawArc(
                color = indicatorColor,
                startAngle = rotation - 90f,
                sweepAngle = 250f,
                useCenter = false,
                size = Size(size.width, size.height),
                style = Stroke(width = 3.dp.toPx()),
            )
        }
    }
}

internal fun splashMotionEnabled(animatorScale: Float): Boolean = animatorScale > 0f
