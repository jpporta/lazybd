package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Clipboard puts text on the system clipboard.
type Clipboard func(text string) error

// promptTemplate is the prompt Y copies, with {id} standing for the Issue's
// id.
const promptTemplate = "/implement-spec {id}"

// prompt returns the prompt Y copies for the Issue with id.
func prompt(id string) string {
	return strings.ReplaceAll(promptTemplate, "{id}", id)
}

// copied carries the outcome of a copy: text is what was copied, id the Issue
// it was copied from, and err why the clipboard refused it.
type copied struct {
	text, id string
	err      error
}

// copyKey returns the command copying what the copy action in p copies for
// the Issue with id: its id for id, its prompt for prompt. It returns nil
// when p triggers neither, and false then too.
func (m Model) copyKey(p press, id string) (tea.Cmd, bool) {
	var text string
	switch {
	case p.is(actCopyID):
		text = id
	case p.is(actCopyPrompt):
		text = prompt(id)
	default:
		return nil, false
	}
	return func() tea.Msg {
		return copied{text: text, id: id, err: m.clipboard(text)}
	}, true
}

// showCopy reports a copy's outcome.
func (m Model) showCopy(msg copied) Model {
	if msg.err != nil {
		return m.say(message{text: fmt.Sprintf("Could not copy %s: %v", msg.id, msg.err), failed: true})
	}
	return m.say(message{text: "Copied " + msg.text})
}
