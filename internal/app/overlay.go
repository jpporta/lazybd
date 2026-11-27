package app

import tea "charm.land/bubbletea/v2"

// overlay is a view open on top of the listing or detail page, such as help.
// While one is open it is drawn instead of the view underneath and takes
// every key press, so no key acts on that view.
type overlay interface {
	// update handles a key press other than Esc, given whether it completes
	// gg and the terminal's size, and returns the overlay to keep open, or nil
	// to close it.
	update(key tea.KeyPressMsg, gg bool, sz size) (overlay, tea.Cmd)
	// view renders the overlay to fit a terminal of size sz.
	view(sz size) string
}

// updateOverlay passes key, and whether it completes gg, to the open overlay. Esc closes whatever overlay
// is open, before the overlay sees it, so there is always one way back.
// Closing an overlay leaves the view underneath as it was when it opened.
func (m Model) updateOverlay(key tea.KeyPressMsg, gg bool) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if key.String() == "esc" {
		m.overlay = nil
	} else {
		m.overlay, cmd = m.overlay.update(key, gg, m.size())
	}
	if m.overlay == nil {
		// A g pressed just before closing does not complete gg in the view
		// underneath.
		m.pendingG = false
	}
	return m, cmd
}
