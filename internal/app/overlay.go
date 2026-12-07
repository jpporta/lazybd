package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/config"
)

// overlay is a view open on top of the listing or detail page, such as help.
// While one is open it is drawn instead of the view underneath and takes
// every key press, so no key acts on that view.
type overlay interface {
	// update handles a key press other than Esc, given the terminal's size,
	// and returns the overlay to keep open, or nil to close it.
	update(p press, sz size) (overlay, tea.Cmd)
	// view renders the overlay to fit a terminal of size sz.
	view(sz size) string
}

// textInput is an overlay that takes typed text, such as the Assignee
// picker. A key that types text is typed into it rather than closing it.
type textInput interface {
	takesText()
}

// updateOverlay passes p to the open overlay. Esc, whatever is bound, and
// close_overlay close whatever overlay is open, before the overlay sees the
// press, so there is always one way back; a close_overlay key that types
// text is typed into an overlay that takes text instead. Closing an overlay
// leaves the view underneath as it was when it opened.
func (m Model) updateOverlay(p press) (Model, tea.Cmd) {
	var cmd tea.Cmd
	_, typing := m.overlay.(textInput)
	if p.key == "esc" || p.is(config.CloseOverlayAction) && (!typing || p.text == "") {
		m.overlay = nil
	} else {
		m.overlay, cmd = m.overlay.update(p, m.size())
	}
	if m.overlay == nil {
		// A key pressed just before closing does not complete a doubled key
		// such as gg in the view underneath.
		m.pending = ""
	}
	return m, cmd
}

// boxed draws lines in the box every overlay is drawn in, as wide as a
// terminal of size sz allows, each line cut to the box's inner width.
func (th theme) boxed(sz size, lines ...string) string {
	inner := innerWidth(sz)
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, inner, "…")
	}
	return th.box.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}

// innerWidth returns the columns inside an overlay's box, within its border
// and padding, in a terminal of size sz. It is at least one.
func innerWidth(sz size) int {
	return max(sz.width-boxFrame().GetHorizontalFrameSize(), 1)
}

// boxRows returns how many rows an overlay's box has for its scrolled rows
// in a terminal of size sz, below its border and the heading lines above
// them. It is at least one.
func boxRows(sz size, heading int) int {
	return max(sz.height-boxFrame().GetVerticalFrameSize()-heading, 1)
}

// scrolled returns the indexes [from, to) of the n rows shown in a window of
// rows rows, scrolled just enough to keep the row at cursor in view.
func scrolled(cursor, rows, n int) (from, to int) {
	from = max(cursor-rows+1, 0)
	return from, min(from+rows, n)
}

// dropLastRune returns text without its last character, as backspace leaves
// typed text.
func dropLastRune(text string) string {
	runes := []rune(text)
	return string(runes[:max(len(runes)-1, 0)])
}
