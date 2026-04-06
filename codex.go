package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func callCodex(query string, c *chat, permMode string) (string, error) {
	cwd, _ := os.Getwd()
	sysPrompt := acmeSystemPrompt(cwd)

	tmpFile, err := os.CreateTemp("", "acme9llm-codex-*.txt")
	if err != nil {
		return "", fmt.Errorf("create temp file: %v", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	fullQuery := sysPrompt + "\n\n" + query

	var args []string
	if c.firstMessage {
		args = []string{"exec", "--skip-git-repo-check", "--sandbox", "workspace-write", "-c", "approval_policy=" + permMode, "-o", tmpPath, fullQuery}
	} else {
		args = []string{"exec", "resume", c.id, "--skip-git-repo-check", "-c", "approval_policy=" + permMode, fullQuery}
	}

	cmd := exec.Command("codex", args...)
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

		// Capture codex's session ID on first message for resume
		if c.firstMessage {
			sessionID := extractSessionID(stdout.String() + "\n" + stderr.String())
			if sessionID == "" {
				return "", fmt.Errorf("codex did not return a session id; stdout:\n%s\nstderr:\n%s", strings.TrimSpace(stdout.String()), strings.TrimSpace(stderr.String()))
			}
			c.id = sessionID
			resp, err := os.ReadFile(tmpPath)
			if err != nil {
				return "", fmt.Errorf("read response: %v", err)
			}
			return string(resp), nil
	}

	// Resume: extract the last agent message from stdout
	return extractCodexResponse(stdout.String()), nil
}

// extractSessionID pulls the session id line (if present) from codex output
func extractSessionID(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "session id: ") {
			return strings.TrimPrefix(line, "session id: ")
		}
	}
	return ""
}

// extractCodexResponse pulls the last agent response from codex stdout
func extractCodexResponse(output string) string {
	lines := strings.Split(output, "\n")
	// Find the last "codex" marker and take text after it until "tokens used"
	lastIdx := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "codex" {
			lastIdx = i
		}
	}
	if lastIdx < 0 || lastIdx+1 >= len(lines) {
		return output
	}
	var resp []string
	for _, l := range lines[lastIdx+1:] {
		if strings.TrimSpace(l) == "tokens used" {
			break
		}
		resp = append(resp, l)
	}
	return strings.TrimSpace(strings.Join(resp, "\n"))
}
