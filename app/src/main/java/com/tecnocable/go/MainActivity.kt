package com.tecnocable.go

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import com.tecnocable.go.presentation.navigation.TecnocableNavHost
import com.tecnocable.go.presentation.theme.TecnocableTheme
import dagger.hilt.android.AndroidEntryPoint

@AndroidEntryPoint
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            TecnocableTheme {
                TecnocableNavHost()
            }
        }
    }
}
