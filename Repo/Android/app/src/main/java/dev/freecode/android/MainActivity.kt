package dev.freecode.android

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.util.concurrent.TimeUnit

private val Ink = Color(0xFF101114)
private val Panel = Color(0xFF1B1A1F)
private val Panel2 = Color(0xFF242329)
private val Red = Color(0xFFE35B63)
private val TextMain = Color(0xFFF3F0F2)
private val TextMuted = Color(0xFFAAA6AF)

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { FreeCodeMobile() }
    }
}

data class ChatItem(val who: String, val text: String)

@Composable
fun FreeCodeMobile() {
    var dashboardOpen by remember { mutableStateOf(false) }
    var sessionsOpen by remember { mutableStateOf(false) }
    var voiceAll by remember { mutableStateOf(false) }
    var micOn by remember { mutableStateOf(false) }
    var server by remember { mutableStateOf("https://tigers-neon-spouse-sunrise.trycloudflare.com") }
    var showSettings by remember { mutableStateOf(false) }
    var draft by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var status by remember { mutableStateOf("Ready") }
    var messages by remember { mutableStateOf(listOf<ChatItem>()) }
    val scope = rememberCoroutineScope()
    val client = remember { OkHttpClient.Builder().callTimeout(90, TimeUnit.SECONDS).build() }

    MaterialTheme(colorScheme = darkColorScheme(primary = Red, background = Ink, surface = Panel)) {
        Column(Modifier.fillMaxSize().background(Ink).padding(12.dp)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("FreeCode", color = TextMain, fontSize = 24.sp, fontWeight = FontWeight.Bold)
                Spacer(Modifier.weight(1f))
                IconButton(onClick = { dashboardOpen = !dashboardOpen }) { Icon(Icons.Default.Dashboard, "Toggle dashboard", tint = if(dashboardOpen) Red else TextMuted) }
                IconButton(onClick = { sessionsOpen = !sessionsOpen }) { Icon(Icons.Default.History, "Toggle sessions", tint = if(sessionsOpen) Red else TextMuted) }
                IconButton(onClick = { showSettings = !showSettings }) { Icon(Icons.Default.Settings, "Settings", tint = TextMuted) }
            }
            if (dashboardOpen) PanelCard("Dashboard", "Connection • Model • Usage") {
                Text(status, color = TextMuted)
                Text("Server: ${server.take(38)}…", color = TextMuted, fontSize = 12.sp)
            }
            if (sessionsOpen) PanelCard("Sessions", "Recent sessions") {
                Text("Current conversation", color = TextMain)
                Text("New session", color = Red, modifier = Modifier.clickable { messages = emptyList() })
            }
            if (showSettings) PanelCard("Server settings", "Set the compatible chat endpoint") {
                BasicTextField(server, { server = it }, textStyle = androidx.compose.ui.text.TextStyle(color = TextMain, fontSize = 14.sp), modifier = Modifier.fillMaxWidth())
                Text("Only send chat text. Remote tool execution is disabled in this Android client.", color = TextMuted, fontSize = 12.sp)
            }
            Spacer(Modifier.height(8.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Chat", color = TextMain, fontWeight = FontWeight.SemiBold)
                Spacer(Modifier.weight(1f))
                Text(status, color = TextMuted, fontSize = 12.sp)
            }
            LazyColumn(Modifier.weight(1f).fillMaxWidth(), contentPadding = PaddingValues(vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                items(messages) { item ->
                    PanelCard(item.who, item.text) {}
                }
                if (messages.isEmpty()) item { PanelCard("Welcome", "Start a conversation with FreeCode. Use dashboard and sessions buttons above to show or hide panels.") {} }
            }
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilledTonalButton(onClick = { voiceAll = !voiceAll }, modifier = Modifier.weight(1f).height(52.dp)) {
                    Icon(Icons.Default.VolumeUp, null); Spacer(Modifier.width(4.dp)); Text(if (voiceAll) "Voice on" else "Voice")
                }
                FilledTonalButton(onClick = { micOn = !micOn }, modifier = Modifier.weight(1f).height(52.dp)) {
                    Icon(if(micOn) Icons.Default.Mic else Icons.Default.MicNone, null); Spacer(Modifier.width(4.dp)); Text(if(micOn) "Mic on" else "Mic")
                }
            }
            Spacer(Modifier.height(8.dp))
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp) ) {
                Box(Modifier.weight(1f).background(Panel2, RoundedCornerShape(18.dp)).padding(horizontal = 14.dp, vertical = 12.dp)) {
                    if (draft.isEmpty()) Text("Message FreeCode…", color = TextMuted)
                    BasicTextField(draft, { draft = it }, modifier = Modifier.fillMaxWidth(), textStyle = androidx.compose.ui.text.TextStyle(color = TextMain, fontSize = 16.sp))
                }
                Button(enabled = draft.isNotBlank() && !busy, onClick = {
                    val userText = draft.trim(); draft = ""; busy = true; status = "Sending…"
                    messages = messages + ChatItem("You", userText)
                    scope.launch(Dispatchers.IO) {
                        try {
                            val body = JSONObject().put("model", "llama3.2:3b").put("stream", false)
                                .put("messages", org.json.JSONArray().put(JSONObject().put("role","user").put("content",userText)))
                            val req = Request.Builder().url(server.trimEnd('/') + "/api/chat")
                                .post(body.toString().toRequestBody("application/json".toMediaType())).build()
                            val response = client.newCall(req).execute()
                            val raw = response.body?.string().orEmpty()
                            if (!response.isSuccessful) throw IllegalStateException("HTTP ${response.code}")
                            val reply = JSONObject(raw).optJSONObject("message")?.optString("content") ?: "No reply content."
                            scope.launch { messages = messages + ChatItem("FreeCode", reply); status = "Connected"; busy = false }
                        } catch (e: Exception) {
                            scope.launch { messages = messages + ChatItem("FreeCode", "Connection failed: ${e.message ?: "unknown error"}"); status = "Offline/error"; busy = false }
                        }
                    }
                }, modifier = Modifier.size(54.dp), shape = RoundedCornerShape(16.dp)) { Icon(Icons.Default.Send, "Send") }
            }
        }
    }
}

@Composable
private fun PanelCard(title: String, subtitle: String, content: @Composable ColumnScope.() -> Unit = {}) {
    Column(Modifier.fillMaxWidth().background(Panel, RoundedCornerShape(18.dp)).padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(title, color = TextMain, fontWeight = FontWeight.SemiBold, fontSize = 16.sp)
        if (subtitle.isNotEmpty()) Text(subtitle, color = TextMuted, fontSize = 13.sp)
        content()
    }
}
