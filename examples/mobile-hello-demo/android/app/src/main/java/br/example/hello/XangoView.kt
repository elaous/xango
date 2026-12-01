package br.example.hello

import androidx.compose.foundation.background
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
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

@Composable
fun XangoView(model: XangoModel) {
    Column {
        model.error?.let { Text(text = it, color = Color.Red) }
        Render(model.tree.root, model)
    }
}

private fun hex(value: String): Color = Color(android.graphics.Color.parseColor(value))

private fun XangoStyle.modifier(): Modifier {
    var m: Modifier = Modifier
    if (background != null) {
        if (radius > 0) m = m.clip(RoundedCornerShape(radius.dp))
        m = m.background(hex(background))
    }
    if (padding > 0) m = m.padding(padding.dp)
    return m
}

@Composable
private fun headline(level: Int): TextStyle {
    val t = MaterialTheme.typography
    return when (level) {
        1 -> t.headlineLarge
        2 -> t.headlineMedium
        3 -> t.headlineSmall
        4 -> t.titleLarge
        5 -> t.titleMedium
        6 -> t.titleSmall
        else -> t.bodyLarge
    }
}

@Composable
private fun Render(node: XangoNode, model: XangoModel) {
    val style = node.style
    when (node.kind) {
        "column" -> Column(modifier = style.modifier()) { node.children.forEach { Render(it, model) } }
        "row" -> Row(modifier = style.modifier()) { node.children.forEach { Render(it, model) } }
        "text" -> Text(
            text = node.text,
            modifier = style.modifier(),
            style = headline(node.level),
            color = style.color?.let { hex(it) } ?: Color.Unspecified,
            fontSize = if (style.fontSize > 0) style.fontSize.sp else androidx.compose.ui.unit.TextUnit.Unspecified,
            fontWeight = if (style.bold) FontWeight.Bold else null,
        )
        "button" -> Button(
            onClick = { model.click(node) },
            colors = ButtonDefaults.buttonColors(
                containerColor = style.background?.let { hex(it) } ?: MaterialTheme.colorScheme.primary,
                contentColor = style.color?.let { hex(it) } ?: MaterialTheme.colorScheme.onPrimary,
            ),
            shape = if (style.radius > 0) RoundedCornerShape(style.radius.dp) else ButtonDefaults.shape,
            contentPadding = if (style.padding > 0) PaddingValues(style.padding.dp) else ButtonDefaults.ContentPadding,
        ) {
            Text(text = node.text, fontWeight = if (style.bold) FontWeight.Bold else null)
        }
        "textfield" -> TextField(
            value = model.fieldValue(node),
            onValueChange = { model.edit(node, it) },
            readOnly = node.id.isEmpty(),
            modifier = style.modifier(),
        )
        "checkbox" -> Checkbox(
            checked = node.checked ?: false,
            onCheckedChange = { model.toggle(node, it) },
            modifier = style.modifier(),
        )
    }
}
