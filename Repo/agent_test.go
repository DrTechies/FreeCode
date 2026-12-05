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

func TestParseTextToolCall(t *testing.T) {
	loadedTools = []toolSpec{{Name: "bash"}}
	cases := []string{
		`{"name":"bash","parameters":{"command":"echo hello"}}`,
		"```json\n{\"name\":\"bash\",\"parameters\":{\"command\":\"pwd\"}}\n```",
		`{"name":"bash","arguments":{"command":"pwd"}}`,
	}
	for _, input := range cases {
		name, args, ok := parseTextToolCall(input)
		if !ok || name != "bash" || args["command"] == nil {
			t.Errorf("failed to parse tool call %q: name=%q args=%v ok=%v", input, name, args, ok)
		}
	}
}
func TestParseTextToolCallRejectsProseAndUnknownTools(t *testing.T) {
	loadedTools = []toolSpec{{Name: "bash"}}
	for _, input := range []string{
		`Here is a call: {"name":"bash","parameters":{"command":"pwd"}}`,
		`{"name":"not_registered","parameters":{}}`,
		`{"name":"bash","parameters":"not an object"}`,
	} {
		if _, _, ok := parseTextToolCall(input); ok { t.Errorf("unexpectedly accepted %q", input) }
	}
}

func TestExecuteToolBashCapturesExitCode(t *testing.T) {
	dir := t.TempDir()
	a := &app{cwd: dir}
	out := executeTool(a, "bash", map[string]any{"command": "printf 'actual-output'; exit 7"})
	if !strings.Contains(out, "EXIT CODE: 7") || !strings.Contains(out, "actual-output") {
		t.Fatalf("expected real output and exit code, got %q", out)
	}
}

func TestLoadAgentScaffoldHasEmbeddedTools(t *testing.T) {
	loadAgentScaffold()
	if !toolAllowed("bash") {
		t.Fatal("embedded bash tool was not registered")
	}
	if len(loadedTools) < 5 {
		t.Fatalf("expected embedded tool definitions, got %d", len(loadedTools))
	}
}
