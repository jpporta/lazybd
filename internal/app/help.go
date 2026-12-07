package app

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
)

// helpOverlay lists every key binding in a box. Esc or ? closes it. When
// the list is taller than the terminal, the motion keys scroll it.
type helpOverlay struct {
	// lines are the lines listed below the title.
	lines []string
	// offset is the index in lines of the first line shown.
	offset int
}

// newHelp returns the help overlay listing the keys bound in keys.
func newHelp(keys keyMap) helpOverlay {
	return helpOverlay{lines: helpLines(keys)}
}

func (h helpOverlay) update(p press, sz size) (overlay, tea.Cmd) {
	if p.is(actHelp) {
		return nil, nil
	}
	rows := helpRows(sz)
	if to, ok := motion(p, h.offset, len(h.lines), max(rows/2, 1)); ok {
		h.offset = h.clampOffset(to, rows)
	}
	return h, nil
}

func (h helpOverlay) view(sz size) string {
	rows := helpRows(sz)
	title := "Help"
	if rows < len(h.lines) {
		title += " · j/k scroll"
	}
	offset := h.clampOffset(h.offset, rows)
	shown := h.lines[offset:min(offset+rows, len(h.lines))]
	return boxed(sz, append([]string{headingStyle.Render(title)}, shown...)...)
}

// helpRows returns how many lines the help box shows in a terminal of size
// sz: the rows left below its border and title.
func helpRows(sz size) int {
	return boxRows(sz, 1)
}

// clampOffset returns offset, or the nearest offset that shows rows lines
// without running past the end of h's lines.
func (h helpOverlay) clampOffset(offset, rows int) int {
	return max(min(offset, len(h.lines)-rows), 0)
}

// helpLine is one line of the help box: a key and what it does.
type helpLine struct {
	key, does string
}

// helpLines returns the lines the help box lists below its title: each
// group of the action table under its heading, a line for every key bound
// in keys, then how to close help. A key bound to several actions of one
// group, such as - for go up and back, has one line saying what each does.
func helpLines(keys keyMap) []string {
	groups := make([][]helpLine, len(actionTable))
	width := 0
	for i, group := range actionTable {
		for _, a := range group.actions {
			for _, key := range keys[a.name] {
				label := keyLabel(key)
				width = max(width, len(label))
				if j := slices.IndexFunc(groups[i], func(l helpLine) bool { return l.key == label }); j >= 0 {
					groups[i][j].does += ", or " + a.does
					continue
				}
				groups[i] = append(groups[i], helpLine{label, a.does})
			}
		}
	}
	var lines []string
	for i, group := range actionTable {
		lines = append(lines, "", headingStyle.Render(group.heading))
		for _, l := range groups[i] {
			lines = append(lines, fmt.Sprintf("  %-*s  %s", width, l.key, l.does))
		}
	}
	return append(lines, "", "Esc or ? closes help")
}
