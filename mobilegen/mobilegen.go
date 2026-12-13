// Package mobilegen walks a xango.Node tree and emits equivalent native UI
// source: Jetpack Compose (Kotlin) and SwiftUI (Swift).
//
// Generated code is a snapshot of the tree: field and checkbox state starts
// from the value and checked attributes and later tree updates are not applied.
// Elements with an event handler call a dispatch function with (id, event,
// value); the host app routes it back to the component logic. Such elements
// MUST carry a Key or an id attribute; Key wins, as in the gio renderer.
//
// Supported: div, section, main, header, footer, nav, ul, ol, li, form,
// span, p, label, a, h1 to h6, button, input (text, checkbox). Other tags,
// raw content and host nodes are errors. Color, FontSize and Bold apply to
// text and buttons only. The Swift output needs iOS 17 or later.
package mobilegen

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/elaous/xango"
)

type Style struct {
	Padding    int    `json:"padding,omitempty"`
	Radius     int    `json:"radius,omitempty"`
	FontSize   int    `json:"fontSize,omitempty"`
	Bold       bool   `json:"bold,omitempty"`
	Background string `json:"background,omitempty"`
	Color      string `json:"color,omitempty"`
}

type Options struct {
	// Name is the generated Composable function or SwiftUI View.
	Name string
	// Package is the Kotlin package; ignored for Swift.
	Package string
	// Styles maps a class name to its native style; classes apply in order.
	Styles map[string]Style
}

type Binding struct {
	ID    string
	Event string
}

type Result struct {
	Source   string
	Bindings []Binding
	// Handlers holds the event handler of each binding.
	Handlers map[Binding]xango.EventHandler
	// Kinds names the element behind each binding: "button", "textfield" or "checkbox".
	Kinds map[Binding]string
	// Warnings lists classes with no entry in Options.Styles.
	Warnings []string
}

type kind int

const (
	kColumn kind = iota
	kRow
	kText
	kButton
	kTextField
	kCheckbox
)

type view struct {
	kind     kind
	text     string
	id       string
	checked  bool
	state    string
	events   []string
	level    int
	style    Style
	children []*view
}

var (
	namePattern    = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	packagePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)
	colorPattern   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	headingLevels  = map[string]int{"h1": 1, "h2": 2, "h3": 3, "h4": 4, "h5": 5, "h6": 6}
)

var reservedNames = map[string]bool{
	"Text": true, "Column": true, "Row": true, "Button": true, "Checkbox": true, "TextField": true,
	"MaterialTheme": true, "Modifier": true, "Color": true, "Composable": true, "FontWeight": true,
	"ButtonDefaults": true, "PaddingValues": true, "RoundedCornerShape": true,
	"View": true, "VStack": true, "HStack": true, "Toggle": true, "SwiftUI": true, "State": true,
	"Any": true, "Type": true, "Self": true, "Protocol": true, "String": true, "Int": true, "Bool": true,
}

var kotlinKeywords = map[string]bool{
	"as": true, "break": true, "class": true, "continue": true, "do": true, "else": true, "false": true,
	"for": true, "fun": true, "if": true, "in": true, "interface": true, "is": true, "null": true,
	"object": true, "package": true, "return": true, "super": true, "this": true, "throw": true,
	"true": true, "try": true, "typealias": true, "typeof": true, "val": true, "var": true,
	"when": true, "while": true,
}

func (o Options) validate(needPackage bool) error {
	if err := o.validateName(needPackage); err != nil {
		return err
	}
	return o.validateStyles()
}

func (o Options) validateName(needPackage bool) error {
	if !namePattern.MatchString(o.Name) {
		return fmt.Errorf("mobilegen: Name %q must match %s", o.Name, namePattern)
	}
	if reservedNames[o.Name] {
		return fmt.Errorf("mobilegen: Name %q would shadow a Compose or SwiftUI type", o.Name)
	}
	if needPackage {
		if !packagePattern.MatchString(o.Package) {
			return fmt.Errorf("mobilegen: Package %q must match %s", o.Package, packagePattern)
		}
		for _, seg := range strings.Split(o.Package, ".") {
			if kotlinKeywords[seg] {
				return fmt.Errorf("mobilegen: Package segment %q is a Kotlin keyword", seg)
			}
		}
	}
	return nil
}

