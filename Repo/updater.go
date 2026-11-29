package main

import (
 "archive/tar"
 "compress/gzip"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "time"
)

var currentVersion="dev"
var remoteDefaultModel string
type releaseManifest struct { Version string `json:"version"`; Model string `json:"model"`; Archive string `json:"archive"` }
func manifestURL()string{u:=strings.TrimSpace(os.Getenv("FREECODE_UPDATE_URL"));if u==""{return ""};return u}
func (a *app) checkRemoteRelease(){
 u:=manifestURL();if u==""{return}
 c:=&http.Client{Timeout:5*time.Second};r,e:=c.Get(u);if e!=nil{return};defer r.Body.Close();if r.StatusCode!=200{return}
 var m releaseManifest;if json.NewDecoder(io.LimitReader(r.Body,1<<20)).Decode(&m)!=nil{return}
 remoteDefaultModel=strings.TrimSpace(m.Model)
 if m.Version!=""&&currentVersion!="dev"&&m.Version!=currentVersion {a.status="update available: "+m.Version+" (enter to install)"}
}
func updatePlatform()string{switch runtime.GOOS{case "windows":return "windows-"+runtime.GOARCH+".exe";case "darwin":return "darwin-"+runtime.GOARCH;default:return "linux-"+runtime.GOARCH}}
func (a *app) stageUpdate(m releaseManifest)error{
 if m.Archive==""{return fmt.Errorf("manifest missing archive URL")}
 resp,e:=(&http.Client{Timeout:60*time.Second}).Get(m.Archive);if e!=nil{return e};defer resp.Body.Close();if resp.StatusCode!=200{return fmt.Errorf("download HTTP %d",resp.StatusCode)}
 root,e:=os.UserHomeDir();if e!=nil{return e};stage:=filepath.Join(root,".freecode-update");os.RemoveAll(stage);os.MkdirAll(stage,0700)
 gz,e:=gzip.NewReader(resp.Body);if e!=nil{return e};defer gz.Close()
 tr:=tar.NewReader(gz);want:="freecode-"+runtime.GOOS+"-"+runtime.GOARCH;if runtime.GOOS=="windows"{want+=".exe"}
 found:=false
 for {h,e:=tr.Next();if e==io.EOF{break};if e!=nil{return e};name:=filepath.Clean(h.Name);if strings.Contains(name,"..")||filepath.IsAbs(name){return fmt.Errorf("unsafe archive entry")}
 if filepath.Base(name)==want {dst:=filepath.Join(stage,"new");f,e:=os.OpenFile(dst,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0700);if e!=nil{return e};_,e=io.Copy(f,tr);f.Close();if e!=nil{return e};found=true}
 }
 if !found{return fmt.Errorf("archive has no executable for %s/%s",runtime.GOOS,runtime.GOARCH)}
 a.status="update staged. Quit (Ctrl+C) and relaunch to apply."
 return nil
}
