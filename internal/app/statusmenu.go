package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/beads"
)

// statusMenu is the menu f opens: anyStatus, then each status the repository
// offers. The motion keys move its cursor and Enter picks the entry under it;
// Esc closes it with the filter unchanged.
type statusMenu struct {
	statuses []beads.Status
	// cursor is the index of the entry under the cursor, 0 being anyStatus
	// and i the status at statuses[i-1].
	cursor int
}

// anyStatus is the menu's first entry, which clears the status filter.
const anyStatus = "any status"

// statusPicked carries the status picked in the status menu, or "" for
// anyStatus.
type statusPicked struct {
	status string
}

// newStatusMenu returns the menu listing statuses, with its cursor on
// current, the status filter in force ("" for none).
func newStatusMenu(statuses []beads.Status, current string) statusMenu {
	menu := statusMenu{statuses: statuses}
	for i, s := range statuses {
		if s.Name == current {
			menu.cursor = i + 1
		}
	}
	return menu
}

func (s statusMenu) update(p press, sz size) (overlay, tea.Cmd) {
	if p.key == "enter" {
		picked := statusPicked{}
		if s.cursor > 0 {
			picked.status = s.statuses[s.cursor-1].Name
		}
		return nil, func() tea.Msg { return picked }
	}
	if to, ok := motion(p, s.cursor, len(s.statuses), max(menuRows(sz)/2, 1)); ok {
		s.cursor = max(min(to, len(s.statuses)), 0)
	}
	return s, nil
}

func (s statusMenu) view(sz size) string {
	entries := []string{anyStatus}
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
	lines := []string{ansi.Truncate(headingStyle.Render("Show only one status"), inner, "…")}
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
