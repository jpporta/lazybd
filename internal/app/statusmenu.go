package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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

// newStatusMenu returns the status filter menu listing statuses, with its
// cursor on current, the status filter in force ("" for none).
func newStatusMenu(statuses []beads.Status, current string) statusMenu {
	menu := statusMenu{title: "Show only one status", statuses: statuses, any: true, pick: func(status string) tea.Cmd {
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
	if to, ok := motion(p, s.cursor, last, max(menuRows(sz)/2, 1)); ok {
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
		entries = append(entries, statusStyle(st.Name, lipgloss.NewStyle()).Render(icon)+" "+st.Name)
	}
	// Show the rows that fit, scrolled just enough to keep the cursor in view.
	rows := menuRows(sz)
	first := max(s.cursor-rows+1, 0)
	inner := max(sz.width-boxStyle.GetHorizontalFrameSize(), 1)
	lines := []string{ansi.Truncate(headingStyle.Render(s.title), inner, "…")}
	for i := first; i < min(first+rows, len(entries)); i++ {
		marker, style := rowMarker(i == s.cursor)
		lines = append(lines, ansi.Truncate(style.Render(marker)+entries[i], inner, "…"))
	}
	return boxStyle.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}

// menuRows returns how many entries the status menu shows in a terminal of
// size sz: the rows left below its border and title. It is at least one.
func menuRows(sz size) int {
	return max(sz.height-3, 1)
}
