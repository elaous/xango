# Development

How to build and check this repository. [CONTRIBUTING.md](../../CONTRIBUTING.md) has the rules for sending a change and
the licence terms for contributions.

`make check` is the full local CI. Every target `make check` runs MUST pass before a change is sent. It regenerates code
and docs before the `generate-check` and `docs-check` steps, so stale generated files fail the check. The targets:

| Target | What it does |
| --- | --- |
| `make generate` / `generate-check` | regenerate every `*.xg.go` with `go run ./cmd/xgc .`; fail when a tracked file changed |
| `make docs` / `docs-check` | regenerate the `go doc -all` dumps under `docs/`; fail when a tracked dump changed |
| `make fmt-check` | fail when `gofmt` would reformat a file |
| `make vet` / `wasm-vet` | `go vet ./...` native, and `GOOS=js GOARCH=wasm` (`domrt` is js/wasm-only) |
| `make test` | `go test ./...` for the root module |
| `make modules` | tidy, vet and test the nested modules (`gio`, `examples/*/go.mod`); the Gio ones are vetted as wasm |
| `make lint` / `wasm-lint` / `lint-modules` | `golangci-lint` native, as wasm, and inside each nested module |
| `make grammar-test-setup` / `grammar-test` | fetch the VS Code grammars once, then run the `editors/vscode-xango` suite |
| `make vscode-package` | build the `.vsix` for the VS Code extension; not part of `make check` |

`make lint` needs `golangci-lint` v2.15.0 on `PATH`. [`scripts/targeted-tests.sh`](../../scripts/targeted-tests.sh) runs
only what a change touches (see [CONTRIBUTING.md](../../CONTRIBUTING.md)). The native Gio tests need system libraries
(Wayland, X11, EGL, Vulkan); the nightly workflow installs them, and `make modules` vets `gio` as wasm so a laptop without
them still passes. Set `GIO_NATIVE=1` to vet and test the Gio modules natively instead.

The mobile targets (`make mobile-setup-android`, `mobile-build-android`, `mobile-setup-ios`, `mobile-build-ios`,
`mobile-build`) are not part of `make check`; see [mobile-hello-demo](examples.md#mobile-hello-demo).
`make mobile-docker-build-android` builds the APK inside Docker, with no local JDK, Gradle, Android SDK or Go; see
[the demo's README](../../examples/mobile-hello-demo/README.md#build-in-docker).