func (o Options) validateStyles() error {
	for class, s := range o.Styles {
		for _, c := range []string{s.Background, s.Color} {
			if c != "" && !colorPattern.MatchString(c) {
				return fmt.Errorf("mobilegen: style %q has color %q, want #RRGGBB", class, c)
			}
		}
		if s.Padding < 0 || s.Radius < 0 || s.FontSize < 0 {
			return fmt.Errorf("mobilegen: style %q has a negative size", class)
		}
	}
	return nil
}

type builder struct {
	opts     Options
	bindings []Binding
	handlers map[Binding]xango.EventHandler
	kinds    map[Binding]string
	warnings []string
	seenWarn map[string]bool
	ids      map[string]bool
	states   int
}

func build(n xango.Node, o Options) (*view, *builder, error) {
	b := &builder{opts: o, seenWarn: map[string]bool{}, ids: map[string]bool{}, handlers: map[Binding]xango.EventHandler{}, kinds: map[Binding]string{}}
	nodes, err := b.walk(n, "root")
	if err != nil {
		return nil, nil, err
	}
	nodes = dropBlankText(nodes)
	if len(nodes) == 1 && (nodes[0].kind == kColumn || nodes[0].kind == kRow) {
		return nodes[0], b, nil
	}
	return &view{kind: kColumn, children: nodes}, b, nil
}

func (b *builder) walk(n xango.Node, path string) ([]*view, error) {
	switch n.Kind {
	case xango.KindText:
		if n.Text == "" {
			return nil, nil
		}
		return []*view{{kind: kText, text: n.Text}}, nil
	case xango.KindFragment:
		return b.walkChildren(n.Children, path)
	case xango.KindRaw:
		return nil, fmt.Errorf("mobilegen: %s: raw content has no native form", path)
	case xango.KindHost:
		return nil, fmt.Errorf("mobilegen: %s: host node %q has no native form", path, n.Tag)
	case xango.KindElement:
		v, err := b.element(n, path+"/"+n.Tag)
		if err != nil || v == nil {
			return nil, err
		}
		return []*view{v}, nil
	}
	return nil, fmt.Errorf("mobilegen: %s: unknown node kind %d", path, n.Kind)
}

func (b *builder) walkChildren(children []xango.Node, path string) ([]*view, error) {
	var out []*view
	for i, c := range children {
		vs, err := b.walk(c, fmt.Sprintf("%s[%d]", path, i))
		if err != nil {
			return nil, err
		}
		out = append(out, vs...)
	}
	return out, nil
}

func attr(n xango.Node, name string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name == name && a.Handler == nil {
			return a.Value, true
		}
	}
	return "", false
}

func handlerOf(n xango.Node, event string) xango.EventHandler {
	for _, a := range n.Attrs {
		if a.Name == event && a.Handler != nil {
			return a.Handler
		}
	}
	return nil
}

func hasHandler(n xango.Node, event string) bool {
	return handlerOf(n, event) != nil
}

func (b *builder) style(n xango.Node) Style {
	var s Style
	class, _ := attr(n, "class")
	for _, c := range strings.Fields(class) {
		cs, ok := b.opts.Styles[c]
		if !ok {
			if !b.seenWarn[c] {
				b.seenWarn[c] = true
				b.warnings = append(b.warnings, c)
			}
			continue
		}
		if cs.Padding != 0 {
			s.Padding = cs.Padding
		}
		if cs.Radius != 0 {
			s.Radius = cs.Radius
		}
		if cs.FontSize != 0 {
			s.FontSize = cs.FontSize
		}
		s.Bold = s.Bold || cs.Bold
		if cs.Background != "" {
			s.Background = cs.Background
		}
		if cs.Color != "" {
			s.Color = cs.Color
		}
	}
	return s
}

func (b *builder) interactiveID(n xango.Node, path string) (string, error) {
	id := n.Key
	if id == "" {
		id, _ = attr(n, "id")
	}
	if id == "" {
		return "", fmt.Errorf("mobilegen: %s: interactive element needs an id attribute or Key", path)
	}
	if b.ids[id] {
		return "", fmt.Errorf("mobilegen: %s: duplicate id %q", path, id)
	}
	b.ids[id] = true
	return id, nil
}

