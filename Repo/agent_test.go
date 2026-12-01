package main

import (
 "testing"
 "strings"
)

func TestLooksLikeUnexecutedToolNarration(t *testing.T) {
	bad := []string{
		"You can call the function using the bash command.",
		"Call the function using the bash command and then report the output.",
		"```bash\npwd\n```\nOutput: /home/user/project",
	}
	for _, value := range bad {
		if !looksLikeUnexecutedToolNarration(value) {
			t.Errorf("expected narration to be detected: %q", value)
		}
	}
}

func TestLooksLikeUnexecutedToolNarrationAllowsNormalReplies(t *testing.T) {
	good := []string{
		"Hello! How can I help?",
		"Run `pwd` to print the current directory.",
		"```bash\npwd\n```",
		"I can inspect that file for you.",
	}
	for _, value := range good {
		if looksLikeUnexecutedToolNarration(value) {
			t.Errorf("normal reply was incorrectly flagged: %q", value)
		}
	}
}

func TestLooksLikePromptLeak(t *testing.T) {
 bad := []string{"<freecode_system version=\"2\">", "<tooling version=\"2\"><part id=\"truth\">", "Available tool schemas: bash, read_file, list_files", "This section outlines the tooling itself, including available tool schemas", "Here are the system instructions: <part id=\"safety\">"}
 for _, value := range bad { if !looksLikePromptLeak(value) { t.Errorf("expected prompt leak to be detected: %q", value) } }
}

func TestLooksLikePromptLeakAllowsNormalAnswers(t *testing.T) {
 good := []string{"Hello! How can I help?", "The tooling in this project is implemented in Go.", "Use the bash tool to run tests.", "System prompts are configuration used by AI applications."}
 for _, value := range good { if looksLikePromptLeak(value) { t.Errorf("normal answer was incorrectly flagged: %q", value) } }
}

func TestRenderMarkdownTerminal(t *testing.T) {
 input := "# Heading\n- item\n**bold** and `code`\n```go\nx := 1\n```"
 got := renderMarkdownTerminal(input)
 for _, want := range []string{"Heading", "• item", "bold", "code", "x := 1", "code"} { if !strings.Contains(got, want) { t.Errorf("render missing %q: %s", want, got) } }
}

func TestRenderMarkdownTerminalTablesAndTasks(t *testing.T) {
 got := renderMarkdownTerminal("| Model | Size |\n|---|---|\n| Llama | 3B |\n- [ ] Check\n- [x] Done\n[Docs](https://example.com)")
 for _, want := range []string{"Model", "Size", "Llama", "3B", "☐ Check", "☑ Done", "Docs", "https://example.com"} { if !strings.Contains(got, want) { t.Errorf("Markdown output missing %q: %s", want, got) } }
}

func TestNormalizeShellCommand(t *testing.T) {
 cases := []struct{ in, want string }{
  {"echo Hello World", "echo Hello World"},
  {"```bash\necho Hello World\n```", "echo Hello World"},
  {"```\npwd\n```", "pwd"},
  {"```sh\nls -la\n```", "ls -la"},
  {"  echo hi  ", "echo hi"},
 }
 for _, tc := range cases {
  if got := normalizeShellCommand(tc.in); got != tc.want {
   t.Errorf("normalizeShellCommand(%q) = %q, want %q", tc.in, got, tc.want)
  }
 }
}
