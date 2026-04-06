package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func acmeSystemPrompt(cwd string) string {
	return "You are running inside the Plan 9 acme editor. " +
		"Your output is PLAIN TEXT, not markdown. " +
		"NEVER use backtick code fences. " +
		"NEVER use tree-drawing characters. " +
		"NEVER use markdown syntax. " +
		"NEVER use absolute file paths. " +
		"Acme plumbing: right-clicking a file path opens it. " +
		"Working directory: " + cwd + ". " +
		"Reference files as plain relative paths, one per line, like app/page.tsx or src/main.go:42. " +
		"Write plain URLs on their own line. " +
		"Plain text only."
}

func callClaude(query string, c *chat, permMode string) (string, error) {
	cwd, _ := os.Getwd()
	sysPrompt := acmeSystemPrompt(cwd)

	args := []string{"-p", "--permission-mode", permMode, "--append-system-prompt", sysPrompt, "--session-id", c.id}
	if !c.firstMessage {
		args = []string{"-p", "--permission-mode", permMode, "--append-system-prompt", sysPrompt, "--resume", c.id}
	}
	args = append(args, query)

	cmd := exec.Command("claude", args...)
	cmd.Env = filterEnv(os.Environ(), "CLAUDECODE")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("%s", errMsg)
	}

	return stdout.String(), nil
}

func cleanupClaudeSessions(chats []*chat) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	projectsDir := filepath.Join(home, ".claude", "projects")
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return
	}
	for _, c := range chats {
		if c.firstMessage {
			continue
		}
		sessionFile := c.id + ".jsonl"
		for _, dir := range entries {
			if !dir.IsDir() {
				continue
			}
			path := filepath.Join(projectsDir, dir.Name(), sessionFile)
			os.Remove(path)
		}
	}
}
