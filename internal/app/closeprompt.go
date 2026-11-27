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
}

// closeConfirmed carries the Issue to close and why, once Enter confirms
// the close prompt.
type closeConfirmed struct {
	id, reason string
}

func (c closePrompt) update(p press, _ size) (overlay, tea.Cmd) {
	switch p.key {
	case "enter":
		confirmed := closeConfirmed{id: c.id, reason: strings.TrimSpace(c.reason)}
		return nil, func() tea.Msg { return confirmed }
	case "backspace":
		runes := []rune(c.reason)
		c.reason = string(runes[:max(len(runes)-1, 0)])
	default:
		c.reason += p.text
	}
	return c, nil
}

func (c closePrompt) view(sz size) string {
	inner := max(sz.width-boxStyle.GetHorizontalFrameSize(), 1)
	lines := []string{
		headingStyle.Render("Close " + c.id),
		"reason (optional): " + c.reason + textCursor,
		"Enter closes · Esc cancels",
	}
	for i, l := range lines {
		// Keep the end of a long reason, where the cursor is, in view.
		if i == 1 && ansi.StringWidth(l) > inner {
			l = "…" + ansi.TruncateLeft(l, ansi.StringWidth(l)-inner+1, "")
		}
		lines[i] = ansi.Truncate(l, inner, "…")
	}
	return boxStyle.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}

// closeOrReopen opens the close prompt on the Issue under the cursor, or
// reopens it at once when it is Closed. It does nothing on the No-epic
// Issues entry, which is not an Issue.
func (m Model) closeOrReopen() (Model, tea.Cmd) {
	entry, ok := m.cursorEntry()
	if !ok || entry.NoEpic {
		return m, nil
	}
	id := entry.Issue.ID
	if entry.Issue.Closed {
		return m, m.write(id+" reopened", func(ctx context.Context) error {
			return m.gateway.Reopen(ctx, id)
		})
	}
	m.overlay = closePrompt{id: id}
	return m, nil
}

// closeIssue closes the Issue the close prompt confirmed.
func (m Model) closeIssue(msg closeConfirmed) tea.Cmd {
	return m.write(msg.id+" closed", func(ctx context.Context) error {
		return m.gateway.Close(ctx, msg.id, msg.reason)
	})
}
