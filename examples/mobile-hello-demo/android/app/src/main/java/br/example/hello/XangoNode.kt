package br.example.hello

import org.json.JSONArray
import org.json.JSONObject

data class XangoStyle(
    val padding: Int = 0,
    val radius: Int = 0,
    val fontSize: Int = 0,
    val bold: Boolean = false,
    val background: String? = null,
    val color: String? = null,
)

data class XangoNode(
    val kind: String,
    val text: String = "",
    val value: String? = null,
    val checked: Boolean? = null,
    val id: String = "",
    val events: List<String> = emptyList(),
    val level: Int = 0,
    val style: XangoStyle = XangoStyle(),
    val children: List<XangoNode> = emptyList(),
)

data class XangoTree(val rev: Long, val root: XangoNode)

fun parseTree(json: String): XangoTree {
    val o = JSONObject(json)
    return XangoTree(o.getLong("rev"), parseNode(o.getJSONObject("root")))
}

private fun parseNode(o: JSONObject): XangoNode {
    val style = o.optJSONObject("style")?.let {
        XangoStyle(
            padding = it.optInt("padding"),
            radius = it.optInt("radius"),
            fontSize = it.optInt("fontSize"),
            bold = it.optBoolean("bold"),
            background = it.optString("background").ifEmpty { null },
            color = it.optString("color").ifEmpty { null },
        )
    } ?: XangoStyle()
    return XangoNode(
        kind = o.getString("kind"),
        text = o.optString("text"),
        value = if (o.has("value")) o.getString("value") else null,
        checked = if (o.has("checked")) o.getBoolean("checked") else null,
        id = o.optString("id"),
        events = o.optJSONArray("events").strings(),
        level = o.optInt("level"),
        style = style,
        children = o.optJSONArray("children").nodes(),
    )
}

private fun JSONArray?.strings(): List<String> =
    if (this == null) emptyList() else List(length()) { getString(it) }

private fun JSONArray?.nodes(): List<XangoNode> =
    if (this == null) emptyList() else List(length()) { parseNode(getJSONObject(it)) }

fun XangoNode.textFields(): List<XangoNode> =
    (if (kind == "textfield") listOf(this) else emptyList()) + children.flatMap { it.textFields() }
