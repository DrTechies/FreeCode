package main

import (
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)

type ollamaToolFunction struct { Name string `json:"name"`; Arguments map[string]any `json:"arguments"` }
type ollamaToolCall struct { Function ollamaToolFunction `json:"function"` }
type ollamaTool struct { Type string `json:"type"`; Function toolSpec `json:"function"` }
type toolResultMessage struct { Role string `json:"role"`; Content string `json:"content"`; ToolName string `json:"tool_name,omitempty"` }
func toolDefs() []ollamaTool { out:=[]ollamaTool{}; for _,s:=range loadedTools {out=append(out,ollamaTool{Type:"function",Function:s})}; return out }
func safeProjectPath(root, p string) (string,error) {
 if filepath.IsAbs(p) { return "",fmt.Errorf("absolute paths are blocked") }
 clean:=filepath.Clean(p); if clean==".." || strings.HasPrefix(clean,".."+string(filepath.Separator)){return "",fmt.Errorf("path escapes project root")}
 full:=filepath.Join(root,clean); rel,e:=filepath.Rel(root,full); if e!=nil||strings.HasPrefix(rel,".."){return "",fmt.Errorf("path outside project")}; return full,nil
}
func executeTool(a *app, name string, args map[string]any) string {
 arg:=func(k string)string {v,_:=args[k].(string);return v}
 switch name {
 case "read_file":
  p,e:=safeProjectPath(a.cwd,arg("path"));if e!=nil{return "ERROR: "+e.Error()}
  b,e:=os.ReadFile(p);if e!=nil{return "ERROR: "+e.Error()}
  off:=intArg(args,"offset",0); lim:=intArg(args,"limit",2000); if off<0{off=0};if lim<1{lim=1}; if off>len(b){off=len(b)};end:=off+lim;if end>len(b){end=len(b)};return string(b[off:end])
 case "write_file":
  p,e:=safeProjectPath(a.cwd,arg("path"));if e!=nil{return "ERROR: "+e.Error()}
  if e=os.MkdirAll(filepath.Dir(p),0755);e!=nil{return "ERROR: "+e.Error()}
  if e=os.WriteFile(p,[]byte(arg("content")),0644);e!=nil{return "ERROR: "+e.Error()};return "Wrote "+p
 case "search":
  pattern:=arg("pattern"); path:=arg("path");if path==""{path="."}; p,e:=safeProjectPath(a.cwd,path);if e!=nil{return "ERROR: "+e.Error()}
  cmd:=exec.Command("rg","-n","--hidden","--glob","!**/.git/**",pattern,p);out,e:=cmd.CombinedOutput();if e!=nil&&len(out)==0{return "No matches or rg error: "+e.Error()};return string(out)
 case "list_files":
  p:=arg("path");if p==""{p="."};full,e:=safeProjectPath(a.cwd,p);if e!=nil{return "ERROR: "+e.Error()}
  entries,e:=os.ReadDir(full);if e!=nil{return "ERROR: "+e.Error()}
  limit:=intArg(args,"limit",150);if limit<1{limit=1};if limit>500{limit=500}
  var lines []string
  for i,entry:=range entries{if i>=limit{lines=append(lines,fmt.Sprintf("... truncated (%d entries total)",len(entries)));break};kind:="file";if entry.IsDir(){kind="dir"};lines=append(lines,fmt.Sprintf("%s  %s",kind,entry.Name()))}
  if len(lines)==0{return "(empty directory)"};return strings.Join(lines,"\n")
 case "git_status":
  c:=exec.Command("git","status","--short","--branch");c.Dir=a.cwd;out,e:=c.CombinedOutput();if e!=nil{return fmt.Sprintf("git status failed: %v\n%s",e,out)};return string(out)
 case "git_diff":
  argsGit:=[]string{"diff","--","."};if arg("scope")=="staged"{argsGit=[]string{"diff","--cached","--","."}}
  c:=exec.Command("git",argsGit...);c.Dir=a.cwd;out,e:=c.CombinedOutput();if e!=nil{return fmt.Sprintf("git diff failed: %v\n%s",e,out)};if len(out)==0{return "(no diff)"};if len(out)>16000{return string(out[:16000])+"\n... output truncated"};return string(out)
 case "git_log":
  n:=intArg(args,"limit",8);if n<1{n=1};if n>20{n=20};c:=exec.Command("git","log","-n",fmt.Sprint(n),"--oneline","--decorate");c.Dir=a.cwd;out,e:=c.CombinedOutput();if e!=nil{return fmt.Sprintf("git log failed: %v\n%s",e,out)};return string(out)
 case "file_info":
  p:=arg("path");full,e:=safeProjectPath(a.cwd,p);if e!=nil{return "ERROR: "+e.Error()};st,e:=os.Stat(full);if e!=nil{return "ERROR: "+e.Error()};kind:="file";if st.IsDir(){kind="directory"};return fmt.Sprintf("Path: %s\nType: %s\nSize: %d bytes\nModified: %s\nMode: %s",p,kind,st.Size(),st.ModTime().Format(time.RFC3339),st.Mode())
 case "bash":
  cmd:=normalizeShellCommand(arg("command"))
  if cmd == "" { return "EXIT CODE: 2\nERROR: empty command" }
  timeout:=intArg(args,"timeout_ms",120000);if timeout<1000{timeout=1000};if timeout>300000{timeout=300000}
  c:=exec.Command("bash","-lc",cmd);c.Dir=a.cwd;c.Env=os.Environ();c.Env=append(c.Env,"FREECODE_TOOL=1")
  done:=make(chan struct{});var out []byte;var runErr error
  go func(){out,runErr=c.CombinedOutput();close(done)}()
  select {
  case <-done:
   code:=0
   if runErr!=nil { code=1; if ee,ok:=runErr.(*exec.ExitError);ok { code=ee.ExitCode() } }
   return fmt.Sprintf("EXIT CODE: %d\n%s",code,string(out))
  case <-time.After(time.Duration(timeout)*time.Millisecond):
   if c.Process!=nil { _=c.Process.Kill() }
   <-done
   return "EXIT CODE: 124\nERROR: command timed out"
  }
 case "fetch_url":
  u:=arg("url"); if !strings.HasPrefix(u,"https://")&&!strings.HasPrefix(u,"http://"){return "ERROR: only HTTP(S) URLs allowed"}
  client:=&http.Client{Timeout:20*time.Second};r,e:=client.Get(u);if e!=nil{return "ERROR: "+e.Error()};defer r.Body.Close();b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "ERROR: "+e.Error()};return fmt.Sprintf("HTTP %d\n%s",r.StatusCode,b)
 }
 return "ERROR: unsupported tool "+name
}

// normalizeShellCommand removes a single Markdown code fence around commands
// returned by models, so Bash receives executable text rather than fence markers.
func normalizeShellCommand(command string) string {
 command = strings.TrimSpace(command)
 lines := strings.Split(command, "\n")
 if len(lines) >= 2 && strings.HasPrefix(strings.TrimSpace(lines[0]), "```") {
  first := strings.TrimSpace(lines[0])
  if strings.HasPrefix(first, "```") && strings.TrimSpace(lines[len(lines)-1]) == "```" {
   lines = lines[1:len(lines)-1]
   command = strings.Join(lines, "\n")
  }
 }
 return strings.TrimSpace(command)
}

func intArg(m map[string]any,k string,d int)int{if v,ok:=m[k].(float64);ok{return int(v)};return d}
func toolSchemasForPrompt() string {b,_:=json.Marshal(toolDefs());return string(b)}
