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
    override init() {
        super.init()
        UIDevice.current.isBatteryMonitoringEnabled = true
    }

    func level() -> Int {
        let level = UIDevice.current.batteryLevel
        return level < 0 ? -1 : Int((level * 100).rounded())
    }

    func charging() -> Bool {
        [.charging, .full].contains(UIDevice.current.batteryState)
    }
}
```

The `GoBridge` above already passes it in and implements `refresh()`. Call `model.refresh()` when `UIDevice.batteryLevelDidChangeNotification` or
`UIDevice.batteryStateDidChangeNotification` fires. The simulator reports no level, so test on a device.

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
