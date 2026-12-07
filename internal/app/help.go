package app

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/config"
)

// helpOverlay lists every key binding in a box. Esc or ? closes it. When
// the list is taller than the terminal, the motion keys scroll it.
type helpOverlay struct {
	// bindings are the lines listing the key bindings.
	bindings []string
	// warnings are the mistakes in the config file, listed above them.
	warnings []config.Warning
	// th is the theme help is drawn in.
	th theme
	// offset is the index in lines of the first line shown.
	offset int
}

// newHelp returns the help overlay, drawn in th, listing warnings, the
// mistakes in the config file, and the keys bound in keys.
func newHelp(keys keyMap, warnings []config.Warning, th theme) helpOverlay {
	return helpOverlay{bindings: helpLines(keys, th), warnings: warnings, th: th}
}

func (h helpOverlay) update(p press, sz size) (overlay, tea.Cmd) {
	if p.is(actHelp) {
		return nil, nil
	}
	rows, lines := helpRows(sz), h.lines(sz)
	if to, ok := motion(p, h.offset, len(lines), max(rows/2, 1)); ok {
		h.offset = clampHelpOffset(to, rows, len(lines))
	}
	return h, nil
}

func (h helpOverlay) view(sz size) string {
	rows, lines := helpRows(sz), h.lines(sz)
	title := "Help"
	if rows < len(lines) {
		title += " · j/k scroll"
	}
	offset := clampHelpOffset(h.offset, rows, len(lines))
	shown := lines[offset:min(offset+rows, len(lines))]
	return h.th.boxed(sz, append([]string{h.th.heading.Render(title)}, shown...)...)
}

// lines returns the lines the help box lists below its title in a terminal
// of size sz: the config file's warnings, then the key bindings.
func (h helpOverlay) lines(sz size) []string {
	return append(h.th.warningLines(h.warnings, innerWidth(sz)), h.bindings...)
}

// helpRows returns how many lines the help box shows in a terminal of size
// sz: the rows left below its border and title.
func helpRows(sz size) int {
	return boxRows(sz, 1)
}

// clampHelpOffset returns offset, or the nearest offset that shows rows
// lines without running past the end of the n lines help lists.
func clampHelpOffset(offset, rows, n int) int {
	return max(min(offset, n-rows), 0)
}

// helpLine is one line of the help box: a key and what it does.
type helpLine struct {
	key, does string
}

// helpLines returns the lines the help box lists below its title: each
// group of the action table under its heading, a line for every key bound
// in keys, then how to close help. A key bound to several actions of one
// group, such as - for go up and back, has one line saying what each does.
func helpLines(keys keyMap, th theme) []string {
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
		lines = append(lines, "", th.heading.Render(group.heading))
		for _, l := range groups[i] {
			lines = append(lines, fmt.Sprintf("  %-*s  %s", width, l.key, l.does))
		}
	}
	return append(lines, "", "Esc or ? closes help")
}
