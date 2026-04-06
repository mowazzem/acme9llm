package main

import (
	"log"
	"os"
	"strings"

	"9fans.net/go/acme"
)

func main() {
	backend := "claude"
	if len(os.Args) > 1 {
		backend = os.Args[1]
	}

	p, ok := providers[backend]
	if !ok {
		names := make([]string, 0, len(providers))
		for k := range providers {
			names = append(names, k)
		}
		log.Fatalf("unknown provider %q, available: %s", backend, strings.Join(names, ", "))
	}

	win, err := acme.New()
	if err != nil {
		log.Fatalf("failed to create acme window: %v", err)
	}

	st := newState(win, p)

	cwd, err2 := os.Getwd()
	if err2 != nil {
		cwd = "."
	}
	win.Name(cwd + "/+acme9llm-" + backend)
	updateTag(st)
	writePrompt(win, st, "Type your question below, select text, and middle-click Send")
	win.Ctl("clean")

	for event := range win.EventChan() {
		if event.C2 == 'x' || event.C2 == 'X' {
			cmd := strings.TrimSpace(string(event.Text))
			switch {
			case cmd == "Send":
				handleSend(st)
			case cmd == "New":
				handleNew(st)
			case cmd == "Mode" || strings.HasPrefix(cmd, "Mode["):
				st.permMode = (st.permMode + 1) % len(st.provider.modes)
				updateTag(st)
			case cmd == "Prev":
				if st.prev() {
					showSwitched(st)
				}
			case cmd == "Next":
				if st.next() {
					showSwitched(st)
				}
			case cmd == "Del":
				st.provider.cleanup(st.chats)
				win.Ctl("delete")
				return
			default:
				win.WriteEvent(event)
			}
		} else {
			win.WriteEvent(event)
		}
	}
}
