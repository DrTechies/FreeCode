package main

import "testing"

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
