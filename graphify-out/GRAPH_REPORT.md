# Graph Report - xango  (2026-12-18)

## Corpus Check
- 199 files · ~87,680 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 48 file(s) not represented in the graph (top: (none) 27, .xg 18, .pro 1)

## Summary
- 2217 nodes · 5659 edges · 152 communities (97 shown, 55 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 648 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8cbe1392`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- node.go
- XangoModel
- Element
- DomNode
- Context3D
- Text
- embedded-highlight.tmLanguage.json
- testing.T
- transpile.go
- El
- xango.Node
- syscall/js.Value
- domrt.go
- mobilegen_test.go
- captures
- cssgen.go
- gio.Renderer
- patch_test.go
- resource_imports_test.go
- Node
- mediadevices.go
- Session
- experimental_test.go
- Window
- syscall/js.Func
- with
- XangoModel
- Context2D
- XangoView.kt
- Await
- .create
- LoaderInput
- .Get
- Renderer
- view
- html.Element
- lib.js
- .view
- handler
- wasm-browser-api-demo/main.xg.go
- echo-ssr-demo
- JSError
- vscode-xango/package.json
- attributes
- Canvas2D
- Response
- FormElement
- gin-ssr-demo/main_test.go
- pr.yml
- page_metadata.go
- New
- geolocation.go
- browser/router.go
- browser package API dump
- XangoNode
- body
- with
- .golangci.yml
- Xango (JSX-style Go renderer)
- interpolation
- codeql
- Project rules: comments, model selection, skills, PRs
- cookies.go
- repository
- ref_fs
- test/package.json
- tokenize.js
- wasm_exec.js and main.wasm bootstrap
- with
- Greeting
- generateHCLMigration
- beginCaptures
- highlight-test.js
- tag-in-comment-test.js
- Plan: restore knowledge graph integrity
- Page
- security.yml
- TestHost
- Socket
- MainActivity.kt
- endCaptures
- on
- DataTransfer
- Style
- domrt/worker/worker.go
- xango.tmLanguage.json
- updates
- steps
- internal/transpile
- xango.Node tree (renderer-agnostic)
- storageArea
- sw.FetchEvent
- xango-tags.tmLanguage.json
- openTag
- tagFragment
- tagNamed
- HelloViewModel
- hellomobile.App
- contact_links
- NewEvent
- github.com/elaous/xango
- .render
- rectFromJS
- failingWriter
- scripts
- hellomobile/hello.xg component
- gosec
- govulncheck
- Xango Logo
- Xango VS Code Extension Icon
- env
- .GetImageData
- domrt/worker API doc
- mobilegen API doc
- Package.swift
- wasm-sw-demo hello.txt (version-1)
- sw-bootstrap.js
- worker-bootstrap.js
- webglError
- mobilert API doc

## God Nodes (most connected - your core abstractions)
1. `Element` - 120 edges
2. `Node` - 98 edges
3. `Context3D` - 82 edges
4. `El()` - 82 edges
5. `Text()` - 66 edges
6. `Context2D` - 56 edges
7. `DomNode` - 41 edges
8. `A()` - 39 edges
9. `Window` - 34 edges
10. `transpileExpr()` - 31 edges

## Surprising Connections (you probably didn't know these)
- `Cause (unverified)` --references--> `Node`  [INFERRED]
  docs/plans/graph-integrity.md → node.go
- `hellomobile/hello.xg component` --conceptually_related_to--> `Node`  [INFERRED]
  examples/mobile-hello-demo/README.md → node.go
- `gio.Renderer` --semantically_similar_to--> `domrt (client-side DOM patching)`  [INFERRED] [semantically similar]
  gio/README.md → examples/gio-counter-demo/README.md
- `gio.Renderer` --semantically_similar_to--> `xango.Render (server-side HTML renderer)`  [INFERRED] [semantically similar]
  gio/README.md → examples/echo-ssr-demo/README.md
- `shared Counter component` --implements--> `Node`  [EXTRACTED]
  examples/gio-counter-demo/README.md → node.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **SSR demos with security middleware stack** — examples_echo_ssr_demo_readme_echo_ssr_demo, examples_gin_ssr_demo_readme_gin_ssr_demo, examples_http_server_demo [EXTRACTED 0.85]
- **Project governance documents** — contributing_contributing, commercial_commercial_licence, security_security_policy, code_of_conduct_code_of_conduct [EXTRACTED 0.85]
- **VS Code xango highlighting features** — editors_vscode_xango_readme_injectiongrammar, editors_vscode_xango_readme_languageinjection, editors_vscode_xango_readme_resourceimports, editors_vscode_xango_readme_genericcomponenttags [EXTRACTED 0.90]
- **Native UI pipeline: Node tree to JSON to Session** — docs_xango_node, docs_mobilegen_json, docs_mobilert_session, docs_mobilert_dispatch [EXTRACTED 0.95]
- **Renderers of xango.Node** — xango_render, domrt, gio_readme_renderer, xango_node [EXTRACTED 0.95]
- **Renderers consuming the xango.Node tree** — readme_xango_node, readme_xango_runtime, readme_domrt, readme_gio [EXTRACTED 0.95]
- **Transpile-time pipeline from .xg to Go** — readme_xg_syntax, readme_xgc, readme_internal_transpile, readme_resource_imports [EXTRACTED 0.95]
- **domrt browser runtime packages** — docs_domrt, docs_domrt_html, docs_domrt_svg, docs_domrt_sw, docs_domrt_worker [INFERRED 0.85]

## Communities (152 total, 55 thin omitted)

### Community 0 - "node.go"
Cohesion: 0.10
Nodes (19): AttrVal(), TestAttrVal(), remoteAddrIdentifier(), main(), TestPageAndSecurityMiddleware(), perClientRateLimit(), newRouter(), main() (+11 more)

### Community 1 - "XangoModel"
Cohesion: 0.06
Nodes (13): Hello, .body, SampleBridge, XangoBridge, XangoModel, XangoNode, XangoStyle, XangoTree (+5 more)

### Community 2 - "Element"
Cohesion: 0.05
Nodes (9): toAnySlice(), wrapAll(), CreateElement(), main(), render(), Document, Element, IntersectionObserver (+1 more)

### Community 5 - "Text"
Cohesion: 0.10
Nodes (38): TestChild(), Style(), styleWanted(), TestDocumentRender(), TestDocumentRenderWithoutTitle(), TestStyleCannotEndItsOwnElement(), A(), B() (+30 more)

### Community 7 - "embedded-highlight.tmLanguage.json"
Cohesion: 0.06
Nodes (41): name, name, name, 1, 2, comment, 0, begin (+33 more)

### Community 8 - "testing.T"
Cohesion: 0.14
Nodes (39): TestConfigIsTheDecodedConfigJSON(), mustFormat(), TestApostropheInChildTextDoesNotSwallowFollowingTag(), TestBareAttr(), TestComponentAttrsAreNotValidatedAsHTML(), TestComponentWithChildren(), TestCustomElementWithHyphenIsAlwaysAllowed(), TestDataAndAriaAttrsAreAlwaysAllowed() (+31 more)

### Community 9 - "transpile.go"
Cohesion: 0.13
Nodes (29): isKnownAttr(), isKnownTag(), DeriveIdent(), isResourceImport(), atWord(), processImports(), rewriteImportBlock(), attrExprSource() (+21 more)

### Community 10 - "El"
Cohesion: 0.14
Nodes (39): Child(), PageProps, Page(), Page(), TestCounterRendersAndClicksThroughRealGio(), Counter(), Hello(), View() (+31 more)

### Community 11 - "xango.Node"
Cohesion: 0.07
Nodes (35): domrt API doc, domrt.InstallStyles, domrt.Mount, domrt.Root (live mount point), domrt.Root.Update (patch), mobilegen.Binding, mobilegen.JSON (native interpreter schema), mobilegen.Kotlin (Jetpack Compose emitter) (+27 more)

### Community 12 - "syscall/js.Value"
Cohesion: 0.08
Nodes (8): Database, ObjectStore, Transaction, Global(), awaitIDBRequest(), idbError(), OpenDatabase(), StopStream()

### Community 13 - "domrt.go"
Cohesion: 0.17
Nodes (28): anchorAfter(), applyAttr(), attachedAnchorAfter(), clearListener(), create(), createInner(), domEventToXangoEvent(), findSkip() (+20 more)

### Community 14 - "mobilegen_test.go"
Cohesion: 0.15
Nodes (31): generate(), main(), TestCommittedOutputMatchesGenerator(), tree(), jsonNode, Kotlin(), a(), click() (+23 more)

### Community 15 - "captures"
Cohesion: 0.07
Nodes (35): name, name, name, name, name, name, name, name (+27 more)

### Community 16 - "cssgen.go"
Cohesion: 0.13
Nodes (25): decl, rule, Tokens, Warning, applyDecl(), baseClassOf(), customProps(), declsOf() (+17 more)

### Community 17 - "gio.Renderer"
Cohesion: 0.11
Nodes (17): domrt (client-side DOM patching), gio-counter-demo README, shared Counter component, gio-counter-demo, gogio packaging targets, TestCounterRendersAndClicksThroughRealGio, wasm-counter, cssgen (CSS to ClassStyle generator) (+9 more)

### Community 18 - "patch_test.go"
Cohesion: 0.22
Nodes (29): document(), Mount(), childNames(), children(), describeNode(), equalStrings(), expectHTML(), innerHTML() (+21 more)

### Community 19 - "resource_imports_test.go"
Cohesion: 0.21
Nodes (31): TestBlankCSSImportRegistersTheStylesheet(), TestCSSImportErrors(), TestCSSImportFromARequiredModule(), TestNamedCSSImportBindsTheText(), setupModuleWithXango(), TestPageMetadataDoesNotWrapNestedClosureReturns(), TestPageMetadataErrorsWithoutASingleValueReturn(), TestPageMetadataFallsBackToDefaultTitleWhenOmitted() (+23 more)

### Community 20 - "Node"
Cohesion: 0.18
Nodes (18): accessibleNameOf(), axisOf(), changeHandler(), checkedOf(), classesOf(), clickHandler(), hasClass(), hasElementChild() (+10 more)

### Community 21 - "mediadevices.go"
Cohesion: 0.17
Nodes (12): MediaDeviceInfo, MediaStreamConstraints, ReadClipboardText(), WriteClipboardText(), EnumerateDevices(), GetUserMedia(), SetVideoSource(), NewIntersectionObserver() (+4 more)

### Community 22 - "Session"
Cohesion: 0.08
Nodes (20): NewApp(), NewAppWithBattery(), rev(), TestBatteryIsShownAndUpdated(), TestBatteryUnknownAndMissing(), TestNativeClientFlow(), TestRefreshAdvancesRevision(), TestStaleEventIsRejectedAndTreeStaysReadable() (+12 more)

### Community 23 - "experimental_test.go"
Cohesion: 0.20
Nodes (26): generate(), main(), Loaders(), experimentalOpts(), installFakeSqlc(), mustCompileAndRun(), setupModule(), shellQuote() (+18 more)

### Community 26 - "syscall/js.Func"
Cohesion: 0.11
Nodes (6): newKeyEvent(), newMouseEvent(), newWheelEvent(), KeyEvent, MouseEvent, WheelEvent

### Community 27 - "with"
Cohesion: 0.07
Nodes (27): defaults, run, name, runs-on, steps, timeout-minutes, jobs, full-tests (+19 more)

### Community 28 - "XangoModel"
Cohesion: 0.12
Nodes (5): Outgoing, XangoModel, headline(), Render(), XangoView()

### Community 30 - "XangoView.kt"
Cohesion: 0.15
Nodes (3): Hello(), hex(), modifier()

### Community 31 - "Await"
Cohesion: 0.19
Nodes (18): Await(), rejectionMessage(), ToPromise(), addSelfListener(), CacheAddAll(), CachePut(), CachesDelete(), CachesKeys() (+10 more)

### Community 32 - ".create"
Cohesion: 0.11
Nodes (6): GoBridgeFactory, Bridge, Bridge, BridgeFactory, Bridges, SampleBridge

### Community 33 - "LoaderInput"
Cohesion: 0.17
Nodes (22): sqlcConfig, TestClaimAliasRefusesASecondSchemaUnderOneAlias(), LoadCapnProto(), claimAlias(), LoadHCL(), LoadProto(), findSqlcConfig(), LoadSQL() (+14 more)

### Community 34 - ".Get"
Cohesion: 0.06
Nodes (5): AnchorElement, ButtonElement, ImageElement, InputElement, SelectElement

### Community 35 - "Renderer"
Cohesion: 0.11
Nodes (7): ClassStyle, paintBox(), Renderer, HelloProps, CounterProps, CounterProps, EventHandler

### Community 36 - "view"
Cohesion: 0.16
Nodes (15): Binding, builder, JSON(), toJSONView(), jsonView, attr(), build(), dropBlankText() (+7 more)

### Community 37 - "html.Element"
Cohesion: 0.12
Nodes (18): domrt/html API doc, html.Canvas2D interface, html.CanvasElement, html.Context2D, html.Context3D (WebGL), html.DataTransfer, html.Document, html.DomNode interface (+10 more)

### Community 38 - "lib.js"
Cohesion: 0.16
Nodes (12): fs, path, fs, loadXango(), oniguruma, path, read(), SYNTAXES_DIR (+4 more)

### Community 39 - ".view"
Cohesion: 0.20
Nodes (10): ktColor(), ktDispatches(), ktModifier(), ktString(), ktWriter, escapeLiteral(), swByte(), swColor() (+2 more)

### Community 40 - "handler"
Cohesion: 0.21
Nodes (8): TestEscapesTheNameParam(), TestRenderFailureGoesThroughHTTPError(), handler(), main(), main(), Render(), validateElement(), renderWriter

### Community 41 - "wasm-browser-api-demo/main.xg.go"
Cohesion: 0.09
Nodes (17): FetchTransport, File, StorageEstimate, Document(), awaitFileReader(), CreateObjectURL(), fileReaderError(), RevokeObjectURL() (+9 more)

### Community 42 - "echo-ssr-demo"
Cohesion: 0.20
Nodes (13): echo-ssr-demo README, Echo CORSWithConfig, Echo RateLimiterWithConfig, echo-ssr-demo, newRouter (echo), gin-ssr-demo README, gin-contrib/cors middleware, gin-contrib/secure middleware (+5 more)

### Community 43 - "JSError"
Cohesion: 0.19
Nodes (5): Worker, jsErrorFromRejection(), messageFromValue(), NewJSErrorFromEvent(), JSError

### Community 44 - "vscode-xango/package.json"
Cohesion: 0.13
Nodes (14): categories, contributes, grammars, languages, description, displayName, engines, vscode (+6 more)

### Community 45 - "attributes"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 47 - "Response"
Cohesion: 0.22
Nodes (8): FetchOptions, Response, awaitFetch(), doFetch(), Fetch(), FetchOpts(), FetchTimeout(), main()

### Community 49 - "gin-ssr-demo/main_test.go"
Cohesion: 0.20
Nodes (5): main(), TestPageAndSecurityMiddleware(), newRouter(), TestFallsBackToStrangerWithNoNameParam(), TestServesOverRealHTTP()

### Community 50 - "pr.yml"
Cohesion: 0.12
Nodes (16): concurrency, cancel-in-progress, group, defaults, run, name, on, pull_request (+8 more)

### Community 51 - "page_metadata.go"
Cohesion: 0.19
Nodes (4): parsePageDoc(), processPageMetadata(), wrapPageReturns(), returnEdit

### Community 52 - "New"
Cohesion: 0.28
Nodes (12): counter, New(), parse(), TestBadDispatchKeepsTreeAndReportsWhy(), TestConcurrentDispatchIsSafe(), TestDispatchRevRejectsStaleEvents(), TestDispatchRunsHandlerAndRerenders(), TestFailedRenderKeepsRevAndRecovers() (+4 more)

### Community 53 - "geolocation.go"
Cohesion: 0.11
Nodes (14): FormData, GeolocationError, Position, Window(), NewFormData(), NewFormDataFromForm(), CurrentPosition(), geolocationErrorFromJS() (+6 more)

### Community 54 - "browser/router.go"
Cohesion: 0.26
Nodes (5): Router, currentURL(), NewRouter(), main(), onClick()

### Community 55 - "browser package API dump"
Cohesion: 0.18
Nodes (12): browser package API dump, Clipboard read/write, Database / Transaction / ObjectStore (IndexedDB), Fetch / FetchOpts / Response, File and FormData, Geolocation (CurrentPosition, WatchPosition), Global(name), GetUserMedia / EnumerateDevices (+4 more)

### Community 56 - "XangoNode"
Cohesion: 0.35
Nodes (8): nodes(), parseNode(), parseTree(), strings(), textFields(), XangoNode, XangoStyle, XangoTree

### Community 57 - "body"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - "with"
Cohesion: 0.08
Nodes (34): name, runs-on, steps, timeout-minutes, BASE, GOARCH, GOOS, jobs (+26 more)

### Community 59 - ".golangci.yml"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 60 - "Xango (JSX-style Go renderer)"
Cohesion: 0.16
Nodes (17): PR workflow rules (independent review, merge when clean), Contributor Covenant Code of Conduct 2.1, Enforcement guidelines (correction to permanent ban), Commercial licence, Contributing guide, Contributor licence terms, xango/gio README, Pull request template (+9 more)

### Community 61 - "interpolation"
Cohesion: 0.20
Nodes (11): name, 0, 0, begin, beginCaptures, comment, end, endCaptures (+3 more)

### Community 62 - "codeql"
Cohesion: 0.22
Nodes (11): if, name, permissions, runs-on, timeout-minutes, permissions, codeql, permissions (+3 more)

### Community 63 - "Project rules: comments, model selection, skills, PRs"
Cohesion: 0.40
Nodes (5): graphify skill trigger, Comment and commit policy, graphify usage rules, Model selection policy, Project rules: comments, model selection, skills, PRs

### Community 64 - "cookies.go"
Cohesion: 0.31
Nodes (3): cookieJar, CookieOptions, cookieTokenOK()

### Community 65 - "repository"
Cohesion: 0.20
Nodes (10): begin, end, name, patterns, repository, doubleQuotedString, tag, tagAttributes (+2 more)

### Community 66 - "ref_fs"
Cohesion: 0.22
Nodes (5): fs, GRAMMARS, https, fs, https

### Community 67 - "test/package.json"
Cohesion: 0.24
Nodes (9): description, devDependencies, vscode-oniguruma@^2.0.1, vscode-textmate@^9.4.1, name, private, version, vscode-oniguruma (+1 more)

### Community 68 - "tokenize.js"
Cohesion: 0.22
Nodes (9): findXgFiles(), fs, GO_GRAMMAR_PATH, main(), oniguruma, path, REPO_ROOT, SYNTAXES_DIR (+1 more)

### Community 69 - "wasm_exec.js and main.wasm bootstrap"
Cohesion: 0.20
Nodes (10): wasm-browser-api-demo page, wasm-canvas-demo page (2D and 3D canvas), wasm-counter page, wasm-dom-extras-demo page, wasm-platform-demo page (IndexedDB, observers, DnD, media, clipboard), wasm-router-demo page, wasm-struct-counter-demo page, wasm-typed-elements-demo page (typed elements and File API) (+2 more)

### Community 70 - "with"
Cohesion: 0.20
Nodes (10): with, build-mode, category, check-latest, go-version, languages, name, path (+2 more)

### Community 71 - "Greeting"
Cohesion: 0.17
Nodes (12): TestGreetingEscapesTheName(), TestItemListEmptyRendersAnEmptyList(), TestItemListKeepsOrderAndEscapesText(), TestPageWithoutNameOrItems(), TestGreetingFallsBackForEmptyName(), TestPageRendersExpectedHTML(), Greeting(), ItemList() (+4 more)

### Community 72 - "generateHCLMigration"
Cohesion: 0.18
Nodes (12): hclColumn, hclSchema, hclTable, TestHCLMigrationQuotesOrdersAndValidates(), generateHCLMigration(), generateHCLModels(), goFieldType(), orderTables() (+4 more)

### Community 73 - "beginCaptures"
Cohesion: 0.25
Nodes (9): name, name, patterns, 1, 2, 3, 3, beginCaptures (+1 more)

### Community 74 - "highlight-test.js"
Cohesion: 0.22
Nodes (7): EMBEDDED, fs, GO_GRAMMAR_PATH, oniguruma, path, SYNTAXES_DIR, vsctm

### Community 75 - "tag-in-comment-test.js"
Cohesion: 0.22
Nodes (7): FIXTURE_PATH, fs, GO_GRAMMAR_PATH, oniguruma, path, SYNTAXES_DIR, vsctm

### Community 76 - "Plan: restore knowledge graph integrity"
Cohesion: 0.33
Nodes (5): Acceptance, Cause (unverified), Plan: restore knowledge graph integrity, Problem, Steps

### Community 77 - "Page"
Cohesion: 0.50
Nodes (4): TestPageRendersConfigTitleAndCSS(), Page(), TestPageUsesTheGivenConfigAndEscapesIt(), SiteConfig

### Community 78 - "security.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, defaults, run, jobs, name, shell

### Community 83 - "endCaptures"
Cohesion: 0.29
Nodes (8): name, name, 1, 2, 4, endCaptures, endCaptures, endCaptures

### Community 84 - "on"
Cohesion: 0.25
Nodes (8): on, pull_request, push, schedule, workflow_dispatch, branches, branches, cron

### Community 85 - "DataTransfer"
Cohesion: 0.17
Nodes (3): newDragEvent(), DataTransfer, DragEvent

### Community 89 - "domrt/worker/worker.go"
Cohesion: 0.43
Nodes (4): OnMessage(), PostMessage(), countPrimes(), main()

### Community 90 - "xango.tmLanguage.json"
Cohesion: 0.29
Nodes (6): comment, fileTypes, name, patterns, $schema, scopeName

### Community 91 - "updates"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 92 - "steps"
Cohesion: 0.48
Nodes (7): steps, steps, steps, if, name, run, uses

### Community 94 - "internal/transpile"
Cohesion: 0.29
Nodes (7): @title / @wasm / @styles annotations, CSS imports and style registry, internal/transpile, Resource imports (stable and experimental), internal/transpile/experimental loaders, .xg markup syntax, xgc compiler (cmd/xgc)

### Community 95 - "xango.Node tree (renderer-agnostic)"
Cohesion: 0.15
Nodes (13): go.work workspace for gio development, domrt browser renderer, domrt/browser, domrt/html, domrt/svg, domrt/sw service worker, domrt/worker, gio renderer (separate module) (+5 more)

### Community 98 - "sw.FetchEvent"
Cohesion: 0.33
Nodes (6): domrt.Await and ToPromise, domrt/sw API doc, Cache API wrappers (CachesOpen, CachePut, CachesMatch, ...), sw.ExtendableEvent, sw.FetchEvent, Service worker lifecycle handlers (OnInstall, OnActivate, OnFetch)

### Community 99 - "xango-tags.tmLanguage.json"
Cohesion: 0.33
Nodes (5): injectionSelector, name, patterns, $schema, scopeName

### Community 100 - "openTag"
Cohesion: 0.33
Nodes (6): begin, comment, end, name, patterns, openTag

### Community 101 - "tagFragment"
Cohesion: 0.33
Nodes (6): tagFragment, begin, comment, end, name, patterns

### Community 102 - "tagNamed"
Cohesion: 0.33
Nodes (6): tagNamed, begin, comment, end, name, patterns

### Community 105 - "hellomobile.App"
Cohesion: 0.33
Nodes (5): GoBridge (gomobile bridge), hellomobile.App, mobilert.Session, Native interpreters (XangoView.kt, XangoView.swift), SampleBridge fallback

### Community 106 - "contact_links"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 107 - "NewEvent"
Cohesion: 0.33
Nodes (6): NewEvent(), TestEventValue(), TestMoveFocusIsAHookTheBrowserFills(), TestNewEventFields(), TestPreventDefault(), TestStopPropagation()

### Community 108 - "github.com/elaous/xango"
Cohesion: 0.40
Nodes (6): github.com/elaous/xango, github.com/elaous/xango/examples/echo-ssr-demo, github.com/elaous/xango/examples/gin-ssr-demo, github.com/elaous/xango/examples/gio-counter-demo, github.com/elaous/xango/examples/mobile-hello-demo, github.com/elaous/xango/gio

### Community 109 - ".render"
Cohesion: 0.39
Nodes (4): canBreakBoundary(), hasTextOrRawChild(), isBlockLevel(), prettyWriter

### Community 113 - "scripts"
Cohesion: 0.50
Nodes (4): scripts, fetch-embedded-grammars, fetch-go-grammar, test

### Community 115 - "hellomobile/hello.xg component"
Cohesion: 0.50
Nodes (4): mobile-hello-demo README, hellomobile/hello.xg component, mobilegen (Compose and SwiftUI generator), make setup-android (licence gate)

### Community 117 - "gosec"
Cohesion: 0.50
Nodes (4): name, runs-on, timeout-minutes, gosec

### Community 118 - "govulncheck"
Cohesion: 0.50
Nodes (4): name, runs-on, timeout-minutes, govulncheck

### Community 119 - "Xango Logo"
Cohesion: 0.67
Nodes (3): Yellow Lightning Bolt, Xango Logo, Brand Yellow #F2B705

### Community 120 - "Xango VS Code Extension Icon"
Cohesion: 0.67
Nodes (3): Xango VS Code Extension Icon, Yellow Lightning Bolt Glyph, VS Code Extension Branding

### Community 121 - "env"
Cohesion: 0.67
Nodes (3): GOARCH, GOOS, env

## Knowledge Gaps
- **93 isolated node(s):** `github.com/elaous/xango/examples/echo-ssr-demo`, `github.com/elaous/xango/examples/gin-ssr-demo`, `github.com/elaous/xango/examples/mobile-hello-demo`, `PackageDescription`, `.body` (+88 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 619 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **55 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Node` connect `Node` to `node.go`, `Text`, `El`, `domrt.go`, `mobilegen_test.go`, `gio.Renderer`, `patch_test.go`, `Session`, `view`, `handler`, `New`, `Greeting`, `Plan: restore knowledge graph integrity`, `Page`, `TestHost`, `.render`, `hellomobile/hello.xg component`?**
  _High betweenness centrality (0.138) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Node` (e.g. with `Cause (unverified)` and `hellomobile/hello.xg component`) actually correct?**
  _`Node` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/elaous/xango/examples/echo-ssr-demo`, `github.com/elaous/xango/examples/gin-ssr-demo`, `github.com/elaous/xango/examples/mobile-hello-demo` to the rest of the system?**
  _93 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `node.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10159224645205954 - nodes in this community are weakly interconnected._
- **Why does `gio.Renderer` connect `gio.Renderer` to `Node`, `echo-ssr-demo`, `Xango (JSX-style Go renderer)`?**
  _High betweenness centrality (0.078) - this node is a cross-community bridge._
- **Should `XangoModel` be split into smaller, more focused modules?**
  _Cohesion score 0.05563093622795115 - nodes in this community are weakly interconnected._
- **Why does `Contributing guide` connect `Xango (JSX-style Go renderer)` to `pr.yml`, `xango.Node tree (renderer-agnostic)`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._