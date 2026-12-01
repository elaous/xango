package mobilegen

import (
	"encoding/json"

	"github.com/elaous/xango"
)

type jsonView struct {
	Kind     string     `json:"kind"`
	Text     string     `json:"text,omitempty"`
	Value    string     `json:"value,omitempty"`
	ID       string     `json:"id,omitempty"`
	Events   []string   `json:"events,omitempty"`
	Checked  bool       `json:"checked,omitempty"`
	Level    int        `json:"level,omitempty"`
	Style    *Style     `json:"style,omitempty"`
	Children []jsonView `json:"children,omitempty"`
}

var jsonKinds = map[kind]string{
	kColumn: "column", kRow: "row", kText: "text",
	kButton: "button", kTextField: "textfield", kCheckbox: "checkbox",
}

func toJSONView(v *view) jsonView {
	j := jsonView{Kind: jsonKinds[v.kind], ID: v.id, Events: v.events, Checked: v.checked, Level: v.level}
	switch v.kind {
	case kTextField:
		j.Value = v.text
	default:
		j.Text = v.text
	}
	if v.style != (Style{}) {
		st := v.style
		j.Style = &st
	}
	for _, c := range v.children {
		j.Children = append(j.Children, toJSONView(c))
	}
	return j
}

// JSON emits the tree as JSON for a native interpreter. Options.Name and
// Options.Package are not used. Result.Source holds the JSON.
func JSON(n xango.Node, o Options) (Result, error) {
	if err := o.validateStyles(); err != nil {
		return Result{}, err
	}
	root, b, err := build(n, o)
	if err != nil {
		return Result{}, err
	}
	data, err := json.Marshal(toJSONView(root))
	if err != nil {
		return Result{}, err
	}
	return Result{Source: string(data), Bindings: b.bindings, Handlers: b.handlers, Warnings: b.warnings}, nil
}
