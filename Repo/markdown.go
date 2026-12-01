package main

import (
 "regexp"
 "strings"
)

var (
 mdBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
 mdItalic = regexp.MustCompile(`\*(.+?)\*`)
 mdUnderscore = regexp.MustCompile(`_(.+?)_`)
 mdInlineCode = regexp.MustCompile(`\x60(.+?)\x60`)
 mdLink = regexp.MustCompile(`\[(.+?)\]\((https?://[^)]+)\)`)
 mdOrdered = regexp.MustCompile(`^\d+\. `)
 mdTableDivider = regexp.MustCompile(`^:?-{3,}:?$`)
)

// renderMarkdownTerminal styles common Markdown blocks for the terminal chat pane.
func renderMarkdownTerminal(source string) string {
 lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
 var out strings.Builder
 inCode := false
 for _, line := range lines {
  trim := strings.TrimLeft(line, " ")
  if strings.HasPrefix(strings.TrimSpace(line), "```") {
   inCode = !inCode
   if inCode { out.WriteString(cf(colDim)+"  ┌ code ─"+reset+"\n") } else { out.WriteString(cf(colDim)+"  └──────"+reset+"\n") }
   continue
  }
  if inCode { out.WriteString(cf(colAccent2)+"  "+line+reset+"\n"); continue }
  if trim == "" { out.WriteString("\n"); continue }
  if strings.Contains(trim, "|") {
   cells := strings.Split(strings.Trim(trim, "|"), "|")
   divider := true
   for _, cell := range cells { cell = strings.TrimSpace(cell); if cell != "" && !mdTableDivider.MatchString(cell) { divider = false } }
   if divider { continue }
   out.WriteString(cf(colDim)+"│ "+strings.Join(trimCells(cells), " │ ")+reset+"\n")
   continue
  }
  if strings.HasPrefix(trim, "#") {
   n := 0; for n < len(trim) && trim[n] == '#' { n++ }
   out.WriteString(bold+cf(colAccent)+strings.TrimSpace(trim[n:])+reset+"\n"); continue
  }
  if strings.HasPrefix(trim, "> ") { out.WriteString(cf(colDim)+"│ "+trim[2:]+reset+"\n"); continue }
  if strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || strings.HasPrefix(trim, "+ ") {
   mark, item := "•", trim[2:]
   if strings.HasPrefix(item, "[ ] ") { mark, item = "☐", item[4:] } else if strings.HasPrefix(item, "[x] ") || strings.HasPrefix(item, "[X] ") { mark, item = "☑", item[4:] }
   out.WriteString(cf(colAccent2)+mark+" "+item+reset+"\n"); continue
  }
  if mdOrdered.MatchString(trim) { out.WriteString(trim+"\n"); continue }
  if regexp.MustCompile(`^[-*_]{3,}$`).MatchString(trim) { out.WriteString(cf(colDim)+"────────────────────────"+reset+"\n"); continue }
  line = mdBold.ReplaceAllString(line, bold+"$1"+reset)
  line = mdItalic.ReplaceAllString(line, cf(colAccent2)+"$1"+reset)
  line = mdUnderscore.ReplaceAllString(line, cf(colAccent2)+"$1"+reset)
  line = mdInlineCode.ReplaceAllString(line, cf(colOk)+"$1"+reset)
  line = mdLink.ReplaceAllString(line, cf(colAccent2)+"$1"+cf(colDim)+" <$2>"+reset)
  out.WriteString(line+"\n")
 }
 return strings.TrimSuffix(out.String(), "\n")
}
func trimCells(cells []string) []string {
 out := make([]string, len(cells))
 for i, cell := range cells { out[i] = strings.TrimSpace(cell) }
 return out
}
