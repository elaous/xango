package mobilegen

import (
	"fmt"
	"strings"

	"github.com/elaous/xango"
)

// Kotlin emits a Jetpack Compose function for the tree.
func Kotlin(n xango.Node, o Options) (Result, error) {
	if err := o.validate(true); err != nil {
		return Result{}, err
	}
	root, b, err := build(n, o)
	if err != nil {
		return Result{}, err
	}
	k := &ktWriter{}
	k.view(root, 1)

	var sb strings.Builder
	fmt.Fprintf(&sb, "package %s\n\n", o.Package)
	sb.WriteString(ktImports)
	sb.WriteString("\n@Composable\n")
	fmt.Fprintf(&sb, "fun %s(dispatch: (id: String, event: String, value: String) -> Unit = { _, _, _ -> }) {\n", o.Name)
	for _, s := range k.state {
		sb.WriteString("    " + s + "\n")
	}
	sb.WriteString(k.body.String())
	sb.WriteString("}\n")
	return Result{Source: sb.String(), Bindings: b.bindings, Warnings: b.warnings}, nil
}

const ktImports = `import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
`

type ktWriter struct {
	body  strings.Builder
	state []string
}

func ktString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

func ktColor(hex string) string {
	return "Color(0xFF" + strings.ToUpper(hex[1:]) + ")"
}

func ktIdent(id string) string {
	var sb strings.Builder
	sb.WriteString("s_")
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			sb.WriteRune(r)
		} else {
			sb.WriteByte('_')
		}
	}
	return sb.String()
}

func ktModifier(s Style) string {
	m := "Modifier"
	if s.Background != "" {
		if s.Radius > 0 {
			m += fmt.Sprintf(".clip(RoundedCornerShape(%d.dp))", s.Radius)
		}
		m += ".background(" + ktColor(s.Background) + ")"
	}
	if s.Padding > 0 {
		m += fmt.Sprintf(".padding(%d.dp)", s.Padding)
	}
	return m
}

var ktHeading = map[int]string{1: "headlineLarge", 2: "headlineMedium", 3: "headlineSmall", 4: "titleLarge", 5: "titleMedium", 6: "titleSmall"}

func (k *ktWriter) line(depth int, format string, args ...any) {
	k.body.WriteString(strings.Repeat("    ", depth))
	fmt.Fprintf(&k.body, format, args...)
	k.body.WriteByte('\n')
}

func (k *ktWriter) view(v *view, depth int) {
	mod := ktModifier(v.style)
	switch v.kind {
	case kColumn, kRow:
		name := "Column"
		if v.kind == kRow {
			name = "Row"
		}
		k.line(depth, "%s(modifier = %s) {", name, mod)
		for _, c := range v.children {
			k.view(c, depth+1)
		}
		k.line(depth, "}")
	case kText:
		args := []string{"text = " + ktString(v.text), "modifier = " + mod}
		if v.level > 0 {
			args = append(args, "style = MaterialTheme.typography."+ktHeading[v.level])
		}
		if v.style.Color != "" {
			args = append(args, "color = "+ktColor(v.style.Color))
		}
		if v.style.FontSize > 0 {
			args = append(args, fmt.Sprintf("fontSize = %d.sp", v.style.FontSize))
		}
		if v.style.Bold {
			args = append(args, "fontWeight = FontWeight.Bold")
		}
		k.line(depth, "Text(%s)", strings.Join(args, ", "))
	case kButton:
		args := []string{fmt.Sprintf("onClick = { dispatch(%s, \"click\", \"\") }", ktString(v.id))}
		if v.style.Background != "" || v.style.Color != "" {
			colors := []string{}
			if v.style.Background != "" {
				colors = append(colors, "containerColor = "+ktColor(v.style.Background))
			}
			if v.style.Color != "" {
				colors = append(colors, "contentColor = "+ktColor(v.style.Color))
			}
			args = append(args, "colors = ButtonDefaults.buttonColors("+strings.Join(colors, ", ")+")")
		}
		if v.style.Radius > 0 {
			args = append(args, fmt.Sprintf("shape = RoundedCornerShape(%d.dp)", v.style.Radius))
		}
		if v.style.Padding > 0 {
			args = append(args, fmt.Sprintf("contentPadding = PaddingValues(%d.dp)", v.style.Padding))
		}
		k.line(depth, "Button(%s) {", strings.Join(args, ", "))
		label := []string{"text = " + ktString(v.text)}
		if v.style.Bold {
			label = append(label, "fontWeight = FontWeight.Bold")
		}
		k.line(depth+1, "Text(%s)", strings.Join(label, ", "))
		k.line(depth, "}")
	case kTextField:
		name := ktIdent(v.id)
		k.state = append(k.state, fmt.Sprintf("var %s by remember { mutableStateOf(%s) }", name, ktString(v.text)))
		k.line(depth, "TextField(value = %s, onValueChange = { %s = it; dispatch(%s, \"input\", it) }, modifier = %s)", name, name, ktString(v.id), mod)
	case kCheckbox:
		name := ktIdent(v.id)
		k.state = append(k.state, fmt.Sprintf("var %s by remember { mutableStateOf(%t) }", name, v.checked))
		k.line(depth, "Checkbox(checked = %s, onCheckedChange = { %s = it; dispatch(%s, \"change\", it.toString()) }, modifier = %s)", name, name, ktString(v.id), mod)
	}
}
