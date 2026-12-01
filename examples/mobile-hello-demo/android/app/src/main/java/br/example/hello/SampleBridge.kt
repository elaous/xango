package br.example.hello

import org.json.JSONArray
import org.json.JSONObject

/** Runs the demo in Kotlin so the app works without the Go library. */
class SampleBridge : Bridge {
    private var rev = 1L
    private var name = "xango"
    private var greetings = 0

    override fun tree(): String = render()

    override fun dispatch(rev: Long, id: String, event: String, value: String): String {
        check(rev == this.rev) { "stale tree: event is for revision $rev, current is ${this.rev}" }
        when (id) {
            "greet" -> greetings++
            "name" -> name = value
            else -> error("no handler for $id")
        }
        this.rev++
        return render()
    }

    private fun render(): String {
        val card = JSONObject()
            .put("kind", "column")
            .put("style", JSONObject().put("padding", 16).put("radius", 12).put("background", "#F3F4F6"))
            .put(
                "children",
                JSONArray()
                    .put(JSONObject().put("kind", "text").put("text", "Hello, $name!").put("level", 1))
                    .put(
                        JSONObject().put("kind", "text").put("text", "Greeted $greetings times.")
                            .put("style", JSONObject().put("color", "#6B7280").put("fontSize", 14)),
                    )
                    .put(
                        JSONObject().put("kind", "textfield").put("value", name).put("id", "name")
                            .put("events", JSONArray().put("input")),
                    )
                    .put(
                        JSONObject().put("kind", "button").put("text", "Greet").put("id", "greet")
                            .put("events", JSONArray().put("click"))
                            .put(
                                "style",
                                JSONObject().put("padding", 8).put("radius", 8).put("background", "#1A56DB")
                                    .put("color", "#FFFFFF").put("bold", true),
                            ),
                    ),
            )
        return JSONObject().put("rev", rev).put("root", card).toString()
    }
}
