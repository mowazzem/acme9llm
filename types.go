package main

import "9fans.net/go/acme"

// provider defines how to call an LLM backend
type provider struct {
	name    string
	modes   []string
	call    func(query string, c *chat, permMode string) (string, error)
	cleanup func(chats []*chat)
}

var providers = map[string]*provider{
	"claude": {
		name:    "claude",
		modes:   []string{"plan", "acceptEdits", "bypassPermissions"},
		call:    callClaude,
		cleanup: cleanupClaudeSessions,
	},
	"codex": {
		name:    "codex",
		modes:   []string{"never", "on-failure"},
		call:    callCodex,
		cleanup: func([]*chat) {},
	},
}

type chat struct {
	id           string
	label        string
	firstMessage bool
	body         string
}

type state struct {
	win      *acme.Win
	chats    []*chat
	current  int
	permMode int
	provider *provider
}
