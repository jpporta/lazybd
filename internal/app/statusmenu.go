package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jpporta/lazybd/internal/beads"
)

// statusMenu is a menu of statuses: f opens it to pick the status filter,
// and t to pick the status of the Issue under the cursor. It lists anyStatus
// when it offers it, then each status the repository offers. The motion
// keys move its cursor and Enter picks the entry under it; Esc closes it
// with nothing picked.
type statusMenu struct {
	title    string
	statuses []beads.Status
	// th is the theme the menu is drawn in.
	th theme
	// any is set when the menu offers anyStatus as its first entry.
	any bool
	// cursor is the index of the entry under the cursor among the entries
	// listed.
	cursor int
	// pick returns the command for the status picked, "" being anyStatus.
	pick func(status string) tea.Cmd
}

// anyStatus is the status filter menu's first entry, which clears the
// status filter.
const anyStatus = "any status"

// statusPicked carries the status picked in the status filter menu, or ""
// for anyStatus.
type statusPicked struct {
	status string
}

// newStatusMenu returns the status filter menu listing statuses, drawn in
// th, with its cursor on current, the status filter in force ("" for none).
func newStatusMenu(statuses []beads.Status, current string, th theme) statusMenu {
	menu := statusMenu{title: "Show only one status", statuses: statuses, th: th, any: true, pick: func(status string) tea.Cmd {
		return func() tea.Msg { return statusPicked{status: status} }
	}}
	return menu.at(current)
}

// at returns the menu with its cursor on status, or as it is when status is
// not listed.
func (s statusMenu) at(status string) statusMenu {
	for i, st := range s.statuses {
		if st.Name == status {
			s.cursor = i + s.first()
		}
	}
	return s
}

// first returns the index among the entries of the first status listed.
func (s statusMenu) first() int {
	if s.any {
		return 1
	}
	return 0
}

func (s statusMenu) update(p press, sz size) (overlay, tea.Cmd) {
	last := len(s.statuses) + s.first() - 1
	if p.key == "enter" {
		if last < 0 {
			return nil, nil
		}
		picked := ""
		if i := s.cursor - s.first(); i >= 0 {
			picked = s.statuses[i].Name
		}
		return nil, s.pick(picked)
	}
	if to, ok := motion(p, s.cursor, last, max(boxRows(sz, 1)/2, 1)); ok {
		s.cursor = max(min(to, last), 0)
	}
	return s, nil
}

func (s statusMenu) view(sz size) string {
	var entries []string
	if s.any {
		entries = append(entries, anyStatus)
	}
	for _, st := range s.statuses {
		icon := st.Icon
		if icon == "" {
			icon = " "
		}
		entries = append(entries, s.th.status(st.Name, lipgloss.NewStyle()).Render(icon)+" "+st.Name)
	}
	lines := []string{s.th.heading.Render(s.title)}
	from, to := scrolled(s.cursor, boxRows(sz, len(lines)), len(entries))
	for i := from; i < to; i++ {
		marker, style := s.th.rowMarker(i == s.cursor)
		lines = append(lines, style.Render(marker)+entries[i])
	}
	return s.th.boxed(sz, lines...)
}
