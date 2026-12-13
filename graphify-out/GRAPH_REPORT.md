# Graph Report - xango  (2026-12-07)

## Corpus Check
- 219 files · ~85,604 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 48 file(s) not represented in the graph (top: (none) 27, .xg 18, .pro 1)

## Summary
- 2195 nodes · 5572 edges · 160 communities (98 shown, 62 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 600 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- Core Document Model
- SwiftUI Interpreter
- Render Entrypoints
- DOM Node API
- WebGL Context3D
- Style and Render Tests
- xgc Schema Loaders
- VS Code Embedded Grammar
- Transpile Tests
- Transpiler Validation
- Gio Counter Demo
- domrt Docs
- Syscall JS Bridge
- domrt Patch Engine
- Kotlin Generator
- VS Code Imports Grammar
- CSS Generation
- Echo SSR Demo
- Mount and Patch Tests
- CSS Import Tests
- Native Layout Helpers
- Media and Clipboard APIs
- Mobile App Tests
- Experimental Generators
- Window and Timers
- DOM Event Wrappers
- Nightly CI Workflow
- Android ViewModel Bridge
- Canvas2D Context
- Compose Widgets
- Service Worker Cache
- Go Bridge Factory
- Schema Alias Loading
- Anchor Element
- Gio Renderer
- Native Builder
- domrt html Docs
- Node Scripts
- Kotlin Emit Helpers
- Fetch Transport
- File API
- IndexedDB
- Web Workers
- VS Code Package Manifest
- Bug Report Template
- Canvas2D Drawing
- Fetch Response
- Form Element
- Indented Rendering
- PR CI Workflow
- Go AST Imports
- Counter Model Tests
- FormData
- Router
- Browser API Dump
- Android Node Parsing
- Feature Request Template
- CI Build Steps
- Community 59
- Community 60
- Community 61
- Community 62
- Community 63
- Community 64
- Community 65
- Community 66
- Community 67
- Community 68
- Community 69
- Community 70
- Community 71
- Community 72
- Community 73
- Community 74
- Community 75
- Community 76
- Community 77
- Community 78
- Community 79
- Community 80
- Community 81
- Community 82
- Community 83
- Community 84
- Community 85
- Community 86
- Community 87
- Community 88
- Community 89
- Community 90
- Community 91
- Community 92
- Community 93
- Community 94
- Community 95
- Community 96
- Community 97
- Community 98
- Community 99
- Community 100
- Community 101
- Community 102
- Community 104
- Community 105
- Community 106
- Community 107
- Community 108
- Community 109
- Community 110
- Community 111
- Community 112
- Community 113
- Community 114
- Community 115
- Community 116
- Community 117
- Community 118
- Community 119
- Community 120
- Community 121
- Community 122
- Community 123
- Community 124
- Community 125
- Community 127
- Community 128
- Community 129
- Community 151
- Community 152

## God Nodes (most connected - your core abstractions)
1. `Element` - 120 edges
2. `Node` - 97 edges
3. `Context3D` - 82 edges
4. `El()` - 82 edges
5. `Text()` - 66 edges
6. `Context2D` - 56 edges
7. `DomNode` - 41 edges
8. `A()` - 39 edges
9. `Window` - 34 edges
10. `transpileExpr()` - 31 edges

## Surprising Connections (you probably didn't know these)
- `hellomobile/hello.xg component` --conceptually_related_to--> `Node`  [INFERRED]
  examples/mobile-hello-demo/README.md → node.go
- `gio.Renderer` --semantically_similar_to--> `domrt (client-side DOM patching)`  [INFERRED] [semantically similar]
  gio/README.md → examples/gio-counter-demo/README.md
- `shared Counter component` --implements--> `Node`  [EXTRACTED]
  examples/gio-counter-demo/README.md → node.go
- `gio.Renderer` --references--> `Node`  [EXTRACTED]
  gio/README.md → node.go
- `gio.Renderer` --semantically_similar_to--> `xango.Render (server-side HTML renderer)`  [INFERRED] [semantically similar]
  gio/README.md → examples/echo-ssr-demo/README.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Renderers consuming the xango.Node tree** — readme_xango_node, readme_xango_runtime, readme_domrt, readme_gio [EXTRACTED 0.95]
- **Transpile-time pipeline from .xg to Go** — readme_xg_syntax, readme_xgc, readme_internal_transpile, readme_resource_imports [EXTRACTED 0.95]
- **Project governance documents** — contributing_contributing, commercial_commercial_licence, security_security_policy, code_of_conduct_code_of_conduct [EXTRACTED 0.85]
- **Native UI pipeline: Node tree to JSON to Session** — docs_xango_node, docs_mobilegen_json, docs_mobilert_session, docs_mobilert_dispatch [EXTRACTED 0.95]
- **VS Code xango highlighting features** — editors_vscode_xango_readme_injectiongrammar, editors_vscode_xango_readme_languageinjection, editors_vscode_xango_readme_resourceimports, editors_vscode_xango_readme_genericcomponenttags [EXTRACTED 0.90]
- **domrt browser runtime packages** — docs_domrt, docs_domrt_html, docs_domrt_svg, docs_domrt_sw, docs_domrt_worker [INFERRED 0.85]
- **Renderers of xango.Node** — xango_render, domrt, gio_readme_renderer, xango_node [EXTRACTED 0.95]
- **SSR demos with security middleware stack** — examples_echo_ssr_demo_readme_echo_ssr_demo, examples_gin_ssr_demo_readme_gin_ssr_demo, examples_http_server_demo [EXTRACTED 0.85]

## Communities (160 total, 62 thin omitted)

### Community 0 - "Core Document Model"
Cohesion: 0.10
Nodes (23): AttrVal(), TestAttrVal(), main(), TestPageAndSecurityMiddleware(), newRouter(), remoteAddrIdentifier(), main(), TestPageAndSecurityMiddleware() (+15 more)

### Community 1 - "SwiftUI Interpreter"
Cohesion: 0.06
Nodes (13): Hello, .body, SampleBridge, XangoBridge, XangoModel, XangoNode, XangoStyle, XangoTree (+5 more)

### Community 2 - "Render Entrypoints"
Cohesion: 0.05
Nodes (9): toAnySlice(), wrapAll(), CreateElement(), main(), render(), Document, Element, IntersectionObserver (+1 more)

### Community 5 - "Style and Render Tests"
Cohesion: 0.07
Nodes (41): TestChild(), Style(), styleWanted(), TestDocumentRender(), TestDocumentRenderWithoutTitle(), TestStyleCannotEndItsOwnElement(), TestPageGreetsByNameOrAsStranger(), Page() (+33 more)

### Community 6 - "xgc Schema Loaders"
Cohesion: 0.17
Nodes (14): hclColumn, hclSchema, hclTable, TestHCLMigrationQuotesOrdersAndValidates(), generateHCLMigration(), generateHCLModels(), goFieldType(), orderTables() (+6 more)

### Community 7 - "VS Code Embedded Grammar"
Cohesion: 0.06
Nodes (41): name, name, name, 1, 2, comment, 0, begin (+33 more)

### Community 8 - "Transpile Tests"
Cohesion: 0.13
Nodes (40): TestRenderFailureGoesThroughHTTPError(), TestConfigIsTheDecodedConfigJSON(), mustFormat(), TestApostropheInChildTextDoesNotSwallowFollowingTag(), TestBareAttr(), TestComponentAttrsAreNotValidatedAsHTML(), TestComponentWithChildren(), TestCustomElementWithHyphenIsAlwaysAllowed() (+32 more)

### Community 9 - "Transpiler Validation"
Cohesion: 0.13
Nodes (29): isKnownAttr(), isKnownTag(), DeriveIdent(), isResourceImport(), atWord(), processImports(), rewriteImportBlock(), attrExprSource() (+21 more)

### Community 10 - "Gio Counter Demo"
Cohesion: 0.14
Nodes (39): Child(), PageProps, Page(), Page(), TestCounterRendersAndClicksThroughRealGio(), Counter(), Hello(), View() (+31 more)

### Community 11 - "domrt Docs"
Cohesion: 0.07
Nodes (35): domrt API doc, domrt.InstallStyles, domrt.Mount, domrt.Root (live mount point), domrt.Root.Update (patch), mobilegen.Binding, mobilegen.JSON (native interpreter schema), mobilegen.Kotlin (Jetpack Compose emitter) (+27 more)

### Community 13 - "domrt Patch Engine"
Cohesion: 0.13
Nodes (33): anchorAfter(), applyAttr(), attachedAnchorAfter(), clearListener(), create(), createInner(), domEventToXangoEvent(), findSkip() (+25 more)

### Community 14 - "Kotlin Generator"
Cohesion: 0.16
Nodes (33): B(), jsonNode, Kotlin(), a(), click(), el(), sample(), TestCheckboxState() (+25 more)

### Community 15 - "VS Code Imports Grammar"
Cohesion: 0.07
Nodes (35): name, name, name, name, name, name, name, name (+27 more)

### Community 16 - "CSS Generation"
Cohesion: 0.13
Nodes (25): decl, rule, Tokens, Warning, applyDecl(), baseClassOf(), customProps(), declsOf() (+17 more)

### Community 17 - "Echo SSR Demo"
Cohesion: 0.07
Nodes (31): domrt (client-side DOM patching), echo-ssr-demo README, Echo CORSWithConfig, Echo RateLimiterWithConfig, echo-ssr-demo, newRouter (echo), gin-ssr-demo README, gin-contrib/cors middleware (+23 more)

### Community 18 - "Mount and Patch Tests"
Cohesion: 0.21
Nodes (29): document(), Mount(), childNames(), children(), describeNode(), equalStrings(), expectHTML(), innerHTML() (+21 more)

### Community 19 - "CSS Import Tests"
Cohesion: 0.21
Nodes (31): TestBlankCSSImportRegistersTheStylesheet(), TestCSSImportErrors(), TestCSSImportFromARequiredModule(), TestNamedCSSImportBindsTheText(), setupModuleWithXango(), TestPageMetadataDoesNotWrapNestedClosureReturns(), TestPageMetadataErrorsWithoutASingleValueReturn(), TestPageMetadataFallsBackToDefaultTitleWhenOmitted() (+23 more)

### Community 20 - "Native Layout Helpers"
Cohesion: 0.14
Nodes (8): ClassStyle, axisOf(), clickHandler(), hasElementChild(), idOf(), paintBox(), textOf(), Renderer

### Community 21 - "Media and Clipboard APIs"
Cohesion: 0.10
Nodes (20): MediaDeviceInfo, MediaStreamConstraints, StorageEstimate, Document(), ReadClipboardText(), WriteClipboardText(), EnumerateDevices(), GetUserMedia() (+12 more)

### Community 22 - "Mobile App Tests"
Cohesion: 0.10
Nodes (15): NewApp(), rev(), TestNativeClientFlow(), TestRefreshAdvancesRevision(), TestStaleEventIsRejectedAndTreeStaysReadable(), App, state, tree (+7 more)

### Community 23 - "Experimental Generators"
Cohesion: 0.20
Nodes (26): generate(), main(), Loaders(), experimentalOpts(), installFakeSqlc(), mustCompileAndRun(), setupModule(), shellQuote() (+18 more)

### Community 26 - "DOM Event Wrappers"
Cohesion: 0.13
Nodes (6): newDragEvent(), newMouseEvent(), newWheelEvent(), DragEvent, MouseEvent, WheelEvent

### Community 27 - "Nightly CI Workflow"
Cohesion: 0.07
Nodes (27): defaults, run, name, runs-on, steps, timeout-minutes, jobs, full-tests (+19 more)

### Community 28 - "Android ViewModel Bridge"
Cohesion: 0.12
Nodes (5): Outgoing, XangoModel, headline(), Render(), XangoView()

### Community 30 - "Compose Widgets"
Cohesion: 0.15
Nodes (3): Hello(), hex(), modifier()

### Community 31 - "Service Worker Cache"
Cohesion: 0.18
Nodes (18): Await(), rejectionMessage(), ToPromise(), addSelfListener(), CacheAddAll(), CachePut(), CachesDelete(), CachesKeys() (+10 more)

### Community 32 - "Go Bridge Factory"
Cohesion: 0.11
Nodes (6): GoBridgeFactory, Bridge, Bridge, BridgeFactory, Bridges, SampleBridge

### Community 33 - "Schema Alias Loading"
Cohesion: 0.20
Nodes (20): sqlcConfig, TestClaimAliasRefusesASecondSchemaUnderOneAlias(), LoadCapnProto(), claimAlias(), LoadHCL(), LoadProto(), findSqlcConfig(), LoadSQL() (+12 more)

### Community 35 - "Gio Renderer"
Cohesion: 0.15
Nodes (10): accessibleNameOf(), changeHandler(), checkedOf(), classesOf(), hasClass(), inputType(), placeholderOf(), selectedAttr() (+2 more)

### Community 36 - "Native Builder"
Cohesion: 0.27
Nodes (12): builder, attr(), build(), dropBlankText(), handlerOf(), hasHandler(), plainText(), view (+4 more)

### Community 37 - "domrt html Docs"
Cohesion: 0.12
Nodes (18): domrt/html API doc, html.Canvas2D interface, html.CanvasElement, html.Context2D, html.Context3D (WebGL), html.DataTransfer, html.Document, html.DomNode interface (+10 more)

### Community 38 - "Node Scripts"
Cohesion: 0.16
Nodes (12): fs, path, fs, loadXango(), oniguruma, path, read(), SYNTAXES_DIR (+4 more)

### Community 39 - "Kotlin Emit Helpers"
Cohesion: 0.20
Nodes (10): ktColor(), ktDispatches(), ktModifier(), ktString(), ktWriter, escapeLiteral(), swByte(), swColor() (+2 more)

### Community 40 - "Fetch Transport"
Cohesion: 0.16
Nodes (8): FetchTransport, TestEscapesTheNameParam(), handler(), isASCIILetter(), isValidName(), Render(), validateElement(), renderWriter

### Community 41 - "File API"
Cohesion: 0.21
Nodes (8): File, awaitFileReader(), CreateObjectURL(), fileReaderError(), RevokeObjectURL(), WrapFile(), WrapFiles(), main()

### Community 42 - "IndexedDB"
Cohesion: 0.18
Nodes (6): Database, ObjectStore, Transaction, awaitIDBRequest(), idbError(), OpenDatabase()

### Community 43 - "Web Workers"
Cohesion: 0.19
Nodes (5): Worker, jsErrorFromRejection(), messageFromValue(), NewJSErrorFromEvent(), JSError

### Community 44 - "VS Code Package Manifest"
Cohesion: 0.13
Nodes (14): categories, contributes, grammars, languages, description, displayName, engines, vscode (+6 more)

### Community 45 - "Bug Report Template"
Cohesion: 0.13
Nodes (14): description, label, options, render, value, body, attributes, id (+6 more)

### Community 47 - "Fetch Response"
Cohesion: 0.22
Nodes (8): FetchOptions, Response, awaitFetch(), doFetch(), Fetch(), FetchOpts(), FetchTimeout(), main()

### Community 49 - "Indented Rendering"
Cohesion: 0.21
Nodes (12): A(), RenderIndented(), stripIndentation(), TestRenderIndentedBreaksBetweenBlockLevelSiblingsOnly(), TestRenderIndentedBreaksNextToASingleInlineSibling(), TestRenderIndentedLeavesTextMixedContainersAlone(), TestRenderIndentedMatchesRenderByteForByte(), TestRenderIndentedNeverBreaksBetweenTwoInlineSiblings() (+4 more)

### Community 50 - "PR CI Workflow"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, defaults, run, name, on, pull_request (+4 more)

### Community 51 - "Go AST Imports"
Cohesion: 0.19
Nodes (4): parsePageDoc(), processPageMetadata(), wrapPageReturns(), returnEdit

### Community 52 - "Counter Model Tests"
Cohesion: 0.28
Nodes (12): counter, New(), parse(), TestBadDispatchKeepsTreeAndReportsWhy(), TestConcurrentDispatchIsSafe(), TestDispatchRevRejectsStaleEvents(), TestDispatchRunsHandlerAndRerenders(), TestFailedRenderKeepsRevAndRecovers() (+4 more)

### Community 53 - "FormData"
Cohesion: 0.17
Nodes (6): FormData, Window(), NewFormData(), NewFormDataFromForm(), GetWindow(), main()

### Community 54 - "Router"
Cohesion: 0.29
Nodes (5): Router, currentURL(), NewRouter(), main(), onClick()

### Community 55 - "Browser API Dump"
Cohesion: 0.18
Nodes (12): browser package API dump, Clipboard read/write, Database / Transaction / ObjectStore (IndexedDB), Fetch / FetchOpts / Response, File and FormData, Geolocation (CurrentPosition, WatchPosition), Global(name), GetUserMedia / EnumerateDevices (+4 more)

### Community 56 - "Android Node Parsing"
Cohesion: 0.35
Nodes (8): nodes(), parseNode(), parseTree(), strings(), textFields(), XangoNode, XangoStyle, XangoTree

### Community 57 - "Feature Request Template"
Cohesion: 0.17
Nodes (11): description, label, body, attributes, id, type, validations, description (+3 more)

### Community 58 - "CI Build Steps"
Cohesion: 0.29
Nodes (12): steps, BASE, GOARCH, GOOS, steps, env, id, if (+4 more)

### Community 59 - "Community 59"
Cohesion: 0.17
Nodes (11): exclude-functions, formatters, enable, linters, default, enable, settings, run (+3 more)

### Community 60 - "Community 60"
Cohesion: 0.24
Nodes (11): Contributor Covenant Code of Conduct 2.1, Enforcement guidelines (correction to permanent ban), Commercial licence, AGPL-3.0 licence with credit requirement, Components (props structs), examples/ demos, Gojiberry, v0 compatibility policy (+3 more)

### Community 61 - "Community 61"
Cohesion: 0.20
Nodes (11): name, 0, 0, begin, beginCaptures, comment, end, endCaptures (+3 more)

### Community 62 - "Community 62"
Cohesion: 0.22
Nodes (11): if, name, permissions, runs-on, timeout-minutes, permissions, codeql, permissions (+3 more)

### Community 63 - "Community 63"
Cohesion: 0.20
Nodes (10): graphify skill trigger, Comment and commit policy, graphify usage rules, Model selection policy, PR workflow rules (independent review, merge when clean), Project rules: comments, model selection, skills, PRs, Contributing guide, Contributor licence terms (+2 more)

### Community 64 - "Community 64"
Cohesion: 0.27
Nodes (3): cookieJar, CookieOptions, cookieTokenOK()

### Community 65 - "Community 65"
Cohesion: 0.20
Nodes (10): begin, end, name, patterns, repository, doubleQuotedString, tag, tagAttributes (+2 more)

### Community 66 - "Community 66"
Cohesion: 0.22
Nodes (5): fs, GRAMMARS, https, fs, https

### Community 67 - "Community 67"
Cohesion: 0.24
Nodes (9): description, devDependencies, vscode-oniguruma@^2.0.1, vscode-textmate@^9.2.0, name, private, version, vscode-oniguruma (+1 more)

### Community 68 - "Community 68"
Cohesion: 0.22
Nodes (9): findXgFiles(), fs, GO_GRAMMAR_PATH, main(), oniguruma, path, REPO_ROOT, SYNTAXES_DIR (+1 more)

### Community 69 - "Community 69"
Cohesion: 0.20
Nodes (10): wasm-browser-api-demo page, wasm-canvas-demo page (2D and 3D canvas), wasm-counter page, wasm-dom-extras-demo page, wasm-platform-demo page (IndexedDB, observers, DnD, media, clipboard), wasm-router-demo page, wasm-struct-counter-demo page, wasm-typed-elements-demo page (typed elements and File API) (+2 more)

### Community 70 - "Community 70"
Cohesion: 0.20
Nodes (10): with, build-mode, category, check-latest, go-version, languages, name, path (+2 more)

### Community 72 - "Community 72"
Cohesion: 0.47
Nodes (7): GeolocationError, Position, CurrentPosition(), geolocationErrorFromJS(), nullableFloat(), positionFromJS(), WatchPosition()

### Community 73 - "Community 73"
Cohesion: 0.25
Nodes (9): name, name, patterns, 1, 2, 3, 3, beginCaptures (+1 more)

### Community 74 - "Community 74"
Cohesion: 0.22
Nodes (7): EMBEDDED, fs, GO_GRAMMAR_PATH, oniguruma, path, SYNTAXES_DIR, vsctm

### Community 75 - "Community 75"
Cohesion: 0.22
Nodes (7): FIXTURE_PATH, fs, GO_GRAMMAR_PATH, oniguruma, path, SYNTAXES_DIR, vsctm

### Community 76 - "Community 76"
Cohesion: 0.22
Nodes (9): name, runs-on, timeout-minutes, jobs, checks, lint, name, runs-on (+1 more)

### Community 77 - "Community 77"
Cohesion: 0.22
Nodes (9): with, args, cache-dependency-path, check-latest, fetch-depth, go-version, install-only, persist-credentials (+1 more)

### Community 78 - "Community 78"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, defaults, run, jobs, name, shell

### Community 83 - "Community 83"
Cohesion: 0.29
Nodes (8): name, name, 1, 2, 4, endCaptures, endCaptures, endCaptures

### Community 84 - "Community 84"
Cohesion: 0.25
Nodes (8): on, pull_request, push, schedule, workflow_dispatch, branches, branches, cron

### Community 87 - "Community 87"
Cohesion: 0.32
Nodes (4): JSON(), toJSONView(), jsonView, Options

### Community 89 - "Community 89"
Cohesion: 0.43
Nodes (4): OnMessage(), PostMessage(), countPrimes(), main()

### Community 90 - "Community 90"
Cohesion: 0.29
Nodes (6): comment, fileTypes, name, patterns, $schema, scopeName

### Community 91 - "Community 91"
Cohesion: 0.29
Nodes (6): interval, updates, directory, package-ecosystem, schedule, version

### Community 92 - "Community 92"
Cohesion: 0.48
Nodes (7): steps, steps, steps, if, name, run, uses

### Community 94 - "Community 94"
Cohesion: 0.29
Nodes (7): @title / @wasm / @styles annotations, CSS imports and style registry, internal/transpile, Resource imports (stable and experimental), internal/transpile/experimental loaders, .xg markup syntax, xgc compiler (cmd/xgc)

### Community 95 - "Community 95"
Cohesion: 0.29
Nodes (7): domrt browser renderer, domrt/browser, domrt/html, domrt/svg, domrt/sw service worker, domrt/worker, Known limitations (v0)

### Community 97 - "Community 97"
Cohesion: 0.33
Nodes (6): go.work workspace for gio development, gio renderer (separate module), mobilegen (Compose/SwiftUI emitter, prototype), mobilert (JSON session for native shell, prototype), xango.Node tree (renderer-agnostic), xango runtime package (Render, Document)

### Community 98 - "Community 98"
Cohesion: 0.33
Nodes (6): domrt.Await and ToPromise, domrt/sw API doc, Cache API wrappers (CachesOpen, CachePut, CachesMatch, ...), sw.ExtendableEvent, sw.FetchEvent, Service worker lifecycle handlers (OnInstall, OnActivate, OnFetch)

### Community 99 - "Community 99"
Cohesion: 0.33
Nodes (5): injectionSelector, name, patterns, $schema, scopeName

### Community 100 - "Community 100"
Cohesion: 0.33
Nodes (6): begin, comment, end, name, patterns, openTag

### Community 101 - "Community 101"
Cohesion: 0.33
Nodes (6): tagFragment, begin, comment, end, name, patterns

### Community 102 - "Community 102"
Cohesion: 0.33
Nodes (6): tagNamed, begin, comment, end, name, patterns

### Community 105 - "Community 105"
Cohesion: 0.33
Nodes (5): GoBridge (gomobile bridge), hellomobile.App, mobilert.Session, Native interpreters (XangoView.kt, XangoView.swift), SampleBridge fallback

### Community 106 - "Community 106"
Cohesion: 0.33
Nodes (5): blank_issues_enabled, contact_links, about, name, url

### Community 107 - "Community 107"
Cohesion: 0.33
Nodes (6): NewEvent(), TestEventValue(), TestMoveFocusIsAHookTheBrowserFills(), TestNewEventFields(), TestPreventDefault(), TestStopPropagation()

### Community 108 - "Community 108"
Cohesion: 0.40
Nodes (6): github.com/elaous/xango, github.com/elaous/xango/examples/echo-ssr-demo, github.com/elaous/xango/examples/gin-ssr-demo, github.com/elaous/xango/examples/gio-counter-demo, github.com/elaous/xango/examples/mobile-hello-demo, github.com/elaous/xango/gio

### Community 110 - "Community 110"
Cohesion: 0.53
Nodes (4): add_nested(), full_run(), module_dir_of(), targeted-tests.sh script

### Community 113 - "Community 113"
Cohesion: 0.50
Nodes (4): scripts, fetch-embedded-grammars, fetch-go-grammar, test

### Community 114 - "Community 114"
Cohesion: 0.50
Nodes (4): generate(), main(), TestCommittedOutputMatchesGenerator(), tree()

### Community 115 - "Community 115"
Cohesion: 0.50
Nodes (4): mobile-hello-demo README, hellomobile/hello.xg component, mobilegen (Compose and SwiftUI generator), make setup-android (licence gate)

### Community 116 - "Community 116"
Cohesion: 0.50
Nodes (4): targeted-tests, name, runs-on, timeout-minutes

### Community 117 - "Community 117"
Cohesion: 0.50
Nodes (4): name, runs-on, timeout-minutes, gosec

### Community 118 - "Community 118"
Cohesion: 0.50
Nodes (4): name, runs-on, timeout-minutes, govulncheck

### Community 119 - "Community 119"
Cohesion: 0.67
Nodes (3): Yellow Lightning Bolt, Xango Logo, Brand Yellow #F2B705

### Community 120 - "Community 120"
Cohesion: 0.67
Nodes (3): Xango VS Code Extension Icon, Yellow Lightning Bolt Glyph, VS Code Extension Branding

### Community 121 - "Community 121"
Cohesion: 0.67
Nodes (3): GOARCH, GOOS, env

## Knowledge Gaps
- **94 isolated node(s):** `github.com/elaous/xango/examples/echo-ssr-demo`, `github.com/elaous/xango/examples/gin-ssr-demo`, `github.com/elaous/xango/examples/mobile-hello-demo`, `PackageDescription`, `.body` (+89 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 641 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **62 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Element` connect `Render Entrypoints` to `Anchor Element`, `DOM Node API`, `Community 71`, `Syscall JS Bridge`, `Community 79`, `Community 80`, `Community 111`, `Form Element`, `Media and Clipboard APIs`, `Community 86`, `Community 88`, `Browser Package Files`, `DOM Event Wrappers`, `Community 93`?**
  _High betweenness centrality (0.065) - this node is a cross-community bridge._
- **What connects `github.com/elaous/xango/examples/echo-ssr-demo`, `github.com/elaous/xango/examples/gin-ssr-demo`, `github.com/elaous/xango/examples/mobile-hello-demo` to the rest of the system?**
  _94 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Core Document Model` be split into smaller, more focused modules?**
  _Cohesion score 0.09516789516789517 - nodes in this community are weakly interconnected._
- **Why does `Node` connect `Native Builder` to `Core Document Model`, `Gio Renderer`, `Style and Render Tests`, `Fetch Transport`, `Gio Counter Demo`, `domrt Patch Engine`, `Kotlin Generator`, `Community 109`, `Indented Rendering`, `Mount and Patch Tests`, `Echo SSR Demo`, `Community 114`, `Community 115`, `Native Layout Helpers`, `Mobile App Tests`, `Community 87`, `Counter Model Tests`?**
  _High betweenness centrality (0.061) - this node is a cross-community bridge._
- **Should `SwiftUI Interpreter` be split into smaller, more focused modules?**
  _Cohesion score 0.05576923076923077 - nodes in this community are weakly interconnected._
- **Why does `Context2D` connect `Canvas2D Context` to `Community 130`, `Community 131`, `Community 132`, `Community 133`, `Community 134`, `Community 135`, `Community 136`, `Community 137`, `Community 138`, `Community 139`, `Syscall JS Bridge`, `Community 140`, `Community 141`, `Community 142`, `Community 143`, `Community 144`, `Community 145`, `Community 146`, `Community 147`, `Community 148`, `Community 149`, `Community 150`, `Browser Package Files`, `Canvas2D Drawing`, `Community 79`, `Community 122`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Should `Render Entrypoints` be split into smaller, more focused modules?**
  _Cohesion score 0.04644808743169399 - nodes in this community are weakly interconnected._