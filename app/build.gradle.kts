plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.ksp)
    alias(libs.plugins.hilt.android)
    alias(libs.plugins.kotlin.serialization)
}

fun validatePublicApiOrigin(value: String): String {
    val uri = try {
        java.net.URI(value.trim())
    } catch (_: Exception) {
        throw GradleException("TECNOCABLE_GO_API_BASE_URL debe ser un origen HTTPS público")
    }
    val host = uri.host?.lowercase().orEmpty()
    val isIPv4 = host.matches(Regex("""\d{1,3}(\.\d{1,3}){3}"""))
    if (uri.scheme != "https" || host.isBlank() || uri.rawUserInfo != null ||
        uri.rawQuery != null || uri.rawFragment != null || uri.rawPath !in listOf("", "/") ||
        host == "localhost" || host.endsWith(".localhost") || host.endsWith(".local") ||
        host.endsWith(".test") || host.endsWith(".example") || host.endsWith(".invalid") ||
        host.startsWith("[") || isIPv4
    ) {
        throw GradleException("TECNOCABLE_GO_API_BASE_URL debe ser un origen HTTPS público, sin ruta ni credenciales")
    }
    return "https://${uri.rawAuthority}/"
}

val configuredProdApiBaseUrl = providers.gradleProperty("TECNOCABLE_GO_API_BASE_URL")
    .orElse(providers.environmentVariable("TECNOCABLE_GO_API_BASE_URL"))
    .orNull
val prodApiBaseUrl = configuredProdApiBaseUrl?.let(::validatePublicApiOrigin).orEmpty()

val storeFilePath = providers.gradleProperty("TECNOCABLE_GO_SIGNING_STORE_FILE")
    .orElse(providers.environmentVariable("TECNOCABLE_GO_SIGNING_STORE_FILE"))
    .orNull
val storePasswordValue = providers.gradleProperty("TECNOCABLE_GO_SIGNING_STORE_PASSWORD")
    .orElse(providers.environmentVariable("TECNOCABLE_GO_SIGNING_STORE_PASSWORD"))
    .orNull
val storeKeyAlias = providers.gradleProperty("TECNOCABLE_GO_SIGNING_KEY_ALIAS")
    .orElse(providers.environmentVariable("TECNOCABLE_GO_SIGNING_KEY_ALIAS"))
    .orNull
val storeKeyPassword = providers.gradleProperty("TECNOCABLE_GO_SIGNING_KEY_PASSWORD")
    .orElse(providers.environmentVariable("TECNOCABLE_GO_SIGNING_KEY_PASSWORD"))
    .orNull
val storeSigningConfigured = listOf(storeFilePath, storePasswordValue, storeKeyAlias, storeKeyPassword)
    .all { !it.isNullOrBlank() }

val validateProdReleaseConfiguration = tasks.register("validateProdReleaseConfiguration") {
    group = "verification"
    description = "Requires a public HTTPS API origin and Play signing key before creating a production release."
    doLast {
        if (configuredProdApiBaseUrl.isNullOrBlank()) {
            throw GradleException("Define TECNOCABLE_GO_API_BASE_URL with the public HTTPS API origin")
        }
        if (!storeSigningConfigured) {
            throw GradleException("Define TECNOCABLE_GO_SIGNING_STORE_FILE, TECNOCABLE_GO_SIGNING_STORE_PASSWORD, TECNOCABLE_GO_SIGNING_KEY_ALIAS and TECNOCABLE_GO_SIGNING_KEY_PASSWORD")
        }
        if (!file(storeFilePath!!).isFile) {
            throw GradleException("TECNOCABLE_GO_SIGNING_STORE_FILE does not point to a readable keystore file")
        }
    }
}

tasks.configureEach {
    if (name == "bundleProdRelease" || name == "assembleProdRelease") {
        dependsOn(validateProdReleaseConfiguration)
    }
}

android {
    namespace = "com.tecnocable.go"
    compileSdk = 37

    composeOptions {
        kotlinCompilerExtensionVersion = "2.4.0"
    }

    defaultConfig {
        applicationId = "com.tecnocable.go"
        minSdk = 23
        targetSdk = 37
        versionCode = 1
        versionName = "1.0"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    flavorDimensions += "environment"
    productFlavors {
        create("staging") {
            dimension = "environment"
            buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8088/\"")
        }
        create("lan") {
            dimension = "environment"
            val apiBaseUrl = providers.gradleProperty("TECNOCABLE_GO_LAN_API_BASE_URL").orNull
                // Default LAN test server; override for another installation.
                ?: "http://192.168.6.39:8088/"
            buildConfigField("String", "API_BASE_URL", "\"$apiBaseUrl\"")
        }
        create("prod") {
            dimension = "environment"
            buildConfigField("String", "API_BASE_URL", "\"$prodApiBaseUrl\"")
        }
    }

    signingConfigs {
        create("storeRelease") {
            if (storeSigningConfigured) {
                storeFile = file(storeFilePath!!)
                storePassword = storePasswordValue
                keyAlias = storeKeyAlias
                keyPassword = storeKeyPassword
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.getByName("storeRelease")
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
        }
    }

    compileOptions {
        isCoreLibraryDesugaringEnabled = true
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    buildFeatures {
        compose = true
        buildConfig = true
        resValues = true
    }

    sourceSets {
        getByName("staging") { kotlin.srcDir("src/remote/java") }
        getByName("lan") { kotlin.srcDir("src/remote/java") }
        getByName("prod") { kotlin.srcDir("src/remote/java") }
    }
}

dependencies {
    coreLibraryDesugaring(libs.android.desugar.jdk.libs)
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.material.icons.extended)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.navigation.compose)
    implementation(libs.androidx.tv.material)
    implementation(libs.androidx.tv.foundation)
    implementation(libs.androidx.compose.foundation.layout)
    implementation(libs.androidx.hilt.navigation.compose)
    implementation(libs.androidx.datastore.preferences)
    implementation(libs.coil.compose)
    implementation(libs.coil.gif)
    implementation(libs.coil.network.okhttp)
    implementation(libs.hilt.android)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.media3.exoplayer)
    implementation(libs.media3.exoplayer.hls)
    implementation(libs.media3.exoplayer.dash)
    implementation(libs.media3.ui)
    implementation(libs.media3.ui.compose)
    implementation(libs.media3.ui.compose.material3)
    implementation(libs.retrofit)
    implementation(libs.retrofit.kotlinx.serialization)
    implementation(platform(libs.okhttp.bom))
    implementation(libs.okhttp)
    implementation(libs.okhttp.logging)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.zxing.core)
    ksp(libs.hilt.compiler)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.okhttp.mockwebserver)

    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.compose.ui.test.junit4)
    androidTestImplementation(libs.androidx.test.espresso.core)
    androidTestImplementation(libs.androidx.test.junit)
    androidTestImplementation(platform(libs.okhttp.bom))
    androidTestImplementation(libs.okhttp.mockwebserver)
    debugImplementation(libs.androidx.compose.ui.tooling)
    debugImplementation(libs.androidx.compose.ui.test.manifest)
}
