# mobile-hello-demo

One xango component (`hello.xg`), emitted as Jetpack Compose and SwiftUI source by `mobilegen`.

```
make generate        # hello.xg.go, then the Kotlin and Swift sources
make test
make setup-android   # installs the Android SDK; needs ANDROID_ACCEPT_LICENSES=yes
make build-android   # debug APK via Gradle (JDK 17+, Gradle 8.7+)
make setup-ios       # checks Xcode 15+ and an iOS 17+ simulator runtime (macOS only)
make build-ios       # builds the Swift package for the iOS simulator (macOS only)
```

The same targets are available from the repository root as `make mobile-setup-android`, `mobile-build-android`,
`mobile-setup-ios` and `mobile-build-ios`. None of them is part of `make check`.

`setup-android` MUST NOT accept Google's SDK licences for you: it stops until you set `ANDROID_ACCEPT_LICENSES=yes`. It
downloads Google's command-line tools to `$ANDROID_HOME` (default `~/Android/Sdk`) and verifies the download against the
SHA-1 in Google's published manifest. iOS tooling cannot be installed by make; `setup-ios` only checks it.

The generated sources live where the Android and Swift projects expect them (`android/app/src/main/java/...` and
`ios/Sources/HelloUI/`), and `go test` checks them against the generator. The Gradle project configures and resolves its
plugins, but the generated Kotlin and Swift have not been compiled by Kotlin or Swift tooling. The Swift output needs
iOS 17 or later.
