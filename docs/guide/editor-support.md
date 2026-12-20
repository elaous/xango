# Editor support

[`editors/vscode-xango`](../../editors/vscode-xango/README.md) is a minimal VS Code extension: `.xg` file association plus
syntax highlighting (real Go tokenization with `<Tag>`/`{expr}` highlighting layered on top via a TextMate injection
grammar — see that directory's README for why a naive combined pattern list doesn't work here). No
completions/hover/diagnostics yet; see [Known limitations](limitations.md).

It also includes a second, general-purpose injection — not xango-specific, works in any `.go` file — for
`//language=`-annotated embedded-language raw strings, e.g. `` `//language=SQL\nSELECT...` `` gets SQL highlighting inside
the string. This is JetBrains' own Language Injection convention from GoLand/IntelliJ, reused as-is rather than inventing a
new spelling (`@` isn't a Go token outside a string or comment, so there's no Go precedent for an `@`-prefixed marker to
begin with). Same idea as `es6-string-html`/`vscode-styled-components` for JS template literals. See that directory's
README for the one real constraint: the marker MUST share a line with the opening backtick.

`make vscode-package` builds the `.vsix`, and `make grammar-test-setup` then `make grammar-test` run the grammar suite;
see [Development](development.md).