func dropBlankText(vs []*view) []*view {
	var out []*view
	for _, v := range vs {
		if v.kind == kText && strings.TrimSpace(v.text) == "" {
			continue
		}
		out = append(out, v)
	}
	return out
}

func plainText(vs []*view) (string, bool) {
	var sb strings.Builder
	for _, v := range vs {
		if v.kind != kText {
			return "", false
		}
		sb.WriteString(v.text)
	}
	return sb.String(), true
}

func (b *builder) element(n xango.Node, path string) (*view, error) {
	style := b.style(n)
	switch tag := n.Tag; {
	case tag == "div" || tag == "section" || tag == "main" || tag == "header" || tag == "footer" || tag == "nav" || tag == "ul" || tag == "ol" || tag == "li" || tag == "form":
		kids, err := b.walkChildren(n.Children, path)
		if err != nil {
			return nil, err
		}
		kids = dropBlankText(kids)
		k := kColumn
		if axis, _ := attr(n, "data-axis"); axis == "horizontal" {
			k = kRow
		}
		return &view{kind: k, style: style, children: kids}, nil
	case tag == "span" || tag == "p" || tag == "label" || tag == "a" || headingLevels[tag] > 0:
		kids, err := b.walkChildren(n.Children, path)
		if err != nil {
			return nil, err
		}
		if text, ok := plainText(kids); ok {
			return &view{kind: kText, text: text, level: headingLevels[tag], style: style}, nil
		}
		return &view{kind: kRow, style: style, children: dropBlankText(kids)}, nil
	case tag == "button":
		kids, err := b.walkChildren(n.Children, path)
		if err != nil {
			return nil, err
		}
		label, ok := plainText(kids)
		if !ok {
			return nil, fmt.Errorf("mobilegen: %s: button content must be text", path)
		}
		v := &view{kind: kButton, text: label, style: style}
		if err := b.bind(n, path, v, "click"); err != nil {
			return nil, err
		}
		return v, nil
	case tag == "input":
		typ, _ := attr(n, "type")
		switch typ {
		case "", "text":
			value, _ := attr(n, "value")
			v := &view{kind: kTextField, text: value, style: style, state: b.newState()}
			if err := b.bind(n, path, v, "input", "change"); err != nil {
				return nil, err
			}
			return v, nil
		case "checkbox":
			checked, ok := attr(n, "checked")
			v := &view{kind: kCheckbox, checked: ok && checked != "false", style: style, state: b.newState()}
			if err := b.bind(n, path, v, "change"); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, fmt.Errorf("mobilegen: %s: input type %q is not supported", path, typ)
	}
	return nil, fmt.Errorf("mobilegen: %s: tag %q is not supported", path, n.Tag)
}

func (b *builder) newState() string {
	name := fmt.Sprintf("field%d", b.states)
	b.states++
	return name
}

// bind records the events that have a handler; those need an id.
func (b *builder) bind(n xango.Node, path string, v *view, events ...string) error {
	for _, e := range events {
		if hasHandler(n, e) {
			v.events = append(v.events, e)
		}
	}
	if len(v.events) == 0 {
		return nil
	}
	id, err := b.interactiveID(n, path)
	if err != nil {
		return err
	}
	v.id = id
	for _, e := range v.events {
		binding := Binding{ID: id, Event: e}
		b.bindings = append(b.bindings, binding)
		b.handlers[binding] = handlerOf(n, e)
		b.kinds[binding] = jsonKinds[v.kind]
	}
	return nil
}

func escapeLiteral(s string, swift bool) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range strings.ToValidUTF8(s, "\uFFFD") {
		switch {
		case r == '\\':
			sb.WriteString(`\\`)
		case r == '"':
			sb.WriteString(`\"`)
		case r == '$' && !swift:
			sb.WriteString(`\$`)
		case r == '\n':
			sb.WriteString(`\n`)
		case r == '\r':
			sb.WriteString(`\r`)
		case r == '\t':
			sb.WriteString(`\t`)
		case r < 0x20 || r == 0x7f || r == 0x2028 || r == 0x2029 || r == 0xFFFD:
			if swift {
				fmt.Fprintf(&sb, `\u{%X}`, r)
			} else {
				fmt.Fprintf(&sb, `\u%04X`, r)
			}
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}
