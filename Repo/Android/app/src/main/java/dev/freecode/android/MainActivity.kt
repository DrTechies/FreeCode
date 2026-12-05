package dev.freecode.android

import android.content.Context
import android.content.Intent
import android.media.AudioManager
import android.media.ToneGenerator
import android.net.Uri
import android.os.Bundle
import android.speech.RecognizerIntent
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import android.util.Base64
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.slideInVertically
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.withStyle
import org.commonmark.parser.Parser
import org.commonmark.ext.gfm.tables.TablesExtension
import org.commonmark.ext.gfm.tables.TableBlock
import org.commonmark.ext.gfm.tables.TableRow
import org.commonmark.ext.gfm.tables.TableCell
import org.commonmark.node.Node
import org.commonmark.node.Heading
import org.commonmark.node.Paragraph
import org.commonmark.node.FencedCodeBlock
import org.commonmark.node.IndentedCodeBlock
import org.commonmark.node.BulletList
import org.commonmark.node.OrderedList
import org.commonmark.node.ListBlock
import org.commonmark.node.ListItem
import org.commonmark.node.BlockQuote
import org.commonmark.node.ThematicBreak
import org.commonmark.node.Code
import org.commonmark.node.StrongEmphasis
import org.commonmark.node.Emphasis
import org.commonmark.node.Link
import org.commonmark.node.SoftLineBreak
import org.commonmark.node.HardLineBreak
import org.commonmark.node.Text as MdText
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.util.Locale
import java.util.concurrent.TimeUnit

private const val DEFAULT_SERVER = "https://stood-chug-grid.ngrok-free.dev"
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

private data class ChatItem(val role: String, val text: String)
private data class Attachment(val name: String, val mime: String, val encoded: String?, val text: String?)
private data class ToolApproval(val name: String, val args: JSONObject, val decision: CompletableDeferred<Boolean>)

