# Components

A component is a plain Go function taking a typed props struct:

```go
type ButtonProps struct {
	Label   string
	OnClick xango.EventHandler
}

func Button(props ButtonProps) xango.Node {
	return <button onClick={props.OnClick}>{props.Label}</button>
}
```

`<Button label="Save" onClick={handleSave}/>` (uppercase tag name)
compiles to `Button(ButtonProps{Label: "Save", OnClick: handleSave})` —
attribute names map to struct fields by capitalizing the first letter.
If the tag has children, they're collected into a `Children
[]xango.Node` field. Lowercase tag names (`<div>`, `<span>`, custom
elements like `<my-widget>`) are real HTML elements and compile to
`xango.El(...)` instead.

## Components with instance state or helper methods

`<Name attr>{children}</Name>` always compiles to
`Name(NameProps{...})` — there's no second tag form for a component
that wants real instance state or extra methods beyond just rendering
(a class component, in React terms). None is needed: Go doesn't allow a
type and a func to share a name, so `Name`'s callable surface is always
that one plain function — but nothing stops its body from delegating
to an unexported struct instead of building the returned `xango.Node`
inline:

```go
type CounterProps struct {
	Count int
	OnInc xango.EventHandler
}

// Counter is called exactly like any other component:
// <Counter count={5} onInc={handleInc}/> -> Counter(CounterProps{...}).
func Counter(props CounterProps) xango.Node {
	return counter{props}.Render()
}

// counter is unexported -- callers never see it, only Counter's usual
// Name(NameProps) xango.Node signature.
type counter struct {
	Props CounterProps
}

// Label is a helper method alongside Render, the kind of thing a
// one-shot function body would otherwise have to recompute inline.
func (c counter) Label() string {
	return strconv.Itoa(c.Props.Count)
}

func (c counter) Render() xango.Node {
	return <button onClick={c.Props.OnInc}>{c.Label()}</button>
}
```

See [`examples/wasm-struct-counter-demo`](examples.md#wasm-struct-counter-demo) for a full working example.

## The `<html>` entrypoint

`xango.Document{Title, Head, Body}.Render()` builds the
`<html><head>...</head><body>...</body></html>` wrapper almost every
top-level page needs, so pages don't each hand-roll it:

```go
func Page(props PageProps) xango.Node {
	return xango.Document{
		Title: "My App",
		Head:  []xango.Node{xango.Style(someCSSContent)},
		Body:  <h1>Hello, {props.Name}!</h1>,
	}.Render()
}
```

`Head` is just `[]xango.Node` — append whatever `<meta>`/`<link>`/
`<script>` nodes a page needs. `xango.Style(css string) xango.Node` wraps
a `<style>` tag around raw CSS content, the same way `xango.Raw` does for
any other trusted HTML. `Body` takes one node, so use `<>...</>`
(`xango.Frag`) to group several top-level children there.

### `@title`

For the common case — a static title known at transpile time — an
`@title` doc-comment annotation does this for you, so `Page` only needs
to return its actual content (stylesheets come from
[CSS imports](resource-imports.md#css-imports), and `xango.Document` adds them to the head itself):

```go
// @title My App
func Page(props PageProps) xango.Node {
	return <h1>Hello, {props.Name}!</h1>
}
```

xgc reads these directly above a `func ... xango.Node` declaration
and rewrites every one of that function's own top-level `return`
statements into the `xango.Document{...}.Render()` form above — so
conditional early returns (`if props.Name == "" { return <p>...</p> }`)
all get wrapped too, while a `return` inside a nested closure (e.g. the
immediately-invoked `func() []xango.Node {...}()` idiom used for
rendering a list) is left alone, since that's a different function's
return value, not the page's.

Omitting `@title` falls back to a package-level `DefaultTitle` identifier, which you MUST declare once yourself. `xango`
does not declare it for you — the same "trust the Go compiler" stance as the
[JSON typed-import annotation](resource-imports.md#stable): an undeclared `DefaultTitle` just fails with an ordinary
undefined-identifier error. Use `xango.Document` directly instead when a page's title or stylesheets genuinely need to
vary at runtime, not just per document/request content within an otherwise-static page.

### `@wasm`

A further annotation, `@wasm`, covers the other boilerplate every
WASM-consuming SSR page in this repo otherwise hand-wrote — the
`wasm_exec.js` loader plus a `WebAssembly.instantiateStreaming`
bootstrap script:

```go
// @wasm /static/main.wasm
func CanvasPage(props CanvasPageProps) xango.Node {
	return <textarea id="canvas">{props.Content}</textarea>
}
```

`@wasm`'s value is a URL, not a file path — the
compiled `.wasm` binary doesn't exist yet when its SSR page is
transpiled (it's built separately, from a different package, usually
afterward), so there's nothing to read at transpile time, only a
location to generate `<script>` tags for. `wasm_exec.js`'s URL is
derived from the `.wasm` URL's own directory (`/static/main.wasm` →
`/static/wasm_exec.js`). Both `<script>` tags are appended *after* the
function's own returned content, inside `<body>`, not into `Head` —
scripts that call `document.getElementById` need the elements they
target to already exist.

### `@styles`

`// @styles` above a page function picks which registered stylesheets the page includes; see
[CSS imports](resource-imports.md#css-imports).

### Why `@key value` annotations

These are deliberately a third comment shape, not a reuse of either
existing convention in this codebase: a tool directive (`//go:generate`,
`//encore:api`) triggers an external command or build-time codegen,
and `//language=SQL` (see [Editor support](editor-support.md)) is a pure editor hint
with zero effect on the compiled program. `@title`/`@wasm`
are neither — they're informational metadata that a real tool
(xgc) turns into code — so they get the `@key value` shape instead,
mirroring swaggo/swag's `// @Summary`/`// @Router` handler annotations
(real, widely-used Go prior art for exactly this kind of per-function
informational comment).
