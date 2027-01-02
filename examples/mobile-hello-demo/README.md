# mobile-hello-demo

One xango component (`hellomobile/hello.xg`) used two ways:

1. **Generated source.** `mobilegen` emits Jetpack Compose and SwiftUI source from the component's tree
   (`android/.../Hello.kt`, `ios/Sources/HelloUI/Hello.swift`). It is a snapshot: nothing updates it.
2. **Live app.** Go keeps the state. `hellomobile.App` wraps a `mobilert.Session`; a native interpreter
   (`XangoView.kt`, `XangoView.swift`) draws the JSON tree Go sends and sends taps and typing back by id.

```
make generate        # hello.xg.go, then the Kotlin and Swift sources
make test
make setup-android   # installs the Android SDK and NDK; needs ANDROID_ACCEPT_LICENSES=yes
make bind-android    # gomobile bind -> android/app/libs/hello.aar
make build-android   # debug APK via Gradle (JDK 17+, Gradle 8.7 to 8.x)
make setup-ios       # checks Xcode 15+ and the iOS 17+ simulator SDK (macOS only)
make bind-ios        # gomobile bind -> ios/Hellomobile.xcframework (macOS only)
make build-ios       # builds the Swift package for the iOS simulator (macOS only)
make build-mobile    # build-android, then build-ios
```

The same setup and build targets are available from the repository root as `make mobile-setup-android`,
`mobile-build-android`, `mobile-setup-ios`, `mobile-build-ios` and `mobile-build`. None of them is part of `make check`.
`build-mobile` stops at the first failure, so outside macOS it builds Android and then stops at the iOS check.

`setup-android` MUST NOT accept Google's SDK licences for you: it stops until you set `ANDROID_ACCEPT_LICENSES=yes`. It
downloads Google's command-line tools to `$ANDROID_HOME` (default `~/Android/Sdk`), verifies them against the SHA-1 in
Google's published manifest, then installs the platform, build tools and NDK. iOS tooling cannot be installed by make;
`setup-ios` only checks it.

## Build in Docker

Only Docker and `make` are needed on your machine. From the repository root, the first run is:

```
make mobile-docker-build-android ANDROID_ACCEPT_LICENSES=yes
```

