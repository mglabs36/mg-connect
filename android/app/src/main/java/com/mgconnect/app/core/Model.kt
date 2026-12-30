package com.mgconnect.app.core

import kotlinx.serialization.Serializable

@Serializable data class Self(val id: String = "", val name: String = "", val port: Int = 0, val addrs: List<String>? = null, val version: String = "")
@Serializable data class NotifApp(val name: String = "", val on: Boolean = true)
@Serializable data class Settings(val name: String = "", val notifApps: Map<String, NotifApp>? = null)
@Serializable data class Rules(val auto: Boolean = false, val maxMB: Long = 0, val exts: List<String>? = null)
@Serializable data class Info(val battery: Int? = null, val charging: Boolean = false, val free: Double = 0.0, val total: Double = 0.0, val system: String = "")
@Serializable data class SyncInfo(val last: Long = 0, val pending: Int = 0, val busy: Boolean = false, val err: String = "")
@Serializable data class Device(
    val id: String = "", val name: String = "", val os: String = "", val model: String = "", val paired: Boolean = false, val connected: Boolean = false,
    val addr: String = "", val rtt: Double = 0.0, val caps: List<String> = emptyList(), val perms: Map<String, Boolean> = emptyMap(), val granted: Map<String, Boolean> = emptyMap(),
    val rules: Rules = Rules(), val lastSeen: Long = 0, val pairedAt: Long = 0, val info: Info? = null, val sync: SyncInfo? = null,
) {
    fun can(perm: String) = granted[perm] == true
    fun has(cap: String) = cap in caps
}
@Serializable data class Transfer(
    val id: String = "", val device: String = "", val peer: String = "", val dir: String = "", val kind: String = "", val state: String = "", val err: String = "", val name: String = "",
    val count: Int = 0, val doneCount: Int = 0, val total: Long = 0, val done: Long = 0, val speed: Double = 0.0, val eta: Double = -1.0,
) { val live get() = state in setOf("active", "queued", "waiting", "paused", "offered") }
@Serializable data class HistoryItem(val id: String = "", val name: String = "", val peer: String = "", val dir: String = "", val state: String = "", val err: String = "", val count: Int = 0, val total: Long = 0, val finished: Long = 0)
@Serializable data class Prompt(
    val id: String = "", val kind: String = "", val name: String = "", val os: String = "", val code: String = "", val waiting: Boolean = false, val text: String = "",
    val files: List<String> = emptyList(), val count: Int = 0, val total: Long = 0,
)
@Serializable data class LogEntry(val time: Long = 0, val name: String = "", val kind: String = "", val text: String = "")
@Serializable data class State(
    val self: Self = Self(), val settings: Settings = Settings(), val devices: List<Device> = emptyList(), val transfers: List<Transfer> = emptyList(),
    val history: List<HistoryItem> = emptyList(), val prompts: List<Prompt> = emptyList(), val log: List<LogEntry> = emptyList(),
) {
    val paired get() = devices.filter { it.paired }
    val nearby get() = devices.filter { !it.paired }
}
@Serializable data class Player(val id: String = "", val name: String = "", val title: String = "", val artist: String = "", val playing: Boolean = false)
@Serializable data class Players(val players: List<Player> = emptyList())
@Serializable data class Volume(val level: Double = 0.0, val muted: Boolean = false)
@Serializable data class Command(val id: String = "", val name: String = "", val confirm: Boolean = false)
@Serializable data class Speed(val up: Double = 0.0, val down: Double = 0.0, val rtt: Double = 0.0)
@Serializable data class Qr(val rows: List<String> = emptyList())
