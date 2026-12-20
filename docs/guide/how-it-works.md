# How it works

Two separate steps, run at two separate times:

1. **Transpile time** (`go tool xgc <dir>`, or `go generate ./...` with a
   `//go:generate go tool xgc .` directive in your project): every `*.xg` file's
   `<Tag>` expressions are rewritten into plain `xango.El`/`xango.Text`
   calls, emitted as an ordinary `*.xg.go` file next to it. This file
   is committed like `templ`'s own `*_templ.go` convention, so
   `go build`/`go test` never need `xgc` on the critical path.
2. **Run time**: your component function runs as plain compiled Go —
   there's no interpreter, template engine, or reflection involved —
   and returns a `xango.Node`, a plain tree (element / text / fragment /
   raw) that carries no opinion about how it gets displayed. The same
   tree feeds whichever renderer(s) your program calls:

```mermaid
flowchart LR
    A[".xg source<br/>&lt;Tag&gt; as Go expressions"] -- "go tool xgc<br/>(transpile time)" --> B[".xg.go source<br/>xango.El / xango.Text calls"]
    B -- "go build" --> C["your compiled program"]
    C -- "Component(props)" --> D(("xango.Node tree<br/>(renderer-agnostic)"))
    D -- "xango.Render / RenderString" --> E["HTML string<br/>net/http, Gin, Echo, any io.Writer server"]
    D -- "domrt.Mount / Update<br/>GOOS=js GOARCH=wasm" --> F["real DOM<br/>diff/patch on every re-render"]
    D -- "gio.Renderer.Layout" --> G["native Gio window<br/>desktop/mobile"]
```

The `xango.Node` tree itself never knows which of these it's headed for
— `xango.Render`/`domrt.Mount`/a `gio.Renderer` are just three
different functions that each walk the exact same tree shape and do
something different with it (see [`render.go`](../../render.go),
[`domrt/domrt.go`](../../domrt/domrt.go), and [`gio/render.go`](../../gio/render.go),
in that order, if you want to read the actual walk each one does — `gio` is its
own separate Go module, like some of the examples are, so it can depend on
`gioui.org` without adding it to this one; see [`gio/README.md`](../../gio/README.md)).
Nothing about writing a component needs to know or care which renderer(s) will
eventually consume it.

## Why tags can just be Go expressions

Go's generics use `Foo[T]`, not `Foo<T>`, so unlike TSX there's no
ambiguity between a tag and a generic instantiation to resolve. The
only remaining question is distinguishing a tag-open from the
less-than operator (`a < b`), which `.xg` resolves the same way JSX
parsers do: `<` only means "less than" immediately after something
that completes a value (an identifier, a literal, or a closing
`)`/`]`/`}`). Everywhere else — after `return`, `(`, `,`, `=`, `{`, or
at the start of a statement — a `<` can only legally begin a new
expression, so that's exactly where a tag is allowed to start.

`{expr}` holes, in both attribute values and child position, are
always a single Go expression, exactly like JSX. There's no separate
`if`/`for` template syntax: loops and conditionals are ordinary Go,
usually via an inline closure —

```go
<ul>{func() []xango.Node {
	var items []xango.Node
	for _, s := range list {
		items = append(items, <li>{s}</li>)
	}
	return items
}()}</ul>
```

— which is itself just a Go expression, so tags inside its body are
expanded by the same recursive scan, with no extra grammar required.

## See also

- [Components](components.md): props, children, instance state and page annotations.
- [Packages](packages.md): what each package in the module does.
- [Known limitations](limitations.md): what the transpiler and `domrt` do not do yet.
