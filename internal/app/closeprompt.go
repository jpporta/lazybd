package app

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// closePrompt is the prompt d opens on an Issue that is not Closed, asking
// for an optional reason. It doubles as the confirmation: Enter closes the
// Issue with the reason typed, empty or not, and Esc closes the prompt
// with nothing written.
type closePrompt struct {
	id     string
	reason string
	// th is the theme the prompt is drawn in.
	th theme
	// close returns the write closing the Issue for reason.
	close func(reason string) tea.Cmd
}

func (c closePrompt) update(p press, _ size) (overlay, tea.Cmd) {
	switch p.key {
	case "enter":
		return nil, c.close(strings.TrimSpace(c.reason))
	case "backspace":
		c.reason = dropLastRune(c.reason)
	default:
		c.reason += p.text
	}
	return c, nil
}

func (closePrompt) takesText() {}

func (c closePrompt) view(sz size) string {
	reason := "reason (optional): " + c.reason + textCursor
	// Keep the end of a long reason, where the cursor is, in view.
	if inner, width := innerWidth(sz), ansi.StringWidth(reason); width > inner {
		reason = "…" + ansi.TruncateLeft(reason, width-inner+1, "")
	}
	return c.th.boxed(sz, c.th.heading.Render("Close "+c.id), reason, "Enter closes · Esc cancels")
}

// closeOrReopen opens the close prompt on the Issue under the cursor, or
// reopens it at once when it is Closed. It does nothing on the No-epic
// Issues entry, which is not an Issue.
func (m Model) closeOrReopen() (Model, tea.Cmd) {
	issue, ok := m.actedOn()
	if !ok {
		return m, nil
	}
	id := issue.ID
	if issue.Closed {
		return m, m.write(id+" reopened", func(ctx context.Context) error {
			return m.gateway.Reopen(ctx, id)
		})
	}
	m.overlay = closePrompt{id: id, th: m.theme(), close: func(reason string) tea.Cmd {
		return m.write(id+" closed", func(ctx context.Context) error {
			return m.gateway.Close(ctx, id, reason)
		})
	}}
	return m, nil
}
