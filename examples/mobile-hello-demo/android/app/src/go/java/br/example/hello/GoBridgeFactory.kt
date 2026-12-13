package br.example.hello

import br.example.hello.hellomobile.Hellomobile

class GoBridgeFactory : BridgeFactory {
    override fun create(): Bridge {
        val app = Hellomobile.newApp()
        return object : Bridge {
            override fun tree(): String = app.tree()

            override fun dispatch(rev: Long, id: String, event: String, value: String): String =
                app.dispatch(rev, id, event, value)
        }
    }
}
