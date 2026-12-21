plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.helwan.penguin"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.helwan.penguin"
        minSdk = 23
        targetSdk = 35   // Google Play raises the minimum every year: check the current one
        versionCode = 1
        versionName = "1.0"
    }
    buildTypes {
        release { isMinifyEnabled = false }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
}

dependencies {
    implementation(files("libs/helwan.aar"))   // produced by build-android.sh
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.gms:play-services-ads:23.6.0") // bump to latest
}
