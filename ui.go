package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"9fans.net/go/acme"
)

func updateTag(st *state) {
	st.win.Ctl("cleartag")
	pos := fmt.Sprintf("[%d/%d %s]", st.current+1, len(st.chats), st.activeChat().label)
	mode := fmt.Sprintf("Mode[%s]", st.provider.modes[st.permMode])
	st.win.Write("tag", []byte(" Send New Prev Next "+mode+" "+pos))
}

func writePrompt(win *acme.Win, st *state, msg string) {
	win.Addr(",")
	win.Write("data", nil)
	win.Fprintf("body", "# %s\n\n", msg)
}

func showSwitched(st *state) {
	c := st.activeChat()
	updateTag(st)
	st.win.Addr(",")
	st.win.Write("data", nil)
	if c.body != "" {
		st.win.Write("body", []byte(c.body))
	} else {
		st.win.Fprintf("body", "# Type your question and middle-click Send\n\n")
	}
	st.win.Ctl("clean")
	st.win.Addr("#0")
	st.win.Ctl("dot=addr")
	st.win.Ctl("show")
}

func handleNew(st *state) {
	st.saveCurrentBody()
	st.newChat()
	updateTag(st)
	writePrompt(st.win, st, "New conversation - type your question and middle-click Send")
	st.win.Ctl("clean")
}

func handleSend(st *state) {
	win := st.win
	query, err := getSelectedText(win)
	if err != nil {
		showError(win, fmt.Sprintf("failed to read selection: %v", err))
		return
	}

	query = strings.TrimSpace(query)
	if query == "" {
		showError(win, "no text selected - select your question first")
		return
	}

	win.Fprintf("body", "\n--- sending to %s ---\n", st.provider.name)
	win.Ctl("clean")

	c := st.activeChat()
	resp, err := st.provider.call(query, c, st.provider.modes[st.permMode])
	if err != nil {
		showError(win, fmt.Sprintf("%s error: %v", st.provider.name, err))
		return
	}

	c.firstMessage = false

	if strings.HasPrefix(c.label, "chat-") {
		c.label = chatLabel(query)
		updateTag(st)
	}

	win.Fprintf("body", "\n%s\n\n=====response received======\n\n", strings.TrimSpace(resp))
	win.Ctl("clean")
}

func getSelectedText(win *acme.Win) (string, error) {
	win.Ctl("addr=dot")
	q0, q1, err := win.ReadAddr()
	if err == nil && q0 != q1 {
		data, err := readFile(win, "xdata")
		if err != nil {
			return "", err
		}
		if s := strings.TrimSpace(data); s != "" {
			return s, nil
		}
	}

	body, err := readFile(win, "body")
	if err != nil {
		return "", err
	}
	lines := strings.Split(body, "\n")
	var content []string
	for _, l := range lines {
		if strings.HasPrefix(l, "#") || strings.HasPrefix(l, "---") || strings.HasPrefix(l, "=====") {
			continue
		}
		content = append(content, l)
	}
	return strings.TrimSpace(strings.Join(content, "\n")), nil
}

func readFile(win *acme.Win, file string) (string, error) {
	var buf bytes.Buffer
	for {
		d := make([]byte, 8192)
		n, err := win.Read(file, d)
		if n > 0 {
			buf.Write(d[:n])
		}
		if err == io.EOF || n == 0 {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}
