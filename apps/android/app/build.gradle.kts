import java.util.Properties
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

if (file("google-services.json").exists()) apply(plugin = "com.google.gms.google-services")

val localProperties = Properties().apply {
    rootProject.file("local.properties").takeIf { it.exists() }?.inputStream()?.use(::load)
}

fun setting(key: String, default: String = ""): String =
    findProperty("snipple.$key")?.toString() ?: localProperties.getProperty("snipple.$key") ?: default

fun quoted(value: String) = "\"$value\""

val defaultServerUrlPlaceholder = "https://<api-host>"
val appLinkHostPlaceholder = "<web-host>"

android {
    namespace = "com.caygnus.snipple"
    compileSdk = 37

    defaultConfig {
        applicationId = "com.caygnus.snipple"
        minSdk = 26
        targetSdk = 36
        versionCode = setting("versionCode", "1").toInt()
        versionName = setting("versionName", "0.0.0-dev")
        buildConfigField("String", "DEFAULT_SERVER_URL", quoted(setting("defaultServerUrl", defaultServerUrlPlaceholder)))
        buildConfigField("String", "GOOGLE_WEB_CLIENT_ID", quoted(setting("googleWebClientId")))
        val appLinkHost = setting("appLinkHost", appLinkHostPlaceholder)
        buildConfigField("String", "APP_LINK_HOST", quoted(appLinkHost))
        manifestPlaceholders["appLinkHost"] = appLinkHost
    }

    signingConfigs {
        if (setting("signing.storeFile").isNotEmpty()) {
            create("upload") {
                storeFile = file(setting("signing.storeFile"))
                storePassword = setting("signing.storePassword")
                keyAlias = setting("signing.keyAlias")
                keyPassword = setting("signing.keyPassword")
            }
        }
    }

    buildTypes {
        debug {
            buildConfigField("String", "DEBUG_SUPABASE_URL", quoted(setting("debugSupabaseUrl")))
            buildConfigField("String", "DEBUG_SUPABASE_ANON_KEY", quoted(setting("debugSupabaseAnonKey")))
            manifestPlaceholders["usesCleartextTraffic"] = "true"
        }
        release {
            buildConfigField("String", "DEBUG_SUPABASE_URL", quoted(""))
            buildConfigField("String", "DEBUG_SUPABASE_ANON_KEY", quoted(""))
            manifestPlaceholders["usesCleartextTraffic"] = "false"
            signingConfig = signingConfigs.findByName("upload")
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }
}

if (setting("requireSigning") == "true") {
    val signingStoreFile = setting("signing.storeFile")
    val requireSigning by tasks.registering {
        doLast {
            check(signingStoreFile.isNotEmpty()) {
                "snipple.signing.storeFile is not set; a release build must not be debug-signed"
            }
            mapOf(
                "defaultServerUrl" to defaultServerUrlPlaceholder,
                "appLinkHost" to appLinkHostPlaceholder,
            ).forEach { (key, placeholder) ->
                val value = setting(key)
                check(
                    value.isNotEmpty() && value != placeholder &&
                        !value.contains("localhost", ignoreCase = true) &&
                        !value.contains("example", ignoreCase = true),
                ) { "snipple.$key is missing or a placeholder; a release build must not ship one" }
            }
        }
    }
    tasks.configureEach {
        if (name == "assembleRelease" || name == "bundleRelease") dependsOn(requireSigning)
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_17)
    }
}

dependencies {
    implementation(platform(libs.supabase.bom))
    implementation(libs.supabase.auth)
    implementation(libs.ktor.client.android)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.core.splashscreen)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.navigation.compose)
    implementation(libs.androidx.credentials)
    implementation(libs.androidx.credentials.play.services.auth)
    implementation(libs.googleid)
    implementation(libs.androidx.datastore.preferences)
    implementation(libs.androidx.work.runtime.ktx)
    implementation(libs.androidx.browser)
    implementation(libs.compose.ui)
    implementation(libs.compose.foundation)
    implementation(libs.compose.material3)
    implementation(libs.compose.ui.tooling.preview)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.okhttp)
    debugImplementation(libs.okhttp.logging)
    implementation(libs.coil.compose)
    implementation(libs.coil.network.okhttp)
    implementation(libs.timber)
    implementation(libs.posthog.android)
    implementation(libs.firebase.messaging)
    debugImplementation(libs.compose.ui.tooling)
    testImplementation(kotlin("test-junit"))
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.okhttp.mockwebserver)
}
