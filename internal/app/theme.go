package app

import (
	"charm.land/lipgloss/v2"

	"github.com/jpporta/lazybd/internal/config"
)

// theme is the style of each part of the screen, derived from the Config's
// colours.
type theme struct {
	// heading draws headings.
	heading lipgloss.Style
	// statusLine draws the status line.
	statusLine lipgloss.Style
	// selected draws the row under the cursor.
	selected lipgloss.Style
	// unassigned sets "unassigned" apart from a name.
	unassigned lipgloss.Style
	// agent sets an Agent apart from a person, in Issue rows and in the
	// picker.
	agent lipgloss.Style
	// failure draws a failure's message and the config file's warnings.
	failure lipgloss.Style
	// secondary draws secondary text, such as field names and the tag
	// marking an Agent in the picker.
	secondary lipgloss.Style
	// box draws the box every overlay is drawn in.
	box lipgloss.Style
	// border draws the border between columns.
	border lipgloss.Style
	// statuses are the colours of the statuses that have one.
	statuses map[string]config.Colour
}

// newTheme returns the theme drawing in the colours of t. A role with no
// colour keeps its look without one: faint for the status line, unassigned
// and secondary text, and reverse video for the row under the cursor.
func newTheme(t config.Theme) theme {
	th := theme{
		heading:    coloured(lipgloss.NewStyle().Bold(true), t.Heading),
		statusLine: colouredOrFaint(lipgloss.NewStyle(), t.StatusLine),
		selected:   lipgloss.NewStyle().Bold(true).Reverse(true),
		unassigned: colouredOrFaint(lipgloss.NewStyle().Italic(true), t.Unassigned),
		agent:      coloured(lipgloss.NewStyle(), t.Agent),
		failure:    coloured(lipgloss.NewStyle(), t.Failure),
		secondary:  colouredOrFaint(lipgloss.NewStyle(), t.Secondary),
		box:        boxFrame(),
		border:     coloured(lipgloss.NewStyle(), t.Border),
		statuses:   t.Status,
	}
	if t.Cursor.HasColour() {
		th.selected = coloured(lipgloss.NewStyle().Bold(true), t.Cursor.Foreground)
		if t.Cursor.Background != "" {
			th.selected = th.selected.Background(lipgloss.Color(string(t.Cursor.Background)))
		}
	}
	if t.Border != "" {
		th.box = th.box.BorderForeground(lipgloss.Color(string(t.Border)))
	}
	return th
}

// coloured returns style in colour c, or style itself when c is no colour.
func coloured(style lipgloss.Style, c config.Colour) lipgloss.Style {
	if c == "" {
		return style
	}
	return style.Foreground(lipgloss.Color(string(c)))
}

// colouredOrFaint returns style in colour c, or faint when c is no colour:
// a colour replaces faintness, which would dim it.
func colouredOrFaint(style lipgloss.Style, c config.Colour) lipgloss.Style {
	if c == "" {
		return style.Faint(true)
	}
	return coloured(style, c)
}

// boxFrame returns the box every overlay is drawn in, before the theme
// colours its border. Its frame decides an overlay's layout, which no
// colour changes.
func boxFrame() lipgloss.Style {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
}

// status returns base in status's colour, or base itself for a status with
// no colour.
func (th theme) status(status string, base lipgloss.Style) lipgloss.Style {
	return coloured(base, th.statuses[status])
}

// rowMarker returns the marker that starts a row and the style the row is
// drawn in: the row under the cursor is marked and highlighted.
func (th theme) rowMarker(selected bool) (marker string, style lipgloss.Style) {
	if selected {
		return "▸ ", th.selected
	}
	return "  ", lipgloss.NewStyle()
}

// theme returns the theme of the current Config.
func (m Model) theme() theme {
	return newTheme(m.config.Theme)
}
