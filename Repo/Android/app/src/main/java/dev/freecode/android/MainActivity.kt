package dev.freecode.android

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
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

// Mirrors the desktop TUI palette: dark plum surfaces, rust-orange accent,
// quiet borders, terminal-style labels and compact controls.
private val Void = Color(0xFF0E0D14)
private val Surface = Color(0xFF1E1C2A)
private val Card = Color(0xFF262336)
private val Border = Color(0xFF46425C)
private val Accent = Color(0xFFE07A55)
private val AccentSoft = Color(0xFFEBA878)
private val Foreground = Color(0xFFEBE9F2)
private val Muted = Color(0xFF807E8E)
private val Error = Color(0xFFF05F5F)
private val Success = Color(0xFF78D296)

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { FreeCodeMobile() }
    }
}

data class ChatItem(val who: String, val text: String)

@Composable
fun FreeCodeMobile() {
    var model by remember { mutableStateOf("Claude Code") }
    var effort by remember { mutableStateOf("Medium") }
    var project by remember { mutableStateOf("~/project") }
    var server by remember { mutableStateOf("") }
    var showSettings by remember { mutableStateOf(false) }
    var showSessions by remember { mutableStateOf(false) }
    var showModelPicker by remember { mutableStateOf(false) }
    var draft by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var status by remember { mutableStateOf("ready") }
    var messages by remember { mutableStateOf(listOf<ChatItem>()) }
    val scope = rememberCoroutineScope()
    val client = remember { OkHttpClient.Builder().callTimeout(150, TimeUnit.SECONDS).build() }

    MaterialTheme(colorScheme = darkColorScheme(
        primary = Accent, secondary = AccentSoft, background = Void,
        surface = Surface, onBackground = Foreground, onSurface = Foreground
    )) {
        Column(Modifier.fillMaxSize().background(Void).padding(horizontal = 12.dp, vertical = 8.dp)) {
            // Desktop TUI's top status/header row translated to a phone layout.
            Row(Modifier.fillMaxWidth().background(Surface, RoundedCornerShape(12.dp)).padding(horizontal = 13.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("freecode", color = Accent, fontSize = 19.sp, fontWeight = FontWeight.Black, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.width(10.dp))
                Text("│", color = Border)
                Spacer(Modifier.width(9.dp))
                Column(Modifier.weight(1f)) {
                    Text(project, color = Muted, fontSize = 11.sp, maxLines = 1)
                    Text("$model · $effort", color = Foreground, fontSize = 12.sp, fontWeight = FontWeight.Medium)
                }
                IconButton(onClick = { showModelPicker = true }, modifier = Modifier.size(38.dp)) {
                    Icon(Icons.Default.Tune, "Choose model", tint = AccentSoft)
                }
                IconButton(onClick = { showSettings = !showSettings }, modifier = Modifier.size(38.dp)) {
                    Icon(Icons.Default.Settings, "Settings", tint = Muted)
                }
            }

            if (showSettings) {
                TuiPanel("settings", "connection") {
                    Text("OLLAMA ENDPOINT", color = Muted, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
                    BasicTextField(server, { server = it }, modifier = Modifier.fillMaxWidth().background(Void, RoundedCornerShape(8.dp)).padding(10.dp), textStyle = androidx.compose.ui.text.TextStyle(color = Foreground, fontSize = 13.sp, fontFamily = FontFamily.Monospace))
                    Text("Enter a reachable, trusted Ollama-compatible server. Temporary tunnel URLs expire.", color = Muted, fontSize = 11.sp)
                }
            }

            if (showSessions) {
                TuiPanel("sessions", "recent") {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text("current session", color = Foreground, fontSize = 13.sp)
                            Text("active · $project", color = Muted, fontSize = 11.sp)
                        }
                        Text("＋ new", color = AccentSoft, fontSize = 12.sp, modifier = Modifier.clickable { messages = emptyList(); status = "new session" }.padding(8.dp))
                    }
                }
            }

            Spacer(Modifier.height(10.dp))
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("chat", color = Foreground, fontWeight = FontWeight.Bold, fontSize = 13.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.weight(1f))
                val statusColor = if (status == "connected" || status == "ready") Success else if (busy) Accent else Error
                Box(Modifier.size(6.dp).background(statusColor, RoundedCornerShape(50)))
                Spacer(Modifier.width(6.dp))
                Text(status, color = Muted, fontSize = 11.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.width(6.dp))
                Text("⌄", color = Muted, modifier = Modifier.clickable { showSessions = !showSessions }.padding(4.dp))
            }

            LazyColumn(
                Modifier.weight(1f).fillMaxWidth().padding(top = 7.dp, bottom = 8.dp),
                contentPadding = PaddingValues(vertical = 5.dp),
                verticalArrangement = Arrangement.spacedBy(9.dp)
            ) {
                if (messages.isEmpty()) {
                    item {
                        TuiPanel("freecode", "agent shell") {
                            Text("What are we building today?", color = Foreground, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
                            Text("Send a task to start. Your conversation appears here just like the desktop terminal chat.", color = Muted, fontSize = 12.sp, lineHeight = 18.sp)
                            Text("CLAUDE CODE INTERFACE  /  READY", color = AccentSoft, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
                        }
                    }
                }
                itemsIndexed(messages) { _, item ->
                    val isUser = item.who == "You"
                    Column(Modifier.fillMaxWidth(), horizontalAlignment = if (isUser) Alignment.End else Alignment.Start) {
                        Text(if (isUser) "you" else "freecode", color = if (isUser) AccentSoft else Foreground, fontSize = 10.sp, fontWeight = FontWeight.Bold, fontFamily = FontFamily.Monospace, modifier = Modifier.padding(horizontal = 5.dp, vertical = 2.dp))
                        Column(Modifier.fillMaxWidth(if (isUser) 0.92f else 1f).background(if (isUser) Color(0xFF302638) else Surface, RoundedCornerShape(11.dp)).padding(12.dp)) {
                            Text(item.text, color = Foreground, fontSize = 13.sp, lineHeight = 19.sp)
                        }
                    }
                }
                if (busy) item {
                    Text("freecode  ·  working…", color = Accent, fontSize = 11.sp, fontFamily = FontFamily.Monospace, modifier = Modifier.padding(6.dp))
                }
            }

            // Compact command bar and composer echo the desktop [+] / mic / call row.
            Row(Modifier.fillMaxWidth().padding(bottom = 7.dp), horizontalArrangement = Arrangement.spacedBy(7.dp), verticalAlignment = Alignment.CenterVertically) {
                MiniAction("[+]", "Attach") { status = "attachment picker is not implemented yet" }
                MiniAction("MIC", "Voice input") { status = "speech input is not implemented yet" }
                MiniAction("VOICE", "Voice mode") { status = "voice mode is not implemented yet" }
                Spacer(Modifier.weight(1f))
                Text("ctrl+p  commands", color = Muted, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
            }

            Row(Modifier.fillMaxWidth().background(Card, RoundedCornerShape(13.dp)).padding(start = 13.dp, end = 6.dp, top = 7.dp, bottom = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("›", color = Accent, fontSize = 22.sp, fontWeight = FontWeight.Bold, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.width(8.dp))
                Box(Modifier.weight(1f)) {
                    if (draft.isEmpty()) Text("message freecode…", color = Muted, fontSize = 13.sp)
                    BasicTextField(draft, { draft = it }, modifier = Modifier.fillMaxWidth(), textStyle = androidx.compose.ui.text.TextStyle(color = Foreground, fontSize = 14.sp))
                }
                IconButton(
                    enabled = draft.isNotBlank() && !busy,
                    onClick = {
                        val prompt = draft.trim()
                        draft = ""
                        busy = true
                        status = "working"
                        messages = messages + ChatItem("You", prompt)
                        scope.launch(Dispatchers.IO) {
                            try {
                                val body = JSONObject().put("model", "llama3.2:3b").put("stream", false)
                                    .put("messages", org.json.JSONArray().put(JSONObject().put("role", "user").put("content", prompt)))
                                val request = Request.Builder().url(server.trimEnd('/') + "/api/chat")
                                    .post(body.toString().toRequestBody("application/json".toMediaType())).build()
                                client.newCall(request).execute().use { response ->
                                    val raw = response.body?.string().orEmpty()
                                    if (!response.isSuccessful) {\n                                        val detail = if (response.code == 502) "The configured gateway returned 502. Its backend or temporary tunnel is unavailable. Set a live server URL in Settings." else "The server returned HTTP ${response.code}."\n                                        throw IllegalStateException(detail)\n                                    }
                                    val reply = JSONObject(raw).optJSONObject("message")?.optString("content").orEmpty().ifBlank { "No reply content." }
                                    scope.launch { messages = messages + ChatItem("FreeCode", reply); status = "connected"; busy = false }
                                }
                            } catch (error: Exception) {
                                scope.launch { messages = messages + ChatItem("FreeCode", "Connection failed: ${error.message ?: "unknown error"}"); status = "offline"; busy = false }
                            }
                        }
                    },
                    modifier = Modifier.size(42.dp).background(Accent, RoundedCornerShape(10.dp))
                ) { Icon(Icons.Default.ArrowUpward, "Send", tint = Void) }
            }
            Spacer(Modifier.height(7.dp))
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("tab projects  ·  ctrl+p commands", color = Muted, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.weight(1f))
                Text("FREECODE / MOBILE", color = Border, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
            }
        }

        if (showModelPicker) {
            AlertDialog(
                onDismissRequest = { showModelPicker = false },
                containerColor = Card,
                title = { Text("model", color = Foreground, fontFamily = FontFamily.Monospace) },
                text = {
                    Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                        listOf("Claude Code").forEach { choice ->
                            Row(Modifier.fillMaxWidth().clickable { model = choice; showModelPicker = false }.background(if (model == choice) Accent.copy(alpha = 0.18f) else Surface, RoundedCornerShape(8.dp)).padding(11.dp), verticalAlignment = Alignment.CenterVertically) {
                                Text(choice, color = if (model == choice) AccentSoft else Foreground, modifier = Modifier.weight(1f), fontSize = 13.sp)
                                if (model == choice) Icon(Icons.Default.Check, null, tint = Accent)
                            }
                        }
                        Text("EFFORT", color = Muted, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
                        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            listOf("Low", "Medium", "High").forEach { choice ->
                                FilterChip(selected = effort == choice, onClick = { effort = choice }, label = { Text(choice, fontSize = 11.sp) })
                            }
                        }
                    }
                },
                confirmButton = { TextButton(onClick = { showModelPicker = false }) { Text("done", color = Accent) } }
            )
        }
    }
}

@Composable
private fun TuiPanel(title: String, subtitle: String, content: @Composable ColumnScope.() -> Unit) {
    Column(Modifier.fillMaxWidth().padding(top = 9.dp).background(Surface, RoundedCornerShape(11.dp)).padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text("╭─ ", color = Border, fontFamily = FontFamily.Monospace, fontSize = 11.sp)
            Text(title, color = Foreground, fontSize = 12.sp, fontWeight = FontWeight.Bold, fontFamily = FontFamily.Monospace)
            Spacer(Modifier.width(6.dp))
            Text(subtitle, color = Muted, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
            Spacer(Modifier.weight(1f))
            Text("─╮", color = Border, fontFamily = FontFamily.Monospace, fontSize = 11.sp)
        }
        content()
    }
}

@Composable
private fun MiniAction(symbol: String, label: String, onClick: () -> Unit) {
    Row(Modifier.background(Surface, RoundedCornerShape(8.dp)).clickable(onClick = onClick).padding(horizontal = 9.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(symbol, color = AccentSoft, fontSize = 13.sp)
        Spacer(Modifier.width(5.dp))
        Text(label, color = Muted, fontSize = 10.sp)
    }
}
