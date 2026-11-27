package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// assigneePicker is the picker A opens on an Issue: unassignedEntry, then
// every Assignee in the snapshot and every Agent in the catalogue. Typed
// text narrows the entries by fuzzy match; up and down (or ctrl-p and
// ctrl-n) move the cursor, and Enter assigns the entry under it, or the text
// typed when no entry matches. Esc closes it without a write.
type assigneePicker struct {
	// id is the Issue being assigned.
	id      string
	entries []pickerEntry
	query   string
	// cursor is the index of the entry under the cursor among those
	// matching query.
	cursor int
}

// pickerEntry is one entry in the Assignee picker: a name, which is an
// Agent's when agent is set, or unassignedEntry when unassign is set.
type pickerEntry struct {
	name     string
	agent    bool
	unassign bool
}

// unassignedEntry is the picker's first entry, which clears the Assignee.
const unassignedEntry = "unassigned"

// assigneePicked carries the Issue and the entry picked for it.
type assigneePicked struct {
	id    string
	entry pickerEntry
}

// openAssigneePicker opens the Assignee picker on the Issue under the
// cursor. It does nothing on the No-epic Issues entry, which is not an
// Issue.
func (m Model) openAssigneePicker() Model {
	entry, ok := m.cursorEntry()
	if !ok || entry.NoEpic {
		return m
	}
	names := m.catalogue.Names()
	for _, issue := range m.snapshot.Issues {
		if issue.Assignee != "" {
			names = append(names, issue.Assignee)
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
	})
	entries := []pickerEntry{{name: unassignedEntry, unassign: true}}
	for _, name := range slices.Compact(names) {
		entries = append(entries, pickerEntry{name: name, agent: m.catalogue.Has(name)})
	}
	m.overlay = assigneePicker{id: entry.Issue.ID, entries: entries}
	return m
}

// assign writes the picked entry as the Issue's Assignee.
func (m Model) assign(picked assigneePicked) tea.Cmd {
	id, name := picked.id, picked.entry.name
	if picked.entry.unassign {
		return m.write(id+" unassigned", func(ctx context.Context) error {
			return m.gateway.Unassign(ctx, id)
		})
	}
	return m.write(fmt.Sprintf("%s assigned to %s", id, name), func(ctx context.Context) error {
		return m.gateway.Assign(ctx, id, name)
	})
}

// matches returns the entries matching the typed text, in the picker's
// order. A name matches by fuzzy match. unassignedEntry matches only while
// the text begins it, ignoring case: a new name, which Enter assigns as
// typed, often fuzzy-matches "unassigned", and Enter must not unassign
// instead.
func (p assigneePicker) matches() []pickerEntry {
	return slices.DeleteFunc(slices.Clone(p.entries), func(e pickerEntry) bool {
		if e.unassign {
			return !strings.HasPrefix(e.name, strings.ToLower(p.query))
		}
		return !fuzzyMatch(e.name, p.query)
	})
}

// fuzzyMatch reports whether the characters of query appear in name in
// order, ignoring case.
func fuzzyMatch(name, query string) bool {
	rest := []rune(strings.ToLower(name))
	for _, r := range strings.ToLower(query) {
		i := slices.Index(rest, r)
		if i < 0 {
			return false
		}
		rest = rest[i+1:]
	}
	return true
}

func (p assigneePicker) update(pr press, sz size) (overlay, tea.Cmd) {
	matches := p.matches()
	switch pr.key {
	case "enter":
		picked := assigneePicked{id: p.id}
		switch {
		case len(matches) > 0:
			picked.entry = matches[p.cursor]
		case strings.TrimSpace(p.query) != "":
			picked.entry = pickerEntry{name: strings.TrimSpace(p.query)}
		default:
			return nil, nil
		}
		return nil, func() tea.Msg { return picked }
	case "down", "ctrl+n":
		p.cursor = min(p.cursor+1, max(len(matches)-1, 0))
	case "up", "ctrl+p":
		p.cursor = max(p.cursor-1, 0)
	case "backspace":
		runes := []rune(p.query)
		p.query, p.cursor = string(runes[:max(len(runes)-1, 0)]), 0
	default:
		if text := typedText(pr.key); text != "" {
			p.query, p.cursor = p.query+text, 0
		}
	}
	return p, nil
}

// typedText returns the text a key press types, or "" for a key that types
// none, such as enter or ctrl+n.
func typedText(key string) string {
	if key == "space" {
		return " "
	}
	if len([]rune(key)) == 1 {
		return key
	}
	return ""
}

func (p assigneePicker) view(sz size) string {
	inner := max(sz.width-boxStyle.GetHorizontalFrameSize(), 1)
	lines := []string{
		headingStyle.Render("Assign " + p.id + " to"),
		"> " + p.query + textCursor,
	}
	matches := p.matches()
	if len(matches) == 0 {
		lines = append(lines, unassignedStyle.Render(fmt.Sprintf("Enter assigns %q", strings.TrimSpace(p.query))))
	}
	// Show the rows that fit, scrolled just enough to keep the cursor in view.
	rows := max(sz.height-4, 1)
	first := max(p.cursor-rows+1, 0)
	for i := first; i < min(first+rows, len(matches)); i++ {
		marker, style := rowMarker(i == p.cursor)
		lines = append(lines, style.Render(marker)+matches[i].render(style))
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, inner, "…")
	}
	return boxStyle.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}

// render draws the entry in base: an Agent in agentStyle and marked as one,
// and unassignedEntry set apart from a name.
func (e pickerEntry) render(base lipgloss.Style) string {
	switch {
	case e.unassign:
		return base.Inherit(unassignedStyle).Render(e.name)
	case e.agent:
		return base.Inherit(agentStyle).Render(e.name) + base.Render("  ") + base.Inherit(agentTagStyle).Render("agent")
	}
	return base.Render(e.name)
}

var (
	// agentStyle sets an Agent apart from a person, in Issue rows and in the
	// picker, in a colour no status uses.
	agentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")) // bright cyan
	// agentTagStyle draws the tag marking an Agent in the picker.
	agentTagStyle = lipgloss.NewStyle().Faint(true)
)
