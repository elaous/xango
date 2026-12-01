package br.example.hello

import android.util.Log

interface Bridge {
    fun tree(): String

    @Throws(Exception::class)
    fun dispatch(rev: Long, id: String, event: String, value: String): String
}

interface BridgeFactory {
    fun create(): Bridge
}

object Bridges {
    fun create(): Bridge =
        try {
            val factory = Class.forName("br.example.hello.GoBridgeFactory").getDeclaredConstructor().newInstance()
            (factory as BridgeFactory).create()
        } catch (e: ClassNotFoundException) {
            SampleBridge()
        } catch (e: LinkageError) {
            Log.w("xango", "Go library unavailable on this device, using SampleBridge", e)
            SampleBridge()
        }
}
