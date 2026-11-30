// Package mobilegen walks a xango.Node tree and emits equivalent native UI
// source: Jetpack Compose (Kotlin) and SwiftUI (Swift).
//
// Generated code is a snapshot of the tree. Interactive elements call a
// dispatch function with (id, event, value); the host app routes it back to
// the component logic. Interactive elements MUST carry an id attribute or a Key.
package mobilegen

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/elaous/xango"
)

type Style struct {
	Padding    int
	Radius     int
	FontSize   int
	Bold       bool
	Background string
	Color      string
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

func (o Options) validate(needPackage bool) error {
	if !namePattern.MatchString(o.Name) {
		return fmt.Errorf("mobilegen: Name %q must match %s", o.Name, namePattern)
	}
	if needPackage && !packagePattern.MatchString(o.Package) {
		return fmt.Errorf("mobilegen: Package %q must match %s", o.Package, packagePattern)
	}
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
	warnings []string
	seenWarn map[string]bool
	ids      map[string]bool
}

func build(n xango.Node, o Options) (*view, *builder, error) {
	b := &builder{opts: o, seenWarn: map[string]bool{}, ids: map[string]bool{}}
	nodes, err := b.walk(n, "root")
	if err != nil {
		return nil, nil, err
	}
	if len(nodes) == 1 && (nodes[0].kind == kColumn || nodes[0].kind == kRow) {
		return nodes[0], b, nil
	}
	return &view{kind: kColumn, children: nodes}, b, nil
}

func (b *builder) walk(n xango.Node, path string) ([]*view, error) {
	switch n.Kind {
	case xango.KindText:
		if strings.TrimSpace(n.Text) == "" {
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

func hasHandler(n xango.Node, event string) bool {
	for _, a := range n.Attrs {
		if a.Name == event && a.Handler != nil {
			return true
		}
	}
	return false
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
	id, _ := attr(n, "id")
	if id == "" {
		id = n.Key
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
		return &view{kind: kRow, style: style, children: kids}, nil
	case tag == "button":
		id, err := b.interactiveID(n, path)
		if err != nil {
			return nil, err
		}
		kids, err := b.walkChildren(n.Children, path)
		if err != nil {
			return nil, err
		}
		label, ok := plainText(kids)
		if !ok {
			return nil, fmt.Errorf("mobilegen: %s: button content must be text", path)
		}
		if hasHandler(n, "click") {
			b.bindings = append(b.bindings, Binding{ID: id, Event: "click"})
		}
		return &view{kind: kButton, id: id, text: label, style: style}, nil
	case tag == "input":
		typ, _ := attr(n, "type")
		id, err := b.interactiveID(n, path)
		if err != nil {
			return nil, err
		}
		switch typ {
		case "", "text":
			value, _ := attr(n, "value")
			if hasHandler(n, "input") || hasHandler(n, "change") {
				b.bindings = append(b.bindings, Binding{ID: id, Event: "input"})
			}
			return &view{kind: kTextField, id: id, text: value, style: style}, nil
		case "checkbox":
			_, checked := attr(n, "checked")
			if hasHandler(n, "change") {
				b.bindings = append(b.bindings, Binding{ID: id, Event: "change"})
			}
			return &view{kind: kCheckbox, id: id, checked: checked, style: style}, nil
		}
		return nil, fmt.Errorf("mobilegen: %s: input type %q is not supported", path, typ)
	}
	return nil, fmt.Errorf("mobilegen: %s: tag %q is not supported", path, n.Tag)
}
