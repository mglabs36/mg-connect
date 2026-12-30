package com.mgconnect.app.core

/** Ortak Go çekirdeği (libmgc.so). Metinler UTF-8 JSON'dur. */
object Native {
    init { System.loadLibrary("mgc") }
    @JvmStatic external fun start(cfg: ByteArray): ByteArray
    @JvmStatic external fun call(req: ByteArray): ByteArray
    @JvmStatic external fun nextEvent(ms: Int): ByteArray
    @JvmStatic external fun stop()
    @JvmStatic external fun sendFrame(id: ByteArray, jpeg: ByteArray): Boolean
}
