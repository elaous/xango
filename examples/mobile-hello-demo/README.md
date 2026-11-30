# mobile-hello-demo

One xango component (`hello.xg`), emitted as Jetpack Compose and SwiftUI source by `mobilegen`.

```
make generate   # hello.xg.go, then android/Hello.kt and ios/Hello.swift
make test
```

The committed `android/Hello.kt` and `ios/Hello.swift` are checked against the generator by `go test`. They have not been
compiled by Kotlin or Swift tooling. The Swift output needs iOS 17 or later.