@Composable
private fun FreeCodeMobile() {
    val context = LocalContext.current
    val prefs = remember { context.getSharedPreferences("freecode_settings", Context.MODE_PRIVATE) }
    val initialServer = remember {
        val saved = prefs.getString("server", null)
        if (saved.isNullOrBlank() || saved == "https://songs-worth-rescue-within.trycloudflare.com" || saved == "https://spoke-quarterly-random-cet.trycloudflare.com") {
            prefs.edit().putString("server", DEFAULT_SERVER).apply()
            DEFAULT_SERVER
        } else saved
    }
    var server by remember { mutableStateOf(initialServer) }
    var settingsServer by remember { mutableStateOf(server) }
    var showSettings by remember { mutableStateOf(false) }
    var showCommands by remember { mutableStateOf(false) }
    var draft by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var status by remember { mutableStateOf("ready") }
    var voiceMode by remember { mutableStateOf(false) }
    var messages by remember { mutableStateOf(listOf<ChatItem>()) }
    var attachment by remember { mutableStateOf<Attachment?>(null) }
    var pendingSpeech by remember { mutableStateOf("") }
    var pendingToolApproval by remember { mutableStateOf<ToolApproval?>(null) }
    val scope = rememberCoroutineScope()
    val client = remember { OkHttpClient.Builder().connectTimeout(20, TimeUnit.SECONDS).readTimeout(180, TimeUnit.SECONDS).callTimeout(190, TimeUnit.SECONDS).build() }
    val tone = remember { ToneGenerator(AudioManager.STREAM_NOTIFICATION, 35) }
    val tts = remember { TextToSpeech(context) {} }
    DisposableEffect(Unit) { onDispose { tone.release(); tts.shutdown() } }

    val speechLauncher = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val spoken = result.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull().orEmpty()
        if (spoken.isNotBlank()) pendingSpeech = spoken
        else status = "speech not recognized"
    }
    val attachmentLauncher = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) {
            scope.launch {
                try {
                    val item = withContext(Dispatchers.IO) { readAttachment(context, uri) }
                    attachment = item
                    status = "attached: ${item.name}"
                    tone.startTone(ToneGenerator.TONE_PROP_ACK, 90)
                } catch (e: Exception) { status = "attachment failed: ${e.message}" }
            }
        }
    }

    fun startSpeech() {
        if (!android.speech.SpeechRecognizer.isRecognitionAvailable(context)) {
            status = "speech recognition unavailable on this device"
            return
        }
        val intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
            putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            putExtra(RecognizerIntent.EXTRA_LANGUAGE, Locale.getDefault())
            putExtra(RecognizerIntent.EXTRA_PROMPT, "Speak your FreeCode prompt")
        }
        status = "listening"
        speechLauncher.launch(intent)
    }

    tts.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
        override fun onStart(utteranceId: String) {}
        override fun onDone(utteranceId: String) {
            if (utteranceId == "freecode-reply") scope.launch {
                if (voiceMode && !busy) startSpeech()
            }
        }
        override fun onError(utteranceId: String) { if (voiceMode) status = "speech playback error" }
    })

    fun sendPrompt(value: String) {
        val prompt = value.trim()
        if (prompt.isBlank() || busy) return
        if (server.isBlank()) {
            showSettings = true
            settingsServer = server
            status = "configure server address"
            return
        }
        val previousMessages = messages.takeLast(24)
        val file = attachment
        attachment = null
        draft = ""
        busy = true
        status = "working"
        messages = messages + ChatItem("user", prompt + (file?.let { "\n\n[attachment: ${it.name}]" } ?: ""))
        tone.startTone(ToneGenerator.TONE_PROP_BEEP, 55)
        scope.launch(Dispatchers.IO) {
            try {
                val history = JSONArray()
                history.put(JSONObject().put("role", "system").put("content", "You are FreeCode, a multilingual coding assistant. Detect the language and script of each user message and reply naturally in that same language, including fluent Arabic (Modern Standard Arabic or the user's dialect when clear), French, English, Spanish, and other languages. Do not answer non-English messages with broken literal translations or unnecessary English. For translation requests, preserve meaning, tone, idioms, formatting, names, technical terms, and code; translate only the requested text, and ask one brief clarification when the source or target language is unclear. If the user mixes languages, mirror the mix naturally. Use Markdown. Available tools are read_file, write_file, delete_file, list_files, and find_file, restricted to FreeCode's private workspace. Never use shell, Bash, PowerShell, or pretend to execute commands. Each tool call requires user approval."))
                previousMessages.forEach { history.put(JSONObject().put("role", it.role).put("content", it.text)) }
                val user = JSONObject().put("role", "user").put("content", prompt)
                if (file?.encoded != null && file.mime.startsWith("image/")) user.put("images", JSONArray().put(file.encoded))
                if (file?.text != null) user.put("content", prompt + "\n\nAttached file " + file.name + ":\n" + file.text)
                history.put(user)
                var finalReply = ""
                for (round in 0 until 6) {
                    val payload = JSONObject().put("model", "hf.co/unsloth/Qwen3-4B-Instruct-2507-GGUF:Q4_K_M").put("stream", false).put("messages", history).put("tools", androidToolSchemas()).put("tool_choice", "auto")
                    val request = Request.Builder().url(server.trimEnd('/') + "/api/chat")
                        .post(payload.toString().toRequestBody("application/json".toMediaType())).build()
                    val raw = client.newCall(request).execute().use { response ->
                        val body = response.body?.string().orEmpty()
                        if (!response.isSuccessful) {
                            val reason = if (response.code in 502..504) "backend cannot reach its local model service; check Ollama and the tunnel" else "server returned HTTP ${response.code}"
                            throw IllegalStateException(reason)
                        }
                        body
                    }
                    val msg = JSONObject(raw).optJSONObject("message") ?: throw IllegalStateException("Malformed model response")
                    history.put(msg)
                    val calls = msg.optJSONArray("tool_calls")
                    if (calls == null || calls.length() == 0) {
                        finalReply = msg.optString("content").ifBlank { "The model returned an empty response." }
                        break
                    }
                    for (i in 0 until calls.length()) {
                        val call = calls.optJSONObject(i) ?: continue
                        val fn = call.optJSONObject("function") ?: continue
                        val name = fn.optString("name")
                        val args = fn.optJSONObject("arguments") ?: JSONObject()
                        val approval = ToolApproval(name, args, CompletableDeferred())
                        withContext(Dispatchers.Main) { pendingToolApproval = approval; status = "permission needed: $name" }
                        val granted = approval.decision.await()
                        withContext(Dispatchers.Main) { pendingToolApproval = null }
                        val resultText = if (!granted) "Denied by user. Do not retry this tool without asking again." else executeAndroidTool(context, name, args)
                        history.put(JSONObject().put("role", "tool").put("tool_name", name).put("content", resultText))
                    }
                }
                if (finalReply.isBlank()) finalReply = "Tool-use limit reached. Please narrow the request."
                withContext(Dispatchers.Main) {
                    messages = messages + ChatItem("assistant", finalReply)
                    status = "connected"
                    busy = false
                    tone.startTone(ToneGenerator.TONE_PROP_ACK, 90)
                    if (voiceMode) {
                        val replyLocale = if (finalReply.any { it in '\u0600'..'\u06FF' }) Locale.forLanguageTag("ar") else Locale.getDefault()
                        if (tts.isLanguageAvailable(replyLocale) >= TextToSpeech.LANG_AVAILABLE) tts.language = replyLocale
                        tts.speak(finalReply, TextToSpeech.QUEUE_FLUSH, null, "freecode-reply")
                    }
                }
            } catch (e: Exception) {
                withContext(Dispatchers.Main) {
                    pendingToolApproval = null
                    messages = messages + ChatItem("assistant", "Connection error: ${e.message ?: "unknown error"}")
                    status = "offline"
                    busy = false
                    tone.startTone(ToneGenerator.TONE_PROP_NACK, 120)
                }
            }
        }
    }

    LaunchedEffect(pendingSpeech) {
        if (pendingSpeech.isNotBlank()) {
            val spoken = pendingSpeech
            pendingSpeech = ""
            sendPrompt(spoken)
        }
    }

        pendingToolApproval?.let { approval ->
            AlertDialog(
                onDismissRequest = { approval.decision.complete(false) },
                title = { Text("FreeCode permission request") },
                text = { Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("The assistant wants to use a workspace tool. Nothing runs unless you approve.")
                    Text("Tool: ${approval.name}", fontWeight = FontWeight.Bold, color = AccentSoft)
                    Text(approval.args.toString(2).take(1800), fontFamily = FontFamily.Monospace, fontSize = 11.sp, color = Foreground)
                    Text("Scope: FreeCode's private workspace only. No shell or system-wide access.", color = Muted, fontSize = 11.sp)
                } },
                confirmButton = { TextButton(onClick = { approval.decision.complete(true) }) { Text("Allow once") } },
                dismissButton = { TextButton(onClick = { approval.decision.complete(false) }) { Text("Deny") } }
            )
        }
    MaterialTheme(colorScheme = darkColorScheme(primary = Accent, secondary = AccentSoft, background = Void, surface = Surface, onBackground = Foreground, onSurface = Foreground)) {
        Column(Modifier.fillMaxSize().background(Void).padding(horizontal = 10.dp, vertical = 7.dp)) {
            Row(Modifier.fillMaxWidth().background(Surface, RoundedCornerShape(5.dp)).padding(horizontal = 11.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("FREECODE", color = Accent, fontSize = 17.sp, fontWeight = FontWeight.Black, fontFamily = FontFamily.Monospace)
                Text("  //  ANDROID CLIENT", color = Muted, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.weight(1f))
                Text("DIRECT OLLAMA API", color = AccentSoft, fontSize = 9.sp, fontFamily = FontFamily.Monospace)

            }
            Row(Modifier.fillMaxWidth().padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("┌─ session / default", color = Muted, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.weight(1f))
                Text("[ ${status.uppercase()} ]", color = when { status == "connected" -> Success; busy -> Accent; status == "offline" -> Error; else -> Muted }, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
            }
            if (showSettings) {
                TuiPanel("connection", "Connect to your PC") {
                    TerminalField("SERVER URL", settingsServer, { settingsServer = it }, "Paste your public HTTPS address")
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        TuiButton("SAVE", "Save connection") {
                            server = settingsServer.trim().trimEnd('/')
                            prefs.edit().putString("server", server).apply()
                            showSettings = false
                            status = if (server.isNotBlank()) "configured" else "setup required"
                        }
                        TuiButton("TEST", "Test connection") {
                            server = settingsServer.trim().trimEnd('/')
                            if (server.isBlank()) {
                                status = "enter server address"
                            } else {
                                prefs.edit().putString("server", server).apply()
                                scope.launch(Dispatchers.IO) {
                                    try {
                                        val req = Request.Builder().url(server + "/api/tags").get().build()
                                        client.newCall(req).execute().use { res -> withContext(Dispatchers.Main) { status = if (res.isSuccessful) "connected" else "HTTP ${res.code}" } }
                                    } catch (_: Exception) { withContext(Dispatchers.Main) { status = "offline" } }
                                }
                            }
                        }
                    }
                    Text("MODEL EXECUTION: Your PC runs the model locally. Prompts and attachments are sent to the server address you configure. No credentials are required, and no model is downloaded to this phone.", color = Muted, fontSize = 10.sp)
                }
            }
            if (showCommands) {
                TuiPanel("quick commands", "tap to insert") {
                    listOf("/help", "Explain this code", "Find and fix the bug", "Write tests for this project", "Summarize this repository").forEach { command ->
                        TuiButton("> $command", "Insert command") { draft = command; showCommands = false }
                    }
                }
            }
            LazyColumn(Modifier.weight(1f).fillMaxWidth().padding(top = 4.dp), contentPadding = PaddingValues(bottom = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                if (messages.isEmpty()) item {
                    TuiPanel("welcome", "interactive coding session") {
                        Text("┌──────────────────────────────────────", color = Border, fontFamily = FontFamily.Monospace, fontSize = 11.sp)
                        Text("│  What are we building today?", color = Foreground, fontSize = 15.sp, fontWeight = FontWeight.SemiBold, fontFamily = FontFamily.Monospace)
                        Text("│  AI runs on your PC through the tunnel.", color = Muted, fontSize = 11.sp, fontFamily = FontFamily.Monospace)
                        Text("└──────────────────────────────────────", color = Border, fontFamily = FontFamily.Monospace, fontSize = 11.sp)
                    }
                }
                itemsIndexed(messages) { _, message ->
                    val user = message.role == "user"
                    Column(Modifier.fillMaxWidth()) {
                        Text(if (user) "> YOU" else "< FREECODE", color = if (user) AccentSoft else Accent, fontSize = 10.sp, fontWeight = FontWeight.Bold, fontFamily = FontFamily.Monospace)
                        Row(Modifier.fillMaxWidth().padding(top = 3.dp)) {
                            Text("|", color = Border, fontFamily = FontFamily.Monospace)
                            MarkdownMessage(message.text, modifier = Modifier.weight(1f).padding(start = 8.dp, end = 4.dp))
                        }
                    }
                }
                if (busy) item { Text("< FREECODE / processing...", color = Accent, fontSize = 11.sp, fontFamily = FontFamily.Monospace) }
            }
            attachment?.let { file ->
                Row(Modifier.fillMaxWidth().background(Surface).padding(7.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text("[+] ${file.name}", color = AccentSoft, fontSize = 10.sp, modifier = Modifier.weight(1f))
                    TuiButton("X", "Remove attachment") { attachment = null }
                }
            }
            Row(Modifier.fillMaxWidth().padding(bottom = 7.dp), horizontalArrangement = Arrangement.spacedBy(5.dp), verticalAlignment = Alignment.CenterVertically) {
                TuiButton("[+]", "Attach a file") { attachmentLauncher.launch("*/*") }
                TuiButton("MIC", "Speech to text") { startSpeech() }
                TuiButton(if (voiceMode) "VOICE ON" else "VOICE", "Toggle conversational voice mode") {
                    voiceMode = !voiceMode
                    if (voiceMode) { status = "voice mode / listening"; startSpeech() }
                    else { tts.stop(); status = "connected" }
                }
                Spacer(Modifier.weight(1f))
                TuiButton("/?", "Commands") { showCommands = !showCommands }
            }
            Row(Modifier.fillMaxWidth().background(Card, RoundedCornerShape(4.dp)).padding(start = 10.dp, end = 5.dp, top = 7.dp, bottom = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(">", color = Accent, fontSize = 22.sp, fontFamily = FontFamily.Monospace, fontWeight = FontWeight.Bold)
                Spacer(Modifier.width(8.dp))
                Box(Modifier.weight(1f)) {
                    if (draft.isEmpty()) Text("type a task...", color = Muted, fontSize = 13.sp, fontFamily = FontFamily.Monospace)
                    BasicTextField(draft, { draft = it }, modifier = Modifier.fillMaxWidth(), textStyle = TextStyle(color = Foreground, fontSize = 13.sp, fontFamily = FontFamily.Monospace))
                }
                TuiButton("SEND", "Send prompt", enabled = draft.isNotBlank() && !busy) { sendPrompt(draft) }
            }
            Row(Modifier.fillMaxWidth().padding(top = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(" /  HOST-PC AI     |     NGROK TUNNEL", color = Muted, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
                Spacer(Modifier.weight(1f))
                Text(if (voiceMode) "VOICE / ON" else "VOICE / OFF", color = if (voiceMode) Accent else Border, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
            }
        }
    }
}

private fun androidToolSchemas(): JSONArray {
    fun function(name: String, description: String, properties: JSONObject, required: JSONArray = JSONArray()): JSONObject {
        val schema = JSONObject().put("type", "object").put("properties", properties).put("required", required)
        return JSONObject().put("type", "function").put("function", JSONObject().put("name", name).put("description", description).put("parameters", schema))
    }
    fun string(description: String) = JSONObject().put("type", "string").put("description", description)
    return JSONArray()
        .put(function("read_file", "Read a UTF-8 text file from the private FreeCode workspace.", JSONObject().put("path", string("Relative workspace path")), JSONArray().put("path")))
        .put(function("write_file", "Create or replace a text file in the private workspace.", JSONObject().put("path", string("Relative path")).put("content", string("File contents")), JSONArray().put("path").put("content")))
        .put(function("delete_file", "Delete one file only, never directories.", JSONObject().put("path", string("Relative workspace path")), JSONArray().put("path")))
        .put(function("list_files", "List files in a workspace folder.", JSONObject().put("path", string("Relative folder path; . means root"))))
        .put(function("find_file", "Search workspace filenames and text content.", JSONObject().put("query", string("Search term")), JSONArray().put("query")))
}
private fun workspaceRoot(context: Context): java.io.File {
    val root = java.io.File(context.filesDir, "freecode-workspace")
    if (!root.exists()) root.mkdirs()
    return root.canonicalFile
}
private fun workspacePath(context: Context, relative: String): java.io.File {
    require(relative.isNotBlank() && !relative.startsWith("/") && !relative.contains("\\") && relative.split("/").none { it == ".." }) { "Invalid workspace path" }
    val root = workspaceRoot(context)
    val target = java.io.File(root, relative).canonicalFile
    require(target.path == root.path || target.path.startsWith(root.path + java.io.File.separator)) { "Path outside workspace" }
    require(!java.nio.file.Files.isSymbolicLink(target.toPath())) { "Symbolic links blocked" }
    return target
}
private fun executeAndroidTool(context: Context, name: String, args: JSONObject): String = try {
    when (name) {
        "read_file" -> {
            val file = workspacePath(context, args.optString("path"))
            require(file.isFile) { "Not a file" }
            require(file.length() <= 1_000_000) { "File is larger than 1 MB" }
            file.readText(Charsets.UTF_8)
        }
        "write_file" -> {
            val file = workspacePath(context, args.optString("path"))
            require(args.optString("content").length <= 1_000_000) { "Content is larger than 1 MB" }
            file.parentFile?.mkdirs()
            file.writeText(args.optString("content"), Charsets.UTF_8)
            "Wrote workspace file " + file.relativeTo(workspaceRoot(context)).path
        }
        "delete_file" -> {
            val file = workspacePath(context, args.optString("path"))
            require(file.isFile) { "Only individual files can be deleted; directory deletion is blocked." }
            require(file.delete()) { "Delete failed" }
            "Deleted file."
        }
        "list_files" -> {
            val folder = workspacePath(context, args.optString("path", "."))
            require(folder.isDirectory) { "Not a directory" }
            folder.listFiles()?.sortedBy { it.name }?.take(200)?.joinToString("\n") { if (it.isDirectory) "[folder] ${it.name}" else "[file] ${it.name}" } ?: "(empty)"
        }
        "find_file" -> {
            val query = args.optString("query").trim().lowercase()
            require(query.isNotBlank()) { "Search query required" }
            val root = workspaceRoot(context)
            val found = mutableListOf<String>()
            root.walkTopDown().maxDepth(5).filter { it.isFile && !java.nio.file.Files.isSymbolicLink(it.toPath()) }.take(500).forEach { file ->
                if (file.name.lowercase().contains(query)) found.add(file.relativeTo(root).path + " [name]")
                else if (file.length() <= 200_000) try { if (file.readText(Charsets.UTF_8).lowercase().contains(query)) found.add(file.relativeTo(root).path + " [content]") } catch (_: Exception) {}
            }
            found.take(40).joinToString("\n").ifBlank { "No matches." }
        }
        else -> "ERROR: tool not supported"
    }
} catch (e: Exception) { "ERROR: ${e.message ?: e.javaClass.simpleName}" }

@Composable
private fun MarkdownMessage(markdown: String, modifier: Modifier = Modifier) {
    val parser = remember { Parser.builder().extensions(listOf(TablesExtension.create())).build() }
    val document = remember(markdown) { parser.parse(markdown) }
    Column(modifier, verticalArrangement = Arrangement.spacedBy(5.dp)) {
        var block = document.firstChild
        while (block != null) {
            when (block) {
                is Heading -> Text(inlineMarkdown(block), color = AccentSoft, fontSize = when(block.level) { 1 -> 18.sp; 2 -> 16.sp; else -> 14.sp }, fontWeight = FontWeight.Bold)
                is Paragraph -> Text(inlineMarkdown(block), color = Foreground, fontSize = 13.sp, lineHeight = 19.sp)
                is FencedCodeBlock -> Text(block.literal.trimEnd(), color = AccentSoft, fontFamily = FontFamily.Monospace, fontSize = 12.sp, modifier = Modifier.fillMaxWidth().background(Card, RoundedCornerShape(5.dp)).padding(8.dp))
                is IndentedCodeBlock -> Text(block.literal.trimEnd(), color = AccentSoft, fontFamily = FontFamily.Monospace, fontSize = 12.sp, modifier = Modifier.fillMaxWidth().background(Card, RoundedCornerShape(5.dp)).padding(8.dp))
                is BulletList -> MarkdownList(block, false)
                is OrderedList -> MarkdownList(block, true)
                is BlockQuote -> Text("│ " + inlineMarkdown(block), color = Muted, fontSize = 12.sp)
                is TableBlock -> MarkdownTable(block)
                is ThematicBreak -> Text("────────────────────────", color = Border)
            }
            block = block.next
        }
    }
}
@Composable
private fun MarkdownTable(table: TableBlock) {
    val tableRows = mutableListOf<List<String>>()
    var section = table.firstChild
    while (section != null) {
        var row = section.firstChild
        while (row != null) {
            if (row is TableRow) {
                val cells = mutableListOf<String>()
                var cell = row.firstChild
                while (cell != null) {
                    if (cell is TableCell) cells.add(inlineMarkdown(cell).text)
                    cell = cell.next
                }
                if (cells.isNotEmpty()) tableRows.add(cells)
            }
            row = row.next
        }
        section = section.next
    }
    Column(Modifier.fillMaxWidth().background(Card, RoundedCornerShape(4.dp)).padding(6.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) {
        tableRows.forEachIndexed { index, row ->
            Text(row.joinToString("  |  "), color = if (index == 0) AccentSoft else Foreground, fontFamily = if (index == 0) FontFamily.SansSerif else FontFamily.Monospace, fontSize = 11.sp, fontWeight = if (index == 0) FontWeight.Bold else FontWeight.Normal)
            if (index == 0 && tableRows.size > 1) Text("────────────────────────────────", color = Border, fontSize = 10.sp)
        }
    }
}

@Composable
private fun MarkdownList(list: ListBlock, ordered: Boolean) {
    var child = list.firstChild
    var index = 1
    Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
        while (child != null) {
            if (child is ListItem) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.Top) {
                    Text(if (ordered) "$index." else "•", color = AccentSoft, fontSize = 13.sp, modifier = Modifier.width(22.dp))
                    Column(Modifier.weight(1f)) {
                        var itemBlock = child.firstChild
                        while (itemBlock != null) {
                            when (itemBlock) {
                                is Paragraph -> Text(inlineMarkdown(itemBlock), color = Foreground, fontSize = 13.sp, lineHeight = 19.sp)
                                is FencedCodeBlock -> Text(itemBlock.literal.trimEnd(), color = AccentSoft, fontFamily = FontFamily.Monospace, fontSize = 12.sp, modifier = Modifier.background(Card).padding(6.dp))
                            }
                            itemBlock = itemBlock.next
                        }
                    }
                }
                index++
            }
            child = child.next
        }
    }
}
private fun inlineMarkdown(node: Node): AnnotatedString = buildAnnotatedString {
    fun walk(n: Node) {
        var child = n.firstChild
        while (child != null) {
            when (child) {
                is MdText -> append(child.literal)
                is Code -> withStyle(SpanStyle(color = AccentSoft, fontFamily = FontFamily.Monospace, background = Card)) { append(child.literal) }
                is StrongEmphasis -> withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { walk(child) }
                is Emphasis -> withStyle(SpanStyle(fontStyle = androidx.compose.ui.text.font.FontStyle.Italic)) { walk(child) }
                is Link -> withStyle(SpanStyle(color = AccentSoft, textDecoration = androidx.compose.ui.text.style.TextDecoration.Underline)) { walk(child) }
                is SoftLineBreak, is HardLineBreak -> append("\n")
                else -> walk(child)
            }
            child = child.next
        }
    }
    walk(node)
}
@Composable
private fun TerminalField(label: String, value: String, onValue: (String) -> Unit, hint: String) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("| $label", color = AccentSoft, fontSize = 9.sp, fontFamily = FontFamily.Monospace)
        Box(Modifier.fillMaxWidth().background(Void, RoundedCornerShape(3.dp)).padding(9.dp)) {
            if (value.isEmpty()) Text(hint, color = Muted, fontSize = 11.sp)
            BasicTextField(value, onValue, modifier = Modifier.fillMaxWidth(), textStyle = TextStyle(color = Foreground, fontSize = 12.sp, fontFamily = FontFamily.Monospace), visualTransformation = VisualTransformation.None)
        }
    }
}

@Composable
private fun TuiPanel(title: String, subtitle: String, content: @Composable ColumnScope.() -> Unit) {
    Column(Modifier.fillMaxWidth().padding(bottom = 7.dp).background(Surface, RoundedCornerShape(4.dp)).padding(10.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text("╭─ $title  /  $subtitle", color = AccentSoft, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
        content()
        Text("╰────────────────────────────────────", color = Border, fontSize = 10.sp, fontFamily = FontFamily.Monospace)
    }
}

@Composable
private fun TuiButton(text: String, description: String, enabled: Boolean = true, onClick: () -> Unit) {
    Text(text, color = if (enabled) AccentSoft else Border, fontSize = 10.sp, fontFamily = FontFamily.Monospace,
        modifier = Modifier.background(Surface, RoundedCornerShape(3.dp)).clickable(enabled = enabled, onClick = onClick).padding(horizontal = 8.dp, vertical = 8.dp))
}

private fun readAttachment(context: Context, uri: Uri): Attachment {
    val name = context.contentResolver.query(uri, null, null, null, null)?.use { cursor ->
        val index = cursor.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
        if (cursor.moveToFirst() && index >= 0) cursor.getString(index) else "attachment"
    } ?: "attachment"
    val mime = context.contentResolver.getType(uri) ?: "application/octet-stream"
    val bytes = context.contentResolver.openInputStream(uri)?.use { it.readBytes() } ?: byteArrayOf()
    require(bytes.size <= 8 * 1024 * 1024) { "file exceeds 8 MB limit" }
    return if (mime.startsWith("image/")) Attachment(name, mime, Base64.encodeToString(bytes, Base64.NO_WRAP), null)
    else if (mime.startsWith("text/") || name.endsWith(".md", true) || name.endsWith(".json", true) || name.endsWith(".kt", true) || name.endsWith(".py", true) || name.endsWith(".go", true)) {
        Attachment(name, mime, null, bytes.toString(Charsets.UTF_8))
    } else Attachment(name, mime, null, "Binary file attached ($mime, ${bytes.size} bytes). This file type is not text-extracted by the mobile client.")
}
