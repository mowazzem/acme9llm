package main

import (
	"fmt"

	"9fans.net/go/acme"
	"github.com/google/uuid"
)

func newState(win *acme.Win, p *provider) *state {
	c := &chat{
		id:           uuid.New().String(),
		label:        "chat-1",
		firstMessage: true,
	}
	return &state{
		win:      win,
		chats:    []*chat{c},
		current:  0,
		provider: p,
	}
}

func (s *state) activeChat() *chat {
	return s.chats[s.current]
}

func (s *state) newChat() {
	n := len(s.chats) + 1
	c := &chat{
		id:           uuid.New().String(),
		label:        fmt.Sprintf("chat-%d", n),
		firstMessage: true,
	}
	s.chats = append(s.chats, c)
	s.current = len(s.chats) - 1
}

func (s *state) saveCurrentBody() {
	body, err := readFile(s.win, "body")
	if err != nil {
		return
	}
	s.chats[s.current].body = body
}

func (s *state) prev() bool {
	if s.current > 0 {
		s.saveCurrentBody()
		s.current--
		return true
	}
	return false
}

func (s *state) next() bool {
	if s.current < len(s.chats)-1 {
		s.saveCurrentBody()
		s.current++
		return true
	}
	return false
}