`ANDROID_ACCEPT_LICENSES=yes` accepts [Google's SDK licences](https://developer.android.com/studio/terms) on your behalf,
so set it only if you agree to them. Later runs are `make mobile-docker-build-android`. The command binds the Go app and
writes the debug APK to `examples/mobile-hello-demo/android/app/build/outputs/apk/debug/app-debug.apk`.

The image ([`docker/Dockerfile`](docker/Dockerfile)) is the Docker Official Image `gradle:8.7-jdk17` plus Go copied from
the Docker Official Image `golang:1.26-bookworm`. It holds no Android SDK: the first run downloads the SDK and NDK from
Google into a volume.

| Volume | Holds |
| --- | --- |
| `xango-android-sdk` | Android SDK and NDK |
| `xango-android-gradle` | Gradle downloads and build cache |
| `xango-android-go` | Go modules, build cache and gomobile |
| `xango-android-home` | debug signing key, so a new APK installs over the old one |

To start over, remove the volumes with `docker volume rm`; a new debug key means uninstalling the app from the phone
first. Docker runs as your user, so the build outputs belong to you. The image is `linux/amd64` because Google ships no
Linux arm64 NDK, so it runs emulated, and slower, on arm64 machines.

- The volumes belong to the user that first wrote to them. Remove them after switching users, for example after a first
  run with `sudo`.
- On SELinux hosts, add `DOCKER_RUN_FLAGS="--security-opt label=disable"`.
- With rootless Docker, add `DOCKER_RUN_FLAGS="--user 0:0"`.

## How the live app is wired

- **Android.** `Bridges.create()` loads `GoBridgeFactory` by reflection. The class lives in `android/app/src/go/java` and
  is compiled only when `android/app/libs/hello.aar` exists, so run `make bind-android` first to use Go. Without the
  library the app runs `SampleBridge`, a Kotlin copy of the demo, which is what a plain `make build-android` builds.
  `build-android` says which one it is using and warns when `hello.aar` is older than the Go sources; it does not rebuild
  the library. The library covers arm64 and x86_64 only: other CPUs fall back to `SampleBridge`. The model lives in a
  `ViewModel`, so rotating the phone keeps the Go session and its state.
- **iOS.** `HelloUI` has the interpreter and a `SampleBridge`; it does not link the Go framework. To use Go, add
  `ios/Hellomobile.xcframework` to your app target and pass this bridge to `XangoModel`:

  ```swift
  import Hellomobile
  import HelloUI

  final class GoBridge: XangoBridge {
      private let app: HellomobileApp

      init() throws {
          var error: NSError?
          guard let app = HellomobileNewAppWithBattery(DeviceBattery(), &error) else { throw error ?? NSError(domain: "xango", code: 0) }
          self.app = app
      }

      func tree() -> String { app.tree() }

      func dispatch(rev: Int, id: String, event: String, value: String) throws -> String {
          try app.dispatch(rev, id_: id, event: event, value: value)
      }

      func refresh() throws -> String { try app.onBattery() }
  }

  // Keep the model alive across view updates:
  // @StateObject private var model = XangoModel(bridge: try! GoBridge())
  // ... XangoView(model: model)
  ```

## Battery example

`hellomobile.Battery` is a Go interface the native shell implements. `NewAppWithBattery` shows it as "Battery: 80%" and
`App.OnBattery` renders again after a change. `NewApp()` still works and shows "Battery: unavailable". On iOS the
protocol is `HellomobileBattery` (`gomobile bind` prefixes it with the package name):

```swift
import Hellomobile
import UIKit

final class DeviceBattery: NSObject, HellomobileBattery {
    private let lock = NSLock()
    private var cachedLevel = -1
    private var cachedCharging = false

    @MainActor override init() {
        super.init()
        UIDevice.current.isBatteryMonitoringEnabled = true
        update()
    }

    @MainActor func update() {
        let device = UIDevice.current
        lock.lock()
        cachedLevel = device.batteryLevel < 0 ? -1 : Int((device.batteryLevel * 100).rounded())
        cachedCharging = [.charging, .full].contains(device.batteryState)
        lock.unlock()
    }

    func level() -> Int { lock.lock(); defer { lock.unlock() }; return cachedLevel }
    func charging() -> Bool { lock.lock(); defer { lock.unlock() }; return cachedCharging }
}
```

Go calls `level()` and `charging()` on a background queue and `UIDevice` is main-actor only, so the class caches the
values. The `GoBridge` above passes it in and implements `refresh()`. When
`UIDevice.batteryLevelDidChangeNotification` or `UIDevice.batteryStateDidChangeNotification` fires, call
`battery.update()` on the main thread, then `model.refresh()`. The simulator reports no level, so test on a device.
The Android shell does not implement `Battery` yet, so it shows "Battery: unavailable".

## Text fields

A text field needs an id, which `mobilegen` only assigns to fields with a handler; a field without one is read-only.
A field shows what the user typed. Each edit is sent to Go in order, off the main thread, and Go's value replaces the
field only when every edit to that field has been answered. Fast typing is therefore never overwritten by a slower reply,
and Go can still normalise or reject input once the user pauses. A normalised value moves the cursor to the end.

## Status

The Go side (component, `mobilert` session, `hellomobile` app) is tested here, and the `gobind` output was generated and inspected by hand, not by an automated test. The Kotlin and Swift
interpreters, the Gradle project and the Swift package have not been compiled by Kotlin or Swift tooling, and nothing has
run on a device. The first `make build-android` and `make build-ios` are the real test. The Swift output needs iOS 17 or
later.
