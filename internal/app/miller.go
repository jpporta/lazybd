package app

import (
	"slices"

	"charm.land/lipgloss/v2"

	"github.com/jpporta/lazybd/internal/config"
	"github.com/jpporta/lazybd/internal/tree"
)

// millerWidths returns the columns the parent column, the listing and the
// detail column take in a terminal width columns wide, one column being
// left for each of the two borders between them. The detail column takes
// the configured share of the width, as in the panel layout, and the parent
// column a third of the rest, so that the listing keeps most of the room.
func (m Model) millerWidths(width int) (parent, listing, detail int) {
	rest, detail := m.panelWidths(width)
	rest = max(rest-1, 0)
	parent = rest / 3
	return parent, rest - parent, detail
}

// millerBox renders into box the miller layout's three columns, with a
// border between each: the parent column, the listing and the detail
// column, which is on the right whatever detail_position says.
func (m Model) millerBox(box size) []string {
	parentWidth, listingWidth, detailWidth := m.millerWidths(box.width)
	return m.besideEachOther(
		columnLines{lines: m.parentBox(size{width: parentWidth, height: box.height}), width: parentWidth},
		columnLines{lines: m.listingBox(size{width: listingWidth, height: box.height}), width: listingWidth},
		columnLines{lines: m.detailColumnBox(size{width: detailWidth, height: box.height}, config.Right), width: detailWidth},
	)
}

// parentBox renders into box the parent column: the listing of the level
// above the current one, with the same filters, shown without a cursor and
// with the entry drilled into marked and scrolled into view. At the top
// level there is no level above, and the column is blank.
func (m Model) parentBox(box size) []string {
	if len(m.path) == 0 {
		return filled(nil, box)
	}
	depth := len(m.path) - 1
	rows, up := m.listingAt(depth), m.path[depth]
	drilled := slices.IndexFunc(rows, func(e tree.Entry) bool { return sameEntry(e, up.entry) })
	// Start from where the level was left, then scroll just enough to show
	// the entry drilled into, which reloads since may have moved.
	offset := up.offset
	if drilled >= 0 {
		offset = max(min(offset, drilled), drilled-box.height+1)
	}
	offset = max(min(offset, len(rows)-box.height), 0)
	th := m.theme()
	return th.rowsBox(rows, offset, box, depth == 0, m.catalogue, func(i int) (string, lipgloss.Style) {
		return th.parentMarker(i == drilled)
	})
}

// parentMarker returns the marker that starts a row of the parent column
// and the style the row is drawn in: the entry drilled into is marked, but
// not highlighted as the row under the cursor is.
func (th theme) parentMarker(drilled bool) (marker string, style lipgloss.Style) {
	if drilled {
		return "▹ ", lipgloss.NewStyle().Bold(true)
	}
	return "  ", lipgloss.NewStyle()
}
