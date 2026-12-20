# Resource imports

An import spec whose path ends in a recognized non-Go extension is a
resource import, not a Go package import — the file is loaded (and,
where needed, compiled) at transpile time instead of at runtime. Paths
resolve relative to the `.xg` file's own directory, the same
convention `go:embed` uses — not fetched from a URL or module proxy.

Resource imports split into two tiers: **stable** (on by default) and
**experimental** (opt-in via `xgc -experimental` or
`XANGO_EXPERIMENTAL=1`, or `transpile.Options{Experimental: true}`).
Experimental means shelling out to a mature external tool this project
doesn't try to reimplement — xango still *recognizes* these extensions
without opting in (so it can give an actionable "enable experimental
mode" error instead of a confusing "not a valid Go import path" one),
but none of that code runs, and a directory literally named
`experimental` is skipped entirely by an ordinary `xgc`/`go generate`
walk so a checked-in experimental example can't break the default
build.

[`examples/resource-imports-demo`](examples.md#resource-imports-demo) shows a typed JSON import and a CSS import together.

## Stable

```go
import (
	config "config.json"          // -> config (decoded any) + configBytes ([]byte)
	cfg.(Config) "config.json"    // -> cfg (as Config, which you declare) + configBytes
)
```

- **`.json`** binds the alias to the decoded value (as `any`) and
  `<alias>Bytes` to the raw content. With an `alias.(TypeName)
  "file.json"` annotation — reusing Go's type assertion syntax for a
  new meaning that's never valid in a real import spec — xango instead
  decodes directly into `TypeName` and binds `alias` as that type.
  **`TypeName` MUST already be declared by you** (in the same package
  or an import); xango does not generate it or infer its shape from the
  file's data — it's exactly `json.Unmarshal(configBytes, &v)` with
  the boilerplate written for you, not schema inference, so the only
  failure mode is the ordinary one of your type not matching your
  data, identical to writing the unmarshal call yourself. An earlier
  version of this tried to infer and generate the struct from sample
  data instead; that traded a small amount of boilerplate for a real
  footgun (a field that's a whole number in your sample but a fraction
  in production data would infer `int` and then fail to unmarshal) and
  was dropped in favor of this.
- **`.jsonc`** is `.json` with `//` and `/* */` comments allowed
  (stripped by a small string-literal-aware preprocessor before
  parsing — not a full JSONC library), including the same annotation.
- **`.jsonl`** is one JSON value per line; `<alias>` binds to a slice
  instead of a single value — `[]TypeName` with an annotation, `[]any`
  without one.
- **`.css`** — see [CSS imports](#css-imports) below.

## CSS imports

A stylesheet is imported like a Go package: with its module-qualified
path, and a blank name.

```go
import (
	_ "github.com/me/app/components/button.css"
	"net/http"
)
```

xgc embeds the file and generates a `func init() { xango.RegisterStyle(id,
css) }` for it, so — as with a blank import of a Go package — whoever
imports the Go package gets its styles, wherever in the program that is:

- `xango.Document` (what `@title`/`@wasm` pages return, see
  [The `<html>` entrypoint](components.md#the-html-entrypoint)) puts every
  registered stylesheet in `<head>`, one `<style data-xango-style="<path>">`
  each, ahead of the page's own `Head`; `xango.Styles()` returns the same
  nodes for a hand-written `<head>`; `Document.NoStyles` turns it off.
- `domrt.Mount` installs them in the browser's `<head>` (skipping ones
  the server already rendered); `domrt.InstallStyles()` does it by hand.
- A page can pick its own: `// @styles components/base.css button.css`
  above the page function (full IDs or their ends, whole path segments)
  includes only those, `// @styles none` none -- the annotation becomes
  `xango.Document{Styles: ...}`, which you can also set by hand. Without it a
  page gets every registered sheet.
- A sheet imported by several files is registered once (its ID is its
  module-qualified path) and sheets keep package-initialisation order, so
  a package's dependencies' styles come first.

The path resolves, in order, relative to the `.xg` file (`"./dark.css"`,
`"style.css"`, as `go:embed` paths do), as a path in the current module
(`<module path>/dir/file.css`), and as a path in a required module (found
with `go list -m`, so replace directives, vendoring and the module cache
all work) — which is what lets a component library ship its CSS next to
its code. A named import, `theme "<path>/dark.css"`, doesn't register
anything: it binds the file's text to a constant, for code that wants to
place it itself. A CSS import without `_` or a name is an error.

The old `@stylesheets` annotation is gone; xgc says so, with this
replacement, if it sees one.

## Experimental

```go
import (
	schema "schema.hcl"    // -> a generated package: schema.Users{}, schema.Books{}
	books  "books.proto"   // -> a generated package via protoc/protoc-gen-go
	queries "queries.sql"  // -> a generated package via sqlc
)
```

- **`.hcl`** is xango's schema DSL (`table "x" { column "y" { type = ...
  } }`), parsed with `hashicorp/hcl/v2`. Generates a real Go
  subpackage at `internal/xggen/hcl/<alias>/` with model structs
  (`models.go`) and an initial `CREATE TABLE` migration
  (`migrations/0001_init.sql`), and rewrites the import to point at
  it — so `schema.Users{}` works like any normal imported type, which
  splicing a value into the importing file (as JSON does) couldn't
  give, since Go has no runtime notion of a type namespace. Scoped to
  snapshot generation: each run regenerates the models/migration from
  the current schema; there's no diffing against a previous version
  for incremental migrations.
- **`.proto`** shells out to the real `protoc`/`protoc-gen-go`
  toolchain (xango doesn't reimplement a protobuf compiler), using
  protoc-gen-go's `-M` file-mapping flag to place output at
  `internal/xggen/proto/<alias>/` under xango's control rather than
  requiring the `.proto` to declare its own `go_package`. Also runs
  `protoc-gen-go-grpc` if it's on `PATH`. Requires `protoc` +
  `protoc-gen-go` on `PATH`.
- **`.capnp`** shells out to `capnp`/`capnpc-go`. Unlike protoc-gen-go,
  capnpc-go has no external flag for output location — it takes both
  the package and Go import path solely from a
  `$Go.import("...")`/`$Go.package("...")` annotation the schema
  itself MUST declare (the real go-capnp convention), and writes
  output next to the source file; xango parses that annotation back out
  to know what to import. Requires `capnp` + `capnpc-go` on `PATH`.
- **`.sql`** shells out to the real `sqlc` toolchain (xango doesn't
  reimplement sqlc's query analysis/codegen). sqlc's own config
  (`sqlc.yaml`/`sqlc.json`, found by walking up from the `.sql` file)
  already fully owns pairing queries with a schema and choosing output
  location — xango doesn't generate or validate that config, only
  locate it, run `sqlc generate -f <config>`, and derive the Go import
  path from its `gen.go.package`/`out` fields. Requires `sqlc` on
  `PATH` and a real sqlc project config; xango does not verify the
  config actually lists this specific `.sql` file among its query
  sources (that would mean reimplementing sqlc's own config
  resolution), only that a config exists somewhere above it.

The experimental loaders live in
[`internal/transpile/experimental`](../../internal/transpile/experimental/), a
separate package from `internal/transpile` — wired in only via
`transpile.Options.ExperimentalLoaders`, so unless a caller explicitly
imports and supplies that package, its code is never reached, not just
flag-gated within the same files. `internal/transpile/experimental`'s
own package doc has more on the design.

### What the tests cover

Neither `protoc` nor `capnp` nor `sqlc` are installed in the sandbox
this was built in. The sqlc loader's "no config found" error path is
verified, and its actual invocation and import-path derivation are
verified too, against a stubbed `sqlc` executable standing in for the
real tool (xango's own discovery/invocation/derivation logic is what's
under test, not sqlc's codegen correctness). `.proto`/`.capnp` are
verified only against their "tool not found" error path. JSON (both
paths), CSS imports, `@title`/`@wasm`, and HCL are exercised fully,
including `mustCompileAndRun`-style tests that actually `go run` the
generated code.
