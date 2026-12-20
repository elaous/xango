# Examples

Every directory under [`examples/`](../../examples/) has its own `Makefile` wrapping the commands shown here. `make run`
and `make generate` work in each one. The server-side, Gio and mobile examples also have `make test`; the WASM examples
also have `make wasm`, `make serve` and `make clean`; `gio-counter-demo` and `mobile-hello-demo` add their own build
targets. The commands below run from the repository root unless they
start with `cd`.

[`examples/echo-ssr-demo`](../../examples/echo-ssr-demo/), [`gin-ssr-demo`](../../examples/gin-ssr-demo/),
[`gio-counter-demo`](../../examples/gio-counter-demo/) and [`mobile-hello-demo`](../../examples/mobile-hello-demo/) are
their own Go modules (each has a `go.mod`); the rest build inside the root module.

## Server-side rendering

### ssr-demo

[`examples/ssr-demo`](../../examples/ssr-demo/) — components with props, a conditional branch, and a rendered list, run
server-side. It is the smallest complete example in this repo.

```
go run ./cmd/xgc .
go run ./examples/ssr-demo
go test ./examples/ssr-demo/...
```

### resource-imports-demo

[`examples/resource-imports-demo`](../../examples/resource-imports-demo/) — a JSON config decoded straight into a
hand-declared `SiteConfig` (`config.(SiteConfig) "config.json"`, bound directly from the `.xg` import block) and a page
component whose `@title` doc-comment annotation wraps it in `xango.Document{}.Render()` automatically, with its
stylesheet pulled in by `import _ "<module path>/style.css"`. See [Resource imports](resource-imports.md) and
[The `<html>` entrypoint](components.md#the-html-entrypoint).

```
go run ./cmd/xgc .
go run ./examples/resource-imports-demo
go test ./examples/resource-imports-demo/...
```

### http-server-demo

[`examples/http-server-demo`](../../examples/http-server-demo/) — SSR the way it's actually meant to be used: served over
real HTTP (`xango.Render` takes any `io.Writer`, and `http.ResponseWriter` satisfies that directly — no xango changes
needed). Verified against a real `httptest.Server` TCP listener, and by curling a locally-run instance:

```
go run ./cmd/xgc .
go test ./examples/http-server-demo/...
go run ./examples/http-server-demo &
curl 'http://localhost:8089/?name=World'
```

### gin-ssr-demo and echo-ssr-demo

[`examples/gin-ssr-demo`](../../examples/gin-ssr-demo/) and [`examples/echo-ssr-demo`](../../examples/echo-ssr-demo/) —
the same "xango over plain net/http" SSR demo ([http-server-demo](#http-server-demo)), served by
[Gin](https://github.com/gin-gonic/gin) and [Echo](https://github.com/labstack/echo) instead: `xango.Render` only needs an
`io.Writer`, and both frameworks' own response writer (`*gin.Context.Writer`, `c.Response().Writer`) satisfy that
directly -- routing, binding, and the rest of each framework's middleware stack are completely untouched.

Both wire the same three real security middlewares ahead of the page route: secure headers (the
`X-Frame-Options`/CSP/HSTS/etc. coverage gofiber/fiber's own helmet middleware provides), a non-wildcard CORS policy, and
a per-client rate limit. Echo has all three built in; Gin needs `gin-contrib/secure` and `gin-contrib/cors` plus one small
hand-rolled `golang.org/x/time/rate` limiter, since Gin ships no rate limiter of its own.

Verified end-to-end against a real `httptest.Server` with a real `net/http` client for both: every security header's exact
value, a trusted origin's preflight getting `Access-Control-Allow-Origin` echoed back while an untrusted origin gets
nothing, and a burst of requests from one client genuinely getting a real `429` past the configured limit. Comparing the
two also surfaced a real behavioral difference worth knowing: Echo's `Secure` middleware only emits
`Strict-Transport-Security` over a connection it considers actually secure, while `gin-contrib/secure` emits it
unconditionally -- see [`examples/echo-ssr-demo`'s README](../../examples/echo-ssr-demo/README.md):

```
cd examples/gin-ssr-demo   # or examples/echo-ssr-demo
go test ./...
go run .
```

## Browser (WASM)

Each WASM example is built with `GOOS=js GOARCH=wasm`, needs `wasm_exec.js` from the Go installation next to it, and is
served as static files.

### wasm-counter

[`examples/wasm-counter`](../../examples/wasm-counter/) — a stateful counter compiled to WASM and mounted client-side,
proving domrt's diff/patch against a real browser:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-counter/main.wasm ./examples/wasm-counter/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-counter/
cd examples/wasm-counter && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-struct-counter-demo

[`examples/wasm-struct-counter-demo`](../../examples/wasm-struct-counter-demo/) — the same counter, but `Counter`
delegates to an unexported `counter` struct with a `Label` helper method alongside `Render`, instead of building its
`xango.Node` inline -- called exactly the same way (`<Counter .../>` -> `Counter(CounterProps{...})`) as any other
component, since Go won't let a type and a func share a name in the first place (see
[Components with instance state](components.md#components-with-instance-state-or-helper-methods)). Verified against a
real browser: correct initial/updated label text through several clicks, and DOM node identity preserved across updates
(proving `Render()`'s output really goes through `domrt`'s diff/patch, not a fresh mount each time):

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-struct-counter-demo/main.wasm ./examples/wasm-struct-counter-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-struct-counter-demo/
cd examples/wasm-struct-counter-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-browser-api-demo

[`examples/wasm-browser-api-demo`](../../examples/wasm-browser-api-demo/) — `domrt/browser`'s `Fetch` and `LocalStorage`
wrappers, reading a local `config.json` and round-tripping a stored value:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-browser-api-demo/main.wasm ./examples/wasm-browser-api-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-browser-api-demo/
cd examples/wasm-browser-api-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-sw-demo

[`examples/wasm-sw-demo`](../../examples/wasm-sw-demo/) — a cache-first service worker compiled from `.xg`, proving a
Go/WASM binary can run as a real browser service worker (not just page-context script):

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-sw-demo/sw.wasm ./examples/wasm-sw-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-sw-demo/
cd examples/wasm-sw-demo && python3 -m http.server 8080
# open http://localhost:8080/ -- devtools > Application > Service Workers
# shows it installed, activated, and claimed the page.
```

### wasm-canvas-demo

[`examples/wasm-canvas-demo`](../../examples/wasm-canvas-demo/) — `domrt/html`'s `Context2D`/`Context3D`: fills a 2D
canvas with a solid color and draws a full-viewport quad on a WebGL canvas with a solid-color shader, then reads a pixel
back from each (via the same package's `GetImageData`/`ReadPixels`) to prove the draw calls actually landed. Verified
against a real headless Chromium (falls back to software WebGL there, which is expected and fine):

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-canvas-demo/main.wasm ./examples/wasm-canvas-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-canvas-demo/
cd examples/wasm-canvas-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-platform-demo

[`examples/wasm-platform-demo`](../../examples/wasm-platform-demo/) — `domrt`'s newer platform wrappers together:
IndexedDB (open/upgrade/put/get), `IntersectionObserver`/`ResizeObserver`, drag-and-drop
(`Element.OnDragStart`/`OnDragOver`/`OnDrop` + `DataTransfer`), `MediaDevices.GetUserMedia`, and the Clipboard API, each
writing its result into its own element. Verified against a real headless Chromium: a fake camera device
(`--use-fake-device-for-media-stream`) producing a real video track, a real IndexedDB round trip, and drag-and-drop driven
by Playwright's actual mouse-based drag (which the browser turns into genuine `dragstart`/`dragover`/`drop` events), not
just a compile check:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-platform-demo/main.wasm ./examples/wasm-platform-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-platform-demo/
cd examples/wasm-platform-demo && python3 -m http.server 8080
# open http://localhost:8080/ -- camera/clipboard permissions need
# to be granted (browsers prompt automatically over plain HTTP on
# localhost; a real deployment needs HTTPS for both).
```

### wasm-typed-elements-demo

[`examples/wasm-typed-elements-demo`](../../examples/wasm-typed-elements-demo/) — `domrt/html`'s typed element subtypes
and `domrt/browser`'s File API: `Element.AsCanvas`/`AsAnchor`/`AsButton`/`AsSelect`/`AsInput` cast a plain `Element` to
`CanvasElement`/`AnchorElement`/`ButtonElement`/`SelectElement`/`InputElement`, each exercised through its actual
type-specific methods, plus reading a real uploaded file's contents back through `browser.File.ReadAsText` and minting a
`blob:` URL with `CreateObjectURL`. Verified against a real headless Chromium: a real mouse click (on top of a synthesized
`Click()` call) and a real file upload via Playwright's `setInputFiles`, not just a compile check:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-typed-elements-demo/main.wasm ./examples/wasm-typed-elements-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-typed-elements-demo/
cd examples/wasm-typed-elements-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-dom-extras-demo

[`examples/wasm-dom-extras-demo`](../../examples/wasm-dom-extras-demo/) — `domrt/html`'s dimension/scroll/style surface,
`QuerySelector`/`QuerySelectorAll` (on `Document` for document-wide CSS-selector lookup, and on `Element` scoped to that
element's own subtree — nil/empty on no match, and a void element like `<input>` simply has no descendants to find,
exactly as in the browser), `domrt/svg` (`CreateElement`, plus `html.Element`'s `ClassListAdd`/`ClassListContains`),
`ImageElement`, `FormElement`, `DispatchCustomEvent`/`OnCustomEvent`, `Window.OnError`/`OnUnhandledRejection`, and
`domrt/browser`'s `FormData`, `Cookies`, and Geolocation.

Verified against a real headless Chromium: real viewport/document/element dimensions (not just that the getters don't
panic), scrolling an overflowing div and reading its new `ScrollTop` back, an inline style round trip plus a real
`Window.ComputedStyle` resolution, an SVG `<circle>` with a non-zero rendered bounding box, a real PNG (generated with
`image/png`, not hand-typed bytes) loading and reporting its actual decoded `NaturalWidth`/`NaturalHeight`, a real
form-submit event building a `FormData` from the form's actual controls, a cookie round trip confirmed encoded correctly on
the wire (via the browser's own cookie jar, not just decoded by the same code that encoded it), a dispatched-and-received
`CustomEvent`, a genuine uncaught exception and unhandled promise rejection from an inline `<script>` this Go program
doesn't control (caught by `OnError`/`OnUnhandledRejection`), a geolocation reading via Playwright's mocked coordinates,
and CSS-selector queries where a document-wide `.item` count (4) genuinely differs from a fixture-scoped one (3), proving
element-level queries search only their own subtree:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-dom-extras-demo/main.wasm ./examples/wasm-dom-extras-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-dom-extras-demo/
cd examples/wasm-dom-extras-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-worker-demo

[`examples/wasm-worker-demo`](../../examples/wasm-worker-demo/) — two separate Go/WASM binaries: the page (`main.xg`)
spawns a dedicated Web Worker running `worker/worker.go` via `browser.NewWorker`, and exchanges messages with it via
`PostMessage`/`OnMessage`. The worker counts primes up to N by trial division and posts the count back. Verified against a
real headless Chromium: two separate message round trips (proving the worker stays alive rather than answering once and
exiting) each returning the correct, independently-known prime count (25 for N=100, 15 for N=50) — computed by the
*worker's* binary, not the page's:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-worker-demo/main.wasm ./examples/wasm-worker-demo/
(cd examples/wasm-worker-demo/worker && GOOS=js GOARCH=wasm go build -o ../worker.wasm .)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-worker-demo/
cd examples/wasm-worker-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

### wasm-router-demo

[`examples/wasm-router-demo`](../../examples/wasm-router-demo/) — a minimal two-page SPA built on `browser.Router`.
Verified against a real headless Chromium: `Navigate` updates the page and the URL and pushes exactly one new history
entry; a real click on the browser's own Back button (not a simulated event) fires the same `OnNavigate` callback and
reverts both, Forward replays it; and `Replace` updates the page without growing `history.length`, unlike `Navigate` —
proving the "one callback for any URL change" design actually holds across all three paths, not just the programmatic
one:

```
go run ./cmd/xgc .
GOOS=js GOARCH=wasm go build -o examples/wasm-router-demo/main.wasm ./examples/wasm-router-demo/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" examples/wasm-router-demo/
cd examples/wasm-router-demo && python3 -m http.server 8080
# open http://localhost:8080/
```

## Native

### gio-counter-demo

[`examples/gio-counter-demo`](../../examples/gio-counter-demo/) — the same stateful counter [wasm-counter](#wasm-counter)
mounts into a real browser DOM via `domrt`, mounted instead into a real native window via [Gio](https://gioui.org) through
`gio` ([`gio/`](../../gio/README.md), its own separate Go module -- see that module's own README for how the renderer
works and what it covers): proof `xango.Node` is renderer-agnostic in the sense that actually matters, since a genuinely
different target platform (a native GPU window, not a browser) is a new consumer of the tree rather than a rewrite of it.
`shared/counter.xg` has no `js`/`wasm` or Gio import at all -- only `xango.El`/`xango.Text`/`xango.On`.

Verified via Gio's own headless GPU backend (no display server needed): a real (software-rasterized where no GPU device is
present) frame is rendered, read back pixel-for-pixel, a real `widget.Clickable.Click()` drives the "+"/"-" buttons'
handlers, and both the counter's state *and* the rendered pixels genuinely change -- see
[that example's README](../../examples/gio-counter-demo/README.md) for a real, non-obvious one-frame glyph-atlas latency
this surfaced in Gio itself:

```
cd examples/gio-counter-demo
go test ./...   # headless verification, no display required
go run .        # the real interactive window, needs a display
```

### mobile-hello-demo

[`examples/mobile-hello-demo`](../../examples/mobile-hello-demo/) — one xango component used two ways on Android and iOS:
as Jetpack Compose and SwiftUI source generated by `mobilegen`, and as a live app where `mobilert` keeps the state in Go
and a native interpreter draws the JSON tree. Its [README](../../examples/mobile-hello-demo/README.md) lists the setup and
build targets and their requirements; from the repository root they run as `make mobile-setup-android`,
`mobile-build-android`, `mobile-setup-ios`, `mobile-build-ios` and `mobile-build`. None of them is part of `make check`.
