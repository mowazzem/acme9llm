package main

import (
	"strings"

	"9fans.net/go/acme"
)

func filterEnv(env []string, key string) []string {
	var out []string
	prefix := key + "="
	for _, e := range env {
		if !strings.HasPrefix(e, prefix) {
			out = append(out, e)
		}
	}
	return out
}

func showError(win *acme.Win, msg string) {
	win.Fprintf("body", "\n[error] %s\n", msg)
	win.Ctl("clean")
}

func chatLabel(query string) string {
	words := strings.Fields(query)
	if len(words) > 4 {
		words = words[:4]
	}
	label := strings.Join(words, " ")
	if len(label) > 30 {
		label = label[:30]
	}
	return label
}
