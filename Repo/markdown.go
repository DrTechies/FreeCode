package main

import (
 "regexp"
 "strings"
)

// renderMarkdownTerminal applies lightweight ANSI styling to common Markdown so
// the terminal chat view presents headings, lists, emphasis, and code clearly.
func renderMarkdownTerminal(s string) string {
 lines:=strings.Split(strings.ReplaceAll(s,"\r\n","\n"),"\n")
 var out strings.Builder
 inCode:=false
 for _,line:=range lines {
  if strings.HasPrefix(strings.TrimSpace(line),"\x60\x60\x60") { inCode=!inCode; if inCode { out.WriteString(cf(colDim)+"  ┌ code ─"+reset+"\n") } else { out.WriteString(cf(colDim)+"  └──────"+reset+"\n") }; continue }
  if inCode { out.WriteString(cf(colAccent2)+"  "+line+reset+"\n"); continue }
  trim:=strings.TrimLeft(line," ")
  if strings.HasPrefix(trim,"#") {
   n:=0; for n<len(trim)&&trim[n]=='#' {n++}; title:=strings.TrimSpace(trim[n:]); out.WriteString(bold+cf(colAccent)+title+reset+"\n");continue
  }
  if strings.HasPrefix(trim,"> ") { out.WriteString(cf(colDim)+"│ "+trim[2:]+reset+"\n");continue }
  if strings.HasPrefix(trim,"- ")||strings.HasPrefix(trim,"* ")||strings.HasPrefix(trim,"+ ") { mark:="•"; item:=trim[2:]; if strings.HasPrefix(item,"[ ] ") {mark="☐";item=item[4:]} else if strings.HasPrefix(item,"[x] ")||strings.HasPrefix(item,"[X] ") {mark="☑";item=item[4:]}; out.WriteString(cf(colAccent2)+mark+" "+item+reset+"\n");continue }
  if regexp.MustCompile(`^\d+\. `).MatchString(trim) { out.WriteString(trim+"\n");continue }
  line=regexp.MustCompile(`\*\*(.+?)\*\*`).ReplaceAllString(line,bold+"$1"+reset)
  line=regexp.MustCompile(`\*(.+?)\*`).ReplaceAllString(line,cf(colAccent2)+"$1"+reset)
  line=regexp.MustCompile(`_(.+?)_`).ReplaceAllString(line,cf(colAccent2)+"$1"+reset)
  line=regexp.MustCompile(`\x60(.+?)\x60`).ReplaceAllString(line,cf(colOk)+"$1"+reset)\n  line=regexp.MustCompile(`\[(.+?)\]\((https?://[^)]+)\)`).ReplaceAllString(line,cf(colAccent2)+"$1"+cf(colDim)+" <$2>"+reset)
  out.WriteString(line+"\n")
 }
 return strings.TrimSuffix(out.String(),"\n")
}
