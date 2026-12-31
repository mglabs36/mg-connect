import javax.inject.Inject

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
}

val coreAbis = listOf("arm64-v8a", "armeabi-v7a", "x86_64")

android {
    namespace = "com.mgconnect.app"
    compileSdk = 36
    defaultConfig {
        applicationId = "com.mglabs.mgconnect"
        minSdk = 29
        targetSdk = 35
        versionCode = 4
        versionName = "0.1.4"
        ndk { abiFilters += coreAbis }
    }
    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    buildFeatures { compose = true; buildConfig = true }
    packaging { resources.excludes += "/META-INF/{AL2.0,LGPL2.1}" }
    lint { abortOnError = true; checkReleaseBuilds = false; disable += setOf("GradleDependency", "NewerVersionAvailable", "AndroidGradlePluginVersion", "OldTargetApi") }
}
kotlin { compilerOptions { jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) } }

// Ortak çekirdek (Go) yalnızca değiştiyse yeniden derlenir
abstract class CoreTask @Inject constructor(private val ops: ExecOperations) : DefaultTask() {
    @get:InputFiles @get:PathSensitive(PathSensitivity.RELATIVE) abstract val src: ConfigurableFileCollection
    @get:Internal abstract val script: RegularFileProperty
    @get:Input abstract val abis: ListProperty<String>
    @get:Internal abstract val sdk: Property<String>
    @get:OutputDirectory abstract val out: DirectoryProperty
    @TaskAction fun run() {
        ops.exec {
            environment("ANDROID_HOME", sdk.get())
            commandLine(listOf("bash", script.get().asFile.path, out.get().asFile.path, "29") + abis.get())
        }
    }
}
val coreTask = tasks.register<CoreTask>("goCore") {
    src.from(fileTree("../../core") { include("mgc/*.go", "capi/*", "go.mod") }, file("../cekirdek.sh"))
    script.set(file("../cekirdek.sh"))
    abis.set(coreAbis)
    sdk.set(androidComponents.sdkComponents.sdkDirectory.map { it.asFile.path })
}
androidComponents { onVariants { it.sources.jniLibs?.addGeneratedSourceDirectory(coreTask, CoreTask::out) } }

dependencies {
    implementation(platform("androidx.compose:compose-bom:2025.09.00"))
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    implementation("androidx.activity:activity-compose:1.11.0")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.9.3")
    implementation("androidx.core:core-ktx:1.17.0")
    implementation("androidx.documentfile:documentfile:1.1.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.9.0")
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    val cam = "1.4.2"
    implementation("androidx.camera:camera-camera2:$cam")
    implementation("androidx.camera:camera-lifecycle:$cam")
    implementation("androidx.camera:camera-view:$cam")
}
