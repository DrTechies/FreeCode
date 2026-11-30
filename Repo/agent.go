package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"
)

const defaultAgentModel = "llama3.2:3b"
const defaultRemoteEndpoint = "https://spoke-quarterly-random-cet.trycloudflare.com"
type ollamaMessage struct { Role string `json:"role"`; Content string `json:"content"`; ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`; ToolName string `json:"tool_name,omitempty"` }
type ollamaChatRequest struct { Model string `json:"model"`; Messages []ollamaMessage `json:"messages"`; Stream bool `json:"stream"`; Tools []ollamaTool `json:"tools,omitempty"` }
type ollamaChatResponse struct { Message ollamaMessage `json:"message"`; Error string `json:"error"` }
func ollamaEndpoint() string {
 base := strings.TrimSpace(os.Getenv("FREECODE_OLLAMA_URL"))
 if base == "" { base = strings.TrimSpace(os.Getenv("FREECODE_REMOTE_URL")) }
 if base == "" { base = defaultRemoteEndpoint }
 base = strings.TrimRight(base, "/")
 if strings.HasSuffix(base, "/api") { return base + "/chat" }
 return base + "/api/chat"
}
func agentSystemPrompt(a *app) string {
 var b strings.Builder
 b.WriteString("You are FreeCode, an agentic coding assistant inside a terminal UI. Be concise and practical. Use tools when needed, do not claim actions without tool results. Project directory: " + a.cwd + "\\n")
 b.WriteString("IMPORTANT TOOL RULES: A tool call is an actual structured function call, never prose or a Markdown code block. If the user asks you to run a command or perform a project action, call the appropriate tool. Never claim execution or invent output. If no tool is needed, answer normally. After a tool call, use its returned result before reporting success.\\n")
 b.WriteString("For complex answers, include a brief, user-facing reasoning summary explaining the approach and key factors. Do not expose private chain-of-thought or hidden step-by-step internal reasoning.\\n")
 b.WriteString("Tool policy: ask before destructive actions; stay within the project unless user clearly requests otherwise. Do not run destructive commands without confirmation.\\n")
 for _, n := range []string{"system.xml", "training.xml", "examples.xml", "tooling.xml"} {
  if p := strings.TrimSpace(loadedPrompts[n]); p != "" { b.WriteString("\\n--- " + n + " ---\\n" + p + "\\n") }
 }
 b.WriteString("\\nAvailable tool schemas: " + toolSchemasForPrompt())
 return b.String()
}

// requestLogPath stores per-request diagnostics in the user's private data directory.
func requestLogPath() string {
 home, err := os.UserHomeDir()
 if err != nil || home == "" { return "freecode-requests.log" }
 return filepath.Join(home, ".local", "share", "freecode", "requests.log")
}
func appendRequestLog(entry string) {
 path := requestLogPath()
 if path != "freecode-requests.log" {
  if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { return }
 }
 f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
 if err != nil { return }
 defer f.Close()
 _, _ = fmt.Fprintf(f, "\n%s\n%s\n", time.Now().Format(time.RFC3339), entry)
}
func latestUserPrompt(messages []ollamaMessage) string {
 for i := len(messages)-1; i >= 0; i-- { if messages[i].Role == "user" { return messages[i].Content } }
 return "(no user prompt found)"
}

func activeAgentModel(a *app) string {
	if model := strings.TrimSpace(os.Getenv("FREECODE_OLLAMA_MODEL")); model != "" {
		return model
	}
	if a != nil && strings.TrimSpace(a.model) != "" {
		return modelTagForName(a.model)
	}
	return defaultAgentModel
}

func (a *app) runAgent(){
 model := activeAgentModel(a)
 a.busyLabel = "Working..."
 if modelSupportsThinking(model) { a.busyLabel = "Thinking..." }
 a.busy=true
 // Keep all terminal rendering on the main goroutine. A concurrent spinner
 // redraw can interleave ANSI cursor/clear sequences with animateReply and
 // overwrite the sessions/chat panels.
 draw(a)
 defer func(){a.busy=false;draw(a)}()
 logTool("agent.contact","POST "+ollamaEndpoint(),"started")
 history:=[]ollamaMessage{{Role:"system",Content:agentSystemPrompt(a)}}
 start:=0;if len(a.msgs)>24{start=len(a.msgs)-24}
 for _,m:=range a.msgs[start:]{switch m.kind{case mkUser:history=append(history,ollamaMessage{Role:"user",Content:m.text});case mkAI:history=append(history,ollamaMessage{Role:"assistant",Content:m.text})}}
 if len(history)==1{a.agentError("nothing to send");return}
 client:=&http.Client{Timeout:150*time.Second}
 for step:=0;step<8;step++{
  payload,err:=json.Marshal(ollamaChatRequest{Model:model,Messages:history,Stream:false,Tools:toolDefs()});if err!=nil{a.agentError("encode request: "+err.Error());return}
  req,err:=http.NewRequest(http.MethodPost,ollamaEndpoint(),bytes.NewReader(payload));if err!=nil{a.agentError(err.Error());return};req.Header.Set("Content-Type","application/json")
  started:=time.Now()
  resp,err:=client.Do(req);if err!=nil{
   appendRequestLog(fmt.Sprintf("HTTP (connection failed)\nMODEL: %s\nURL: %s\nU: %s\nREQUEST JSON: %s\nERROR: %v\nDURATION: %s",model,ollamaEndpoint(),latestUserPrompt(history),string(payload),err, time.Since(started)))
   a.agentError(fmt.Sprintf("FreeCode backend connection failed: %v. Check the API tunnel or set FREECODE_OLLAMA_URL to another Ollama-compatible endpoint.",err));return
  }
  body,err:=io.ReadAll(io.LimitReader(resp.Body,8<<20));resp.Body.Close();elapsed:=time.Since(started)
  statusLine:=fmt.Sprintf("HTTP\\%d",resp.StatusCode)
  if err!=nil{appendRequestLog(fmt.Sprintf("%s\nMODEL: %s\nURL: %s\nU: %s\nREQUEST JSON: %s\nERROR reading response: %v\nDURATION: %s",statusLine,model,ollamaEndpoint(),latestUserPrompt(history),string(payload),err,elapsed));a.agentError(err.Error());return}
  var result ollamaChatResponse
  decodeErr:=json.Unmarshal(body,&result)
  responseSummary:="(response JSON could not be parsed)"
  if decodeErr==nil {
   responseSummary=result.Message.Content
   if len(result.Message.ToolCalls)>0 {responseSummary += fmt.Sprintf("\nTOOL CALLS: %+v",result.Message.ToolCalls)}
   if result.Error!="" {responseSummary="SERVER ERROR: "+result.Error}
  }
  appendRequestLog(fmt.Sprintf("%s\nMODEL: %s\nURL: %s\nU: %s\nREQUEST JSON: %s\nF: %s\nDURATION: %s",statusLine,model,ollamaEndpoint(),latestUserPrompt(history),string(payload),responseSummary,elapsed))
  if resp.StatusCode<200||resp.StatusCode>=300{a.agentError(fmt.Sprintf("FreeCode backend HTTP %d: %s",resp.StatusCode,strings.TrimSpace(string(body))));return}
  if decodeErr!=nil{a.agentError("invalid Ollama response");return};if result.Error!=""{a.agentError("Ollama: "+result.Error);return}
  m:=result.Message;history=append(history,m)
  if len(m.ToolCalls)==0 {
   answer:=strings.TrimSpace(m.Content)
   if answer=="" {a.agentError("Ollama returned empty response");return}
   if looksLikeUnexecutedToolNarration(answer) {
    if step < 2 {
     history=append(history,ollamaMessage{Role:"user",Content:"Your previous message only described a tool call in plain text. That did NOT execute anything. Do not provide a shell snippet or fabricated output. If the requested action requires a tool, issue a real structured function call now. Otherwise answer the user normally."})
     continue
    }
    a.agentError("The model repeatedly described a tool call instead of issuing one. No command was executed and no output was assumed. Try again or select a model with reliable tool-calling support.")
    return
   }
   a.msgs=append(a.msgs,chatMsg{kind:mkAI,text:answer,ts:time.Now()})
   a.animateReply(answer)
   logTool("agent.contact","model="+model,"completed")
   a.touchSession()
   return
  }
  for _,tc:=range m.ToolCalls{
   name:=tc.Function.Name;args:=tc.Function.Arguments
   if !toolAllowed(name){history=append(history,ollamaMessage{Role:"tool",ToolName:name,Content:"ERROR: tool is not permitted: "+name});continue}
   // The initial permission prompt is the user's approval for the agent run;
   // each tool is logged and the agent is limited to a bounded loop.
   resultText:=executeTool(a,name,args);logTool("agent.tool",name+" "+fmt.Sprint(args), "completed")
   history=append(history,ollamaMessage{Role:"tool",ToolName:name,Content:resultText})
  }
 }
 a.agentError("Agent reached the 8-step tool limit.")
}
func toolAllowed(n string)bool{for _,t:=range loadedTools{if t.Name==n{return true}};return false}
func (a *app) agentError(message string){a.msgs=append(a.msgs,chatMsg{kind:mkErr,text:message,ts:time.Now()});logTool("agent.contact",message,"failed");a.touchSession()}

func (a *app) animateReply(text string) {
 if a.scr!=scrMain{return}
 a.animatedMsg=len(a.msgs)-1;a.animatedText="";a.animationActive=true;draw(a)
 time.Sleep(time.Second)
 words:=strings.Fields(text);cut:=0
 if len(words)>5 {cut=5}
 prefix:=strings.Join(words[:cut]," ")
 if cut>0 {for _,r:=range prefix+" " {a.animatedText+=string(r);draw(a);time.Sleep(50*time.Millisecond)}}
 rest:=text[len(prefix):]
 for _,r:=range rest {a.animatedText+=string(r);draw(a);time.Sleep(15*time.Millisecond)}
 a.animatedText=text;a.animationActive=false;draw(a)
}

func (a *app) animateUserPrompt(text string) {
 if a.scr != scrMain || len(a.msgs) == 0 { return }
 a.animatedMsg = len(a.msgs)-1
 a.animatedText = ""
 a.animationActive = true
 draw(a)
 time.Sleep(200*time.Millisecond)
 for _, r := range text {
  a.animatedText += string(r)
  draw(a)
  time.Sleep(12*time.Millisecond)
 }
 a.animatedText = text
 a.animationActive = false
 draw(a)
}

 
// looksLikeUnexecutedToolNarration catches common small-model failure modes:
// describing a function call or presenting a shell snippet as if it ran.
func looksLikeUnexecutedToolNarration(answer string) bool {
	lower := strings.ToLower(answer)
	markers := []string{
		"you can call the function using",
		"call the function using the",
		"you can use the bash command",
		"you can execute the command",
		"to execute this command, use",
	}
	for _, marker := range markers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return strings.Contains(lower, "```bash") &&
		(strings.Contains(lower, "output:") || strings.Contains(lower, "result:")) &&
		(strings.Contains(lower, "you can call") || strings.Contains(lower, "you can run") || strings.Contains(lower, "execute the"))
}
