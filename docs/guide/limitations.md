# Known limitations (v0)

- Generated `.go` files don't yet carry `//line` directives, so a panic inside transpiled code reports a line number in
  the generated file, not the original `.xg` source.
- No LSP support yet (completion, hover, go-to-definition, diagnostics) — that needs an LSP proxy translating `.xg`
  positions to `gopls`'s view of the generated file, which in turn needs the `//line` directives above. Syntax
  highlighting alone is covered by [`editors/vscode-xango`](editor-support.md).
- Children/attribute list diffing in `domrt` is a straightforward keyed-or-positional reconciliation, not a minimal-move
  (LIS-based) algorithm — correct, but not necessarily the fewest possible DOM moves for a heavily-reordered keyed list.
  No benchmark in this repository backs that claim with real numbers: `domrt`'s `patch`/`patchChildren`/`patchAttrs`
  ([`domrt.go`](../../domrt/domrt.go)) are `js`/`wasm`-only (real `syscall/js` DOM calls), so a plain native
  `go test -bench` can't exercise them. Measuring them needs either a headless-browser benchmark harness (timing via JS
  `performance.now()`) driving a realistic reorder/insert against a large keyed list, or splitting `patchChildren`'s own
  diff/plan computation out from applying that plan to real DOM nodes, so the planning half alone could get a native
  benchmark.
- `mobilegen` and `mobilert` are prototypes; see [Packages](packages.md#mobilegen-and-mobilert).
