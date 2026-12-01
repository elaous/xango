package br.example.hello

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private class Outgoing(val id: String, val event: String, val value: String, val edit: Boolean)

/**
 * Holds the tree Go last sent. Events go to Go one at a time, in order, off the main thread.
 * A text field shows what the user typed; Go's value replaces it only when every edit
 * the user made to that field has been answered, so fast typing is never overwritten.
 */
class XangoModel(private val bridge: Bridge, scope: CoroutineScope) {
    var tree by mutableStateOf(parseTree(bridge.tree()))
        private set
    var error by mutableStateOf<String?>(null)
        private set

    private val fields = mutableStateMapOf<String, String>()
    private val pending = HashMap<String, Int>()
    private val queue = Channel<Outgoing>(Channel.UNLIMITED)

    @Volatile
    private var rev = tree.rev

    init {
        syncFields(tree)
        scope.launch(Dispatchers.Default) {
            for (event in queue) process(event)
        }
    }

    fun fieldValue(node: XangoNode): String = fields[node.id] ?: node.value ?: ""

    fun click(node: XangoNode) {
        if ("click" in node.events) queue.trySend(Outgoing(node.id, "click", "", edit = false))
    }

    fun edit(node: XangoNode, value: String) {
        fields[node.id] = value
        val event = node.events.firstOrNull { it == "input" || it == "change" } ?: return
        pending[node.id] = (pending[node.id] ?: 0) + 1
        queue.trySend(Outgoing(node.id, event, value, edit = true))
    }

    fun toggle(node: XangoNode, checked: Boolean) {
        if ("change" in node.events) queue.trySend(Outgoing(node.id, "change", checked.toString(), edit = false))
    }

    private suspend fun process(out: Outgoing) {
        val result = runCatching { bridge.dispatch(rev, out.id, out.event, out.value) }
        withContext(Dispatchers.Main) {
            if (out.edit) pending[out.id] = (pending[out.id] ?: 1) - 1
            result
                .onSuccess {
                    error = null
                    apply(parseTree(it))
                }
                .onFailure {
                    error = it.message
                    apply(parseTree(bridge.tree()))
                }
        }
    }

    private fun apply(next: XangoTree) {
        tree = next
        rev = next.rev
        syncFields(next)
    }

    private fun syncFields(next: XangoTree) {
        for (field in next.root.textFields()) {
            if ((pending[field.id] ?: 0) == 0) fields[field.id] = field.value ?: ""
        }
    }
}
