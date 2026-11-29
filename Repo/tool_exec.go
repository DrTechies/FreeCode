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

type ollamaToolCall struct { Function struct { Name string `json:"name"`; Arguments map[string]any `json:"arguments"` } `json:"function"` }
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
 case "bash":
  cmd:=arg("command"); timeout:=intArg(args,"timeout_ms",120000);if timeout<1000{timeout=1000};if timeout>300000{timeout=300000}
  c:=exec.Command("bash","-lc",cmd);c.Dir=a.cwd; c.Env=os.Environ(); c.Env=append(c.Env,"FREECODE_TOOL=1")
  done:=make(chan struct{});var out []byte;var err error
  go func(){out,err=c.CombinedOutput();close(done)}()
  select {case <-done: if err!=nil{return fmt.Sprintf("exit error: %v\n%s",err,out)};return string(out)
  case <-time.After(time.Duration(timeout)*time.Millisecond): if c.Process!=nil{c.Process.Kill()};return "ERROR: command timed out"}
 case "fetch_url":
  u:=arg("url"); if !strings.HasPrefix(u,"https://")&&!strings.HasPrefix(u,"http://"){return "ERROR: only HTTP(S) URLs allowed"}
  client:=&http.Client{Timeout:20*time.Second};r,e:=client.Get(u);if e!=nil{return "ERROR: "+e.Error()};defer r.Body.Close();b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "ERROR: "+e.Error()};return fmt.Sprintf("HTTP %d\n%s",r.StatusCode,b)
 }
 return "ERROR: unsupported tool "+name
}
func intArg(m map[string]any,k string,d int)int{if v,ok:=m[k].(float64);ok{return int(v)};return d}
func toolSchemasForPrompt() string {b,_:=json.Marshal(toolDefs());return string(b)}
