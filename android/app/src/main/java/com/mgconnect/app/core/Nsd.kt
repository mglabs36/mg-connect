@file:Suppress("DEPRECATION")

package com.mgconnect.app.core

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.os.Handler
import android.os.Looper
import kotlinx.serialization.json.put
import java.net.Inet4Address

/** mDNS (Bonjour) keşfi. iPhone, Android'i yalnızca bu yoldan bulabilir. */
class Nsd(ctx: Context, private val id: String, private val port: Int) {
    private val type = "_mgconnect._tcp."
    private val m = ctx.getSystemService(NsdManager::class.java)
    private val h = Handler(Looper.getMainLooper())
    private var name = ""
    /** Uygulama ekrandayken yeni cihaz aranır. Arama kapalıyken de bu telefon bulunabilir. */
    var search = true
    private var reg: NsdManager.RegistrationListener? = null
    private var disc: NsdManager.DiscoveryListener? = null
    private val queue = ArrayDeque<NsdServiceInfo>() // eski Android sürümleri aynı anda tek çözümlemeye izin verir
    private var busy = false
    private val ids = HashMap<String, String>()

    fun start(n: String) { name = n; restart() }

    fun restart() {
        if (name.isEmpty()) return
        reg?.let { runCatching { m.unregisterService(it) } }
        disc?.let { runCatching { m.stopServiceDiscovery(it) } }
        reg = null; disc = null
        h.removeCallbacksAndMessages(null)
        queue.clear(); busy = false
        h.postDelayed({ register(); if (search) discover() }, 400)
    }

    private fun register() {
        val s = NsdServiceInfo().apply {
            serviceName = "mgc-" + id.take(16); serviceType = type; port = this@Nsd.port
            setAttribute("id", id); setAttribute("name", name); setAttribute("os", "android")
        }
        val l = object : NsdManager.RegistrationListener {
            override fun onRegistrationFailed(s: NsdServiceInfo, e: Int) {}
            override fun onUnregistrationFailed(s: NsdServiceInfo, e: Int) {}
            override fun onServiceRegistered(s: NsdServiceInfo) {}
            override fun onServiceUnregistered(s: NsdServiceInfo) {}
        }
        runCatching { m.registerService(s, NsdManager.PROTOCOL_DNS_SD, l); reg = l }
    }

    private fun discover() {
        val l = object : NsdManager.DiscoveryListener {
            override fun onStartDiscoveryFailed(t: String, e: Int) { h.postDelayed({ restart() }, 15_000) }
            override fun onStopDiscoveryFailed(t: String, e: Int) {}
            override fun onDiscoveryStarted(t: String) {}
            override fun onDiscoveryStopped(t: String) {}
            override fun onServiceFound(s: NsdServiceInfo) { if (!s.serviceName.startsWith("mgc-" + id.take(16))) h.post { queue.add(s); next() } }
            override fun onServiceLost(s: NsdServiceInfo) { h.post { ids.remove(s.serviceName)?.let { x -> Core.post("peer.lost", true) { put("id", x) } } } }
        }
        runCatching { m.discoverServices(type, NsdManager.PROTOCOL_DNS_SD, l); disc = l }
    }

    private fun next() {
        if (busy) return
        val s = queue.removeFirstOrNull() ?: return
        busy = true
        fun end() { h.post { busy = false; next() } }
        runCatching {
            m.resolveService(s, object : NsdManager.ResolveListener {
                override fun onResolveFailed(s: NsdServiceInfo, e: Int) = end()
                override fun onServiceResolved(r: NsdServiceInfo) {
                    val a = r.attributes.mapValues { it.value?.let { b -> String(b) } ?: "" }
                    val host = r.host
                    if (host is Inet4Address) h.post {
                        ids[r.serviceName] = a["id"] ?: ""
                        Core.post("peer.found", true) { put("id", a["id"] ?: ""); put("name", a["name"] ?: ""); put("os", a["os"] ?: ""); put("host", host.hostAddress); put("port", r.port) }
                    }
                    end()
                }
            })
        }.onFailure { end() }
    }
}
