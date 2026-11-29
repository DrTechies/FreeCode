package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultAgentModel = "qwen2.5:0.5b"

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaChatResponse struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Error string `json:"error"`
}

func ollamaEndpoint() string {
	base := strings.TrimSpace(os.Getenv("FREECODE_OLLAMA_URL"))
	if base == "" { base = strings.TrimSpace(os.Getenv("FREECODE_REMOTE_URL")) }
	if base == "" { base = "http://127.0.0.1:11434" }
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/api") {
		return base + "/chat"
	}
	return base + "/api/chat"
}

func agentSystemPrompt(a *app) string {
	var b strings.Builder
	b.WriteString("You are FreeCode, a helpful coding assistant inside a terminal UI. ")
	b.WriteString("Be concise, practical, and honest. You can discuss and write code in your reply, ")
	b.WriteString("but you cannot execute commands, read or write project files, or call tools in this build. ")
	b.WriteString("Never claim that you ran a command, inspected a file, or changed the user's project. ")
	b.WriteString("The active project directory is: ")
	b.WriteString(a.cwd)
	b.WriteString("\nThe selected UI model is Sonnet 5; its local Ollama backend is qwen2.5:0.5b.\n")
	// Load the repository's prompt documents as additional context, in a
	// stable order. The host restrictions above intentionally take precedence.
	for _, name := range []string{"system.xml", "training.xml", "examples.xml", "tooling.xml"} {
		if p := strings.TrimSpace(loadedPrompts[name]); p != "" {
			b.WriteString("\n--- ")
			b.WriteString(name)
			b.WriteString(" ---\n")
			b.WriteString(p)
			b.WriteString("\n")
		}
	}
	b.WriteString("\nIMPORTANT HOST LIMIT: tools are not executable in this build. Treat tool specs as documentation only.")
	return b.String()
}

// runAgent sends the conversation to the local Ollama-compatible chat API.
// The agent currently returns conversational answers only; the JSON tool
// specifications are loaded for display but are not executed.
func (a *app) runAgent() {
	logTool("agent.contact", "POST "+ollamaEndpoint(), "started")
	history := []ollamaMessage{{Role: "system", Content: agentSystemPrompt(a)}}
	start := 0
	if len(a.msgs) > 24 {
		start = len(a.msgs) - 24
	}
	for _, m := range a.msgs[start:] {
		switch m.kind {
		case mkUser:
			history = append(history, ollamaMessage{Role: "user", Content: m.text})
		case mkAI:
			history = append(history, ollamaMessage{Role: "assistant", Content: m.text})
		}
	}
	if len(history) == 1 {
		a.msgs = append(a.msgs, chatMsg{kind: mkErr, text: "nothing to send"})
		return
	}

	model := strings.TrimSpace(os.Getenv("FREECODE_OLLAMA_MODEL"))
	if model == "" { model = remoteDefaultModel }
	if model == "" {
		model = defaultAgentModel
	}
	payload, err := json.Marshal(ollamaChatRequest{Model: model, Messages: history, Stream: false})
	if err != nil {
		a.agentError("could not encode request: " + err.Error())
		return
	}

	client := &http.Client{Timeout: 150 * time.Second}
	req, err := http.NewRequest(http.MethodPost, ollamaEndpoint(), bytes.NewReader(payload))
	if err != nil {
		a.agentError("could not create Ollama request: " + err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		a.agentError(fmt.Sprintf("Ollama connection failed: %v. Start Ollama or set FREECODE_OLLAMA_URL.", err))
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		a.agentError("could not read Ollama response: " + err.Error())
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := strings.TrimSpace(string(body))
		if len(detail) > 240 {
			detail = detail[:240]
		}
		a.agentError(fmt.Sprintf("Ollama returned HTTP %d: %s", resp.StatusCode, detail))
		return
	}
	var result ollamaChatResponse
	if err := json.Unmarshal(body, &result); err != nil {
		a.agentError("invalid Ollama response: " + err.Error())
		return
	}
	if result.Error != "" {
		a.agentError("Ollama: " + result.Error)
		return
	}
	answer := strings.TrimSpace(result.Message.Content)
	if answer == "" {
		a.agentError("Ollama returned an empty response")
		return
	}
	a.msgs = append(a.msgs, chatMsg{kind: mkAI, text: answer, ts: time.Now()})
	logTool("agent.contact", "model="+model, "completed")
	a.touchSession()
}

func (a *app) agentError(message string) {
	a.msgs = append(a.msgs, chatMsg{kind: mkErr, text: message, ts: time.Now()})
	logTool("agent.contact", message, "failed")
	a.touchSession()
}
