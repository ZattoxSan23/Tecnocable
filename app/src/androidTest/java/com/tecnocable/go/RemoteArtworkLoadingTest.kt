package com.tecnocable.go

import android.content.Context
import android.util.Base64
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import coil3.request.ImageRequest
import coil3.request.ErrorResult
import coil3.request.SuccessResult
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okio.Buffer
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class RemoteArtworkLoadingTest {
    @Test
    fun coilLoadsArtworkOverHttp() = runBlocking {
        val server = MockWebServer()
        server.enqueue(
            MockResponse()
                .setHeader("Content-Type", "image/png")
                .setBody(Buffer().write(Base64.decode(PIXEL_PNG, Base64.DEFAULT))),
        )
        server.start()
        try {
            val context = ApplicationProvider.getApplicationContext<Context>()
            val result = TecnocableGoApp().newImageLoader(context).execute(
                ImageRequest.Builder(context).data(server.url("/artwork.png").toString()).build(),
            )
            val failure = (result as? ErrorResult)?.throwable
            assertTrue("Coil must load HTTP artwork: $failure", result is SuccessResult)
        } finally {
            server.shutdown()
        }
    }

    private companion object {
        const val PIXEL_PNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
    }
}
