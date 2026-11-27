package app

import tea "charm.land/bubbletea/v2"

// overlay is a view open on top of the panes, such as help. While one is
// open it is drawn instead of the panes and takes every key press, so no key
// acts on the panes underneath.
type overlay interface {
	// update handles a key press other than Esc and returns the overlay to
	// keep open, or nil to close it.
	update(key tea.KeyPressMsg) (overlay, tea.Cmd)
	// view renders the overlay.
	view() string
}

// updateOverlay passes key to the open overlay. Esc closes whatever overlay
// is open, before the overlay sees it, so there is always one way back.
// Closing an overlay leaves focus and selection as they were when it opened.
func (m Model) updateOverlay(key tea.KeyPressMsg) (Model, tea.Cmd) {
	if key.String() == "esc" {
		m.overlay = nil
		return m, nil
	}
	var cmd tea.Cmd
	m.overlay, cmd = m.overlay.update(key)
	return m, cmd
}
