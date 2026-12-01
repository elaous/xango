package mobilegen

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/elaous/xango"
)

func el(tag string, attrs []xango.Attr, kids ...xango.Node) xango.Node {
	return xango.El(tag, attrs, kids...)
}

func a(name, value string) xango.Attr { return xango.A(name, value) }

func click() xango.Attr { return xango.On("click", func(xango.Event) {}) }

var opts = Options{
	Name:    "Screen",
	Package: "br.example.app",
	Styles: map[string]Style{
		"card": {Padding: 16, Radius: 12, Background: "#F3F4F6"},
		"cta":  {Padding: 8, Radius: 8, Background: "#1A56DB", Color: "#FFFFFF", Bold: true},
	},
}

func sample() xango.Node {
	return el("div", []xango.Attr{a("class", "card")},
		el("h1", nil, xango.Text("Hello, "), xango.Text("xango")),
		el("input", []xango.Attr{a("id", "name"), a("type", "text"), a("value", "xango"), xango.On("input", func(xango.Event) {})}),
		el("button", []xango.Attr{a("id", "go"), a("class", "cta"), click()}, xango.Text("Go")),
	)
}

func TestKotlinMapsTagsStylesAndEvents(t *testing.T) {
	res, err := Kotlin(sample(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"package br.example.app",
		"fun Screen(dispatch:",
		"Column(modifier = Modifier.clip(RoundedCornerShape(12.dp)).background(Color(0xFFF3F4F6)).padding(16.dp))",
		`Text(text = "Hello, xango", modifier = Modifier, style = MaterialTheme.typography.headlineLarge)`,
		`var field0 by remember { mutableStateOf("xango") }`,
		`TextField(value = field0, onValueChange = { field0 = it; dispatch("name", "input", it) }`,
		`Button(onClick = { dispatch("go", "click", "") }, colors = ButtonDefaults.buttonColors(containerColor = Color(0xFF1A56DB), contentColor = Color(0xFFFFFFFF)), shape = RoundedCornerShape(8.dp), contentPadding = PaddingValues(8.dp))`,
		`Text(text = "Go", fontWeight = FontWeight.Bold)`,
	} {
		if !strings.Contains(res.Source, want) {
			t.Errorf("Kotlin output lacks %q\n%s", want, res.Source)
		}
	}
	if len(res.Bindings) != 2 || res.Bindings[0] != (Binding{"name", "input"}) || res.Bindings[1] != (Binding{"go", "click"}) {
		t.Errorf("bindings = %+v", res.Bindings)
	}
}

func TestSwiftMapsTagsStylesAndEvents(t *testing.T) {
	res, err := Swift(sample(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"struct Screen: View {",
		`@State private var field0 = "xango"`,
		"VStack(alignment: .leading) {",
		`Text("Hello, xango")`,
		".font(.largeTitle)",
		`.onChange(of: field0) { _, new in dispatch("name", "input", new) }`,
		`Button("Go") { dispatch("go", "click", "") }`,
		".cornerRadius(12)",
	} {
		if !strings.Contains(res.Source, want) {
			t.Errorf("Swift output lacks %q\n%s", want, res.Source)
		}
	}
}

func TestHorizontalAxisBecomesRow(t *testing.T) {
	n := el("div", []xango.Attr{a("data-axis", "horizontal")}, el("span", nil, xango.Text("a")))
	k, _ := Kotlin(n, opts)
	s, _ := Swift(n, opts)
	if !strings.Contains(k.Source, "Row(modifier") || !strings.Contains(s.Source, "HStack {") {
		t.Fatalf("kotlin:\n%s\nswift:\n%s", k.Source, s.Source)
	}
}

func TestStringsAreEscaped(t *testing.T) {
	n := el("p", nil, xango.Text("a \"q\" $x \\ \\(y)\nz"))
	k, err := Kotlin(n, opts)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := Swift(n, opts)
	if !strings.Contains(k.Source, `"a \"q\" \$x \\ \\(y)\nz"`) {
		t.Errorf("Kotlin escaping:\n%s", k.Source)
	}
	if !strings.Contains(s.Source, `"a \"q\" $x \\ \\(y)\nz"`) {
		t.Errorf("Swift escaping:\n%s", s.Source)
	}
}

func TestUnsupportedAndInvalidInputIsRejected(t *testing.T) {
	cases := []struct {
		name string
		node xango.Node
		want string
	}{
		{"unsupported tag", el("div", nil, el("canvas", nil)), `tag "canvas" is not supported`},
		{"raw content", el("div", nil, xango.Raw("<b>x</b>")), "raw content"},
		{"host node", el("div", nil, xango.Host("map", nil)), `host node "map"`},
		{"button without id", el("button", []xango.Attr{click()}, xango.Text("x")), "needs an id attribute or Key"},
		{"button with element", el("button", []xango.Attr{a("id", "b")}, el("div", nil, xango.Text("x"))), "button content must be text"},
		{"unsupported input", el("input", []xango.Attr{a("id", "d"), a("type", "date")}), `input type "date"`},
		{"duplicate ids", el("div", nil, el("button", []xango.Attr{a("id", "x"), click()}, xango.Text("a")), el("button", []xango.Attr{a("id", "x"), click()}, xango.Text("b"))), `duplicate id "x"`},
	}
	for _, c := range cases {
		for lang, gen := range map[string]func(xango.Node, Options) (Result, error){"Kotlin": Kotlin, "Swift": Swift} {
			_, err := gen(c.node, opts)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s %s: err = %v, want it to contain %q", lang, c.name, err, c.want)
			}
		}
	}
}

func TestOptionsAreValidated(t *testing.T) {
	n := el("p", nil, xango.Text("x"))
	bad := []Options{
		{Name: "lower", Package: "a.b"},
		{Name: "Ok", Package: "Bad.Pkg"},
		{Name: "Ok", Package: "a.b", Styles: map[string]Style{"c": {Background: "red"}}},
		{Name: "Ok", Package: "a.b", Styles: map[string]Style{"c": {Padding: -1}}},
		{Name: "Text", Package: "a.b"},
		{Name: "View", Package: "a.b"},
		{Name: "Ok", Package: "a.in.fun"},
	}
	for _, o := range bad {
		if _, err := Kotlin(n, o); err == nil {
			t.Errorf("Kotlin accepted %+v", o)
		}
	}
	if _, err := Swift(n, Options{Name: "Text"}); err == nil {
		t.Error("Swift accepted a Name that shadows a SwiftUI type")
	}
	if _, err := Swift(n, Options{Name: "Ok"}); err != nil {
		t.Errorf("Swift needs no package: %v", err)
	}
}

func TestUnknownClassWarnsOnce(t *testing.T) {
	n := el("div", nil, el("p", []xango.Attr{a("class", "ghost card")}, xango.Text("a")), el("p", []xango.Attr{a("class", "ghost")}, xango.Text("b")))
	res, err := Kotlin(n, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "ghost" {
		t.Fatalf("warnings = %v", res.Warnings)
	}
}

func TestFragmentsFlattenAndRootWraps(t *testing.T) {
	n := xango.Frag(el("p", nil, xango.Text("a")), el("p", nil, xango.Text("b")))
	res, err := Kotlin(n, opts)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(res.Source, "Column(") != 1 || strings.Count(res.Source, "Text(text") != 2 {
		t.Fatalf("source:\n%s", res.Source)
	}
}

func TestInputIDsThatSanitizeAlikeGetDistinctState(t *testing.T) {
	n := el("div", nil,
		el("input", []xango.Attr{a("id", "a-b"), xango.On("input", func(xango.Event) {})}),
		el("input", []xango.Attr{a("id", "a_b"), xango.On("input", func(xango.Event) {})}),
		el("input", []xango.Attr{a("id", "é")}),
		el("input", []xango.Attr{a("id", "ü")}),
	)
	for lang, gen := range map[string]func(xango.Node, Options) (Result, error){"Kotlin": Kotlin, "Swift": Swift} {
		res, err := gen(n, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"field0", "field1", "field2", "field3"} {
			if strings.Count(res.Source, "var "+name+" ") != 1 {
				t.Errorf("%s: %s must be declared exactly once:\n%s", lang, name, res.Source)
			}
		}
	}
}

func TestSpaceBetweenTextNodesSurvives(t *testing.T) {
	n := el("p", nil, xango.Text("a"), xango.Text(" "), xango.Text("b"))
	k, _ := Kotlin(n, opts)
	s, _ := Swift(n, opts)
	if !strings.Contains(k.Source, `text = "a b"`) || !strings.Contains(s.Source, `Text("a b")`) {
		t.Fatalf("kotlin:\n%s\nswift:\n%s", k.Source, s.Source)
	}
	block := el("div", nil, xango.Text("\n  "), el("p", nil, xango.Text("x")), xango.Text("\n"))
	k, _ = Kotlin(block, opts)
	if strings.Count(k.Source, "Text(") != 1 {
		t.Fatalf("whitespace between blocks must be dropped:\n%s", k.Source)
	}
}

func TestKeyBeatsIDAndHandlerlessElementsNeedNoID(t *testing.T) {
	btn := xango.El("button", []xango.Attr{a("id", "idv"), click()}, xango.Text("x")).WithKey("keyv")
	res, err := Kotlin(btn, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Bindings) != 1 || res.Bindings[0].ID != "keyv" || !strings.Contains(res.Source, `dispatch("keyv", "click"`) {
		t.Fatalf("bindings %+v\n%s", res.Bindings, res.Source)
	}
	plain := el("div", nil, el("button", nil, xango.Text("x")), el("input", nil))
	res, err = Kotlin(plain, opts)
	if err != nil {
		t.Fatalf("elements without handlers must not need ids: %v", err)
	}
	if !strings.Contains(res.Source, "Button(onClick = {}") || len(res.Bindings) != 0 {
		t.Fatalf("source:\n%s", res.Source)
	}
}

func TestTextInputDispatchesTheEventsThatHaveHandlers(t *testing.T) {
	onChange := el("input", []xango.Attr{a("id", "t"), xango.On("change", func(xango.Event) {})})
	res, _ := Kotlin(onChange, opts)
	if len(res.Bindings) != 1 || res.Bindings[0] != (Binding{"t", "change"}) || !strings.Contains(res.Source, `dispatch("t", "change", it)`) {
		t.Fatalf("bindings %+v\n%s", res.Bindings, res.Source)
	}
	both := el("input", []xango.Attr{a("id", "t"), xango.On("input", func(xango.Event) {}), xango.On("change", func(xango.Event) {})})
	res, _ = Swift(both, opts)
	if len(res.Bindings) != 2 || !strings.Contains(res.Source, `dispatch("t", "input", new); dispatch("t", "change", new)`) {
		t.Fatalf("bindings %+v\n%s", res.Bindings, res.Source)
	}
}

func TestCheckboxState(t *testing.T) {
	on := el("input", []xango.Attr{a("id", "c"), a("type", "checkbox"), a("checked", "checked"), xango.On("change", func(xango.Event) {})})
	off := el("input", []xango.Attr{a("id", "c"), a("type", "checkbox"), a("checked", "false")})
	k, _ := Kotlin(on, opts)
	s, _ := Swift(on, opts)
	for _, want := range []string{`mutableStateOf(true)`, `Checkbox(checked = field0, onCheckedChange = { field0 = it; dispatch("c", "change", it.toString()) }`} {
		if !strings.Contains(k.Source, want) {
			t.Errorf("Kotlin lacks %q\n%s", want, k.Source)
		}
	}
	for _, want := range []string{"@State private var field0 = true", `Toggle("", isOn: $field0)`, ".labelsHidden()", `dispatch("c", "change", String(new))`} {
		if !strings.Contains(s.Source, want) {
			t.Errorf("Swift lacks %q\n%s", want, s.Source)
		}
	}
	if len(k.Bindings) != 1 || len(s.Bindings) != 1 {
		t.Errorf("bindings %+v %+v", k.Bindings, s.Bindings)
	}
	k, _ = Kotlin(off, opts)
	if !strings.Contains(k.Source, "mutableStateOf(false)") {
		t.Errorf(`checked="false" must be unchecked:\n%s`, k.Source)
	}
}

func TestHeadingLevels(t *testing.T) {
	kt := []string{"headlineLarge", "headlineMedium", "headlineSmall", "titleLarge", "titleMedium", "titleSmall"}
	sw := []string{".largeTitle", ".title", ".title2", ".title3", ".headline", ".subheadline"}
	for i := 0; i < 6; i++ {
		n := el("h"+string(rune('1'+i)), nil, xango.Text("x"))
		k, _ := Kotlin(n, opts)
		s, _ := Swift(n, opts)
		if !strings.Contains(k.Source, "MaterialTheme.typography."+kt[i]) || !strings.Contains(s.Source, ".font("+sw[i]+")") {
			t.Errorf("h%d:\n%s\n%s", i+1, k.Source, s.Source)
		}
	}
}

func TestSwiftStyleModifiersKeepOrder(t *testing.T) {
	res, err := Swift(el("div", []xango.Attr{a("class", "card")}, el("p", []xango.Attr{a("class", "cta")}, xango.Text("x"))), opts)
	if err != nil {
		t.Fatal(err)
	}
	pad, bg, radius := strings.Index(res.Source, ".padding(16)"), strings.Index(res.Source, ".background(Color(red: 0.953"), strings.Index(res.Source, ".cornerRadius(12)")
	if pad < 0 || pad >= bg || bg >= radius {
		t.Fatalf("modifier order wrong (%d %d %d):\n%s", pad, bg, radius, res.Source)
	}
	if !strings.Contains(res.Source, ".bold()") || !strings.Contains(res.Source, ".foregroundColor(Color(red: 1.000, green: 1.000, blue: 1.000))") {
		t.Fatalf("text style missing:\n%s", res.Source)
	}
}

func TestControlCharactersAndInvalidUTF8AreEscaped(t *testing.T) {
	n := el("p", nil, xango.Text("a\x00b\u2028c\x7f\xffd"))
	k, _ := Kotlin(n, opts)
	s, _ := Swift(n, opts)
	if !strings.Contains(k.Source, `"a\u0000b\u2028c\u007F\uFFFDd"`) {
		t.Errorf("Kotlin:\n%s", k.Source)
	}
	if !strings.Contains(s.Source, `"a\u{0}b\u{2028}c\u{7F}\u{FFFD}d"`) {
		t.Errorf("Swift:\n%s", s.Source)
	}
}

func TestJSONUsesTheSameMappingAndExposesHandlers(t *testing.T) {
	called := 0
	n := el("div", []xango.Attr{a("class", "card")},
		el("h2", nil, xango.Text("Hi")),
		el("input", []xango.Attr{a("id", "t"), a("value", "v"), xango.On("input", func(xango.Event) {})}),
		el("input", []xango.Attr{a("id", "c"), a("type", "checkbox"), a("checked", "checked"), xango.On("change", func(xango.Event) {})}),
		el("button", []xango.Attr{a("id", "go"), a("class", "cta"), xango.On("click", func(xango.Event) { called++ })}, xango.Text("Go")),
	)
	res, err := JSON(n, Options{Styles: opts.Styles})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"kind":"column"`, `"style":{"padding":16,"radius":12,"background":"#F3F4F6"}`,
		`{"kind":"text","text":"Hi","level":2}`,
		`{"kind":"textfield","value":"v","id":"t","events":["input"]}`,
		`{"kind":"checkbox","id":"c","events":["change"],"checked":true}`,
		`"kind":"button","text":"Go","id":"go","events":["click"]`,
	} {
		if !strings.Contains(res.Source, want) {
			t.Errorf("JSON lacks %s\n%s", want, res.Source)
		}
	}
	h := res.Handlers[Binding{ID: "go", Event: "click"}]
	if h == nil || len(res.Handlers) != 3 {
		t.Fatalf("handlers = %v", res.Handlers)
	}
	h(xango.Event{})
	if called != 1 {
		t.Fatal("the exposed handler must be the element's own")
	}
}

func TestJSONNeedsNoNameOrPackageButValidatesStyles(t *testing.T) {
	if _, err := JSON(el("p", nil, xango.Text("x")), Options{}); err != nil {
		t.Fatalf("name and package are not needed: %v", err)
	}
	if _, err := JSON(el("p", nil, xango.Text("x")), Options{Styles: map[string]Style{"c": {Color: "red"}}}); err == nil {
		t.Fatal("bad color accepted")
	}
}

type jsonNode struct {
	Kind     string      `json:"kind"`
	Text     string      `json:"text"`
	Value    *string     `json:"value"`
	Checked  *bool       `json:"checked"`
	ID       string      `json:"id"`
	Children []*jsonNode `json:"children"`
}

func TestJSONSchemaKeepsEmptyValuesAndRoundTripsText(t *testing.T) {
	n := el("div", nil,
		el("input", []xango.Attr{a("id", "t"), xango.On("input", func(xango.Event) {})}),
		el("input", []xango.Attr{a("id", "c"), a("type", "checkbox"), xango.On("change", func(xango.Event) {})}),
		el("p", nil, xango.Text("<b>& \xff</b>")),
	)
	res, err := JSON(n, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var root jsonNode
	if err := json.Unmarshal([]byte(res.Source), &root); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, res.Source)
	}
	field, box, text := root.Children[0], root.Children[1], root.Children[2]
	if field.Value == nil || *field.Value != "" {
		t.Errorf("an empty text field must still carry value: %s", res.Source)
	}
	if box.Checked == nil || *box.Checked {
		t.Errorf("an unchecked checkbox must still carry checked=false: %s", res.Source)
	}
	if field.Checked != nil || box.Value != nil {
		t.Errorf("value belongs to text fields and checked to checkboxes only: %s", res.Source)
	}
	if text.Text != "<b>& �</b>" {
		t.Errorf("text = %q", text.Text)
	}
}

func TestKeyBeatsIDInHandlersAndKinds(t *testing.T) {
	btn := xango.El("button", []xango.Attr{a("id", "idv"), click()}, xango.Text("x")).WithKey("keyv")
	res, err := JSON(btn, Options{})
	if err != nil {
		t.Fatal(err)
	}
	b := Binding{ID: "keyv", Event: "click"}
	if res.Handlers[b] == nil || res.Kinds[b] != "button" || len(res.Handlers) != 1 {
		t.Fatalf("handlers %v kinds %v", res.Handlers, res.Kinds)
	}
	if !strings.Contains(res.Source, `"id":"keyv"`) {
		t.Fatalf("JSON must carry the Key:\n%s", res.Source)
	}
}
