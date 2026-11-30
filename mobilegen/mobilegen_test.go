package mobilegen

import (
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
		`var s_name by remember { mutableStateOf("xango") }`,
		`dispatch("name", "input", it)`,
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
		`@State private var s_name = "xango"`,
		"VStack(alignment: .leading) {",
		`Text("Hello, xango")`,
		".font(.largeTitle)",
		`.onChange(of: s_name) { dispatch("name", "input", $0) }`,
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
	cases := map[string]xango.Node{
		"unsupported tag":     el("div", nil, el("canvas", nil)),
		"raw content":         el("div", nil, xango.Raw("<b>x</b>")),
		"host node":           el("div", nil, xango.Host("map", nil)),
		"button without id":   el("button", []xango.Attr{click()}, xango.Text("x")),
		"button with element": el("button", []xango.Attr{a("id", "b")}, el("span", nil, el("b", nil, xango.Text("x")))),
		"unsupported input":   el("input", []xango.Attr{a("id", "d"), a("type", "date")}),
		"duplicate ids":       el("div", nil, el("button", []xango.Attr{a("id", "x")}, xango.Text("a")), el("button", []xango.Attr{a("id", "x")}, xango.Text("b"))),
	}
	for name, n := range cases {
		if _, err := Kotlin(n, opts); err == nil {
			t.Errorf("%s: Kotlin accepted it", name)
		}
		if _, err := Swift(n, opts); err == nil {
			t.Errorf("%s: Swift accepted it", name)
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
	}
	for _, o := range bad {
		if _, err := Kotlin(n, o); err == nil {
			t.Errorf("Kotlin accepted %+v", o)
		}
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
