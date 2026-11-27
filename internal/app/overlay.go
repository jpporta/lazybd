package app

import tea "charm.land/bubbletea/v2"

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

// updateOverlay passes p to the open overlay. Esc closes whatever overlay is
// open, before the overlay sees it, so there is always one way back. Closing
// an overlay leaves the view underneath as it was when it opened.
func (m Model) updateOverlay(p press) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if p.key == "esc" {
		m.overlay = nil
	} else {
		m.overlay, cmd = m.overlay.update(p, m.size())
	}
	if m.overlay == nil {
		// A g pressed just before closing does not complete gg in the view
		// underneath.
		m.pendingG = false
	}
	return m, cmd
}
