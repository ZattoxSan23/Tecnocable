package com.tecnocable.go

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.lifecycle.lifecycleScope
import com.tecnocable.go.data.remote.tv.ProfileExitCoordinator
import com.tecnocable.go.presentation.navigation.TecnocableNavHost
import com.tecnocable.go.presentation.theme.TecnocableTheme
import dagger.hilt.android.AndroidEntryPoint
import javax.inject.Inject
import kotlinx.coroutines.launch

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    @Inject lateinit var profileExit: ProfileExitCoordinator
    private val navigationEpoch = mutableIntStateOf(0)
    private var stoppedOnce = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            TecnocableTheme {
                key(navigationEpoch.intValue) { TecnocableNavHost() }
            }
        }
    }

    override fun onStart() {
        super.onStart()
        if (stoppedOnce) {
            stoppedOnce = false
            // Splash routes authenticated accounts back through the profile selector.
            navigationEpoch.intValue++
        }
    }

    override fun onStop() {
        super.onStop()
        val pending = profileExit.clearLocal()
        stoppedOnce = pending.requiresSelection
        lifecycleScope.launch {
            profileExit.revokeRemote(pending)
        }
    }
}
