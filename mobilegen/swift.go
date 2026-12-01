package mobilegen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/elaous/xango"
)

// Swift emits a SwiftUI View for the tree.
func Swift(n xango.Node, o Options) (Result, error) {
	if err := o.validate(false); err != nil {
		return Result{}, err
	}
	root, b, err := build(n, o)
	if err != nil {
		return Result{}, err
	}
	w := &swWriter{}
	w.view(root, 2)

	var sb strings.Builder
	sb.WriteString("import SwiftUI\n\n")
	fmt.Fprintf(&sb, "struct %s: View {\n", o.Name)
	sb.WriteString("    var dispatch: (_ id: String, _ event: String, _ value: String) -> Void = { _, _, _ in }\n")
	for _, s := range w.state {
		sb.WriteString("    " + s + "\n")
	}
	sb.WriteString("\n    var body: some View {\n")
	sb.WriteString(w.body.String())
	sb.WriteString("    }\n}\n")
	return Result{Source: sb.String(), Bindings: b.bindings, Handlers: b.handlers, Kinds: b.kinds, Warnings: b.warnings}, nil
}

type swWriter struct {
	body  strings.Builder
	state []string
}

func swString(s string) string { return escapeLiteral(s, true) }

func swColor(hex string) string {
	return fmt.Sprintf("Color(red: %s, green: %s, blue: %s)", swByte(hex[1:3]), swByte(hex[3:5]), swByte(hex[5:7]))
}

func swByte(h string) string {
	v, _ := strconv.ParseUint(h, 16, 8)
	return fmt.Sprintf("%.3f", float64(v)/255)
}

var swHeading = map[int]string{1: ".largeTitle", 2: ".title", 3: ".title2", 4: ".title3", 5: ".headline", 6: ".subheadline"}

func (w *swWriter) line(depth int, format string, args ...any) {
	w.body.WriteString(strings.Repeat("    ", depth))
	fmt.Fprintf(&w.body, format, args...)
	w.body.WriteByte('\n')
}

func (w *swWriter) modifiers(depth int, s Style) {
	if s.Padding > 0 {
		w.line(depth, ".padding(%d)", s.Padding)
	}
	if s.Background != "" {
		w.line(depth, ".background(%s)", swColor(s.Background))
	}
	if s.Radius > 0 {
		w.line(depth, ".cornerRadius(%d)", s.Radius)
	}
}

func (w *swWriter) view(v *view, depth int) {
	switch v.kind {
	case kColumn, kRow:
		name := "VStack(alignment: .leading)"
		if v.kind == kRow {
			name = "HStack"
		}
		w.line(depth, "%s {", name)
		for _, c := range v.children {
			w.view(c, depth+1)
		}
		w.line(depth, "}")
		w.modifiers(depth, v.style)
	case kText:
		w.line(depth, "Text(%s)", swString(v.text))
		if v.level > 0 {
			w.line(depth+1, ".font(%s)", swHeading[v.level])
		} else if v.style.FontSize > 0 {
			w.line(depth+1, ".font(.system(size: %d))", v.style.FontSize)
		}
		if v.style.Bold {
			w.line(depth+1, ".bold()")
		}
		if v.style.Color != "" {
			w.line(depth+1, ".foregroundColor(%s)", swColor(v.style.Color))
		}
		w.modifiers(depth+1, v.style)
	case kButton:
		action := " { }"
		if len(v.events) > 0 {
			action = fmt.Sprintf(" { dispatch(%s, \"click\", \"\") }", swString(v.id))
		}
		w.line(depth, "Button(%s)%s", swString(v.text), action)
		if v.style.Bold {
			w.line(depth+1, ".bold()")
		}
		if v.style.Color != "" {
			w.line(depth+1, ".foregroundColor(%s)", swColor(v.style.Color))
		}
		w.modifiers(depth+1, v.style)
	case kTextField:
		name := v.state
		w.state = append(w.state, fmt.Sprintf("@State private var %s = %s", name, swString(v.text)))
		w.line(depth, "TextField(\"\", text: $%s)", name)
		w.onChange(depth+1, v, name, "new")
		w.modifiers(depth+1, v.style)
	case kCheckbox:
		name := v.state
		w.state = append(w.state, fmt.Sprintf("@State private var %s = %t", name, v.checked))
		w.line(depth, "Toggle(\"\", isOn: $%s)", name)
		w.line(depth+1, ".labelsHidden()")
		w.onChange(depth+1, v, name, "String(new)")
		w.modifiers(depth+1, v.style)
	}
}

func (w *swWriter) onChange(depth int, v *view, name, value string) {
	if len(v.events) == 0 {
		return
	}
	var calls []string
	for _, e := range v.events {
		calls = append(calls, fmt.Sprintf("dispatch(%s, %s, %s)", swString(v.id), swString(e), value))
	}
	w.line(depth, ".onChange(of: %s) { _, new in %s }", name, strings.Join(calls, "; "))
}
