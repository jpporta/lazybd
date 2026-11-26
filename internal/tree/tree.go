// Package tree turns a beads Snapshot and the active filters into what the
// panes show. It is pure logic: no bd, no rendering.
package tree

import (
	"cmp"
	"slices"

	"github.com/jpporta/lazybd/internal/beads"
)

// EpicEntry is one entry of the Epics pane: a Top-level Epic, or the
// "(no epic)" bucket of No-epic Issues.
type EpicEntry struct {
	// Epic is the Top-level Epic; zero for the "(no epic)" bucket.
	Epic beads.Issue
	// NoEpic marks the "(no epic)" bucket.
	NoEpic bool
	// Closed and Total count the entry's descendants (for the bucket, its
	// No-epic Issues) at every depth, Closed ones included.
	Closed, Total int
}

// Epics returns the Epics pane's entries: every Top-level Epic ordered by id.
func Epics(snap beads.Snapshot) []EpicEntry {
	children := map[string][]beads.Issue{}
	for _, issue := range snap.Issues {
		if issue.Parent != "" {
			children[issue.Parent] = append(children[issue.Parent], issue)
		}
	}

	var entries []EpicEntry
	for _, issue := range snap.Issues {
		if !issue.IsEpic() || issue.Parent != "" {
			continue
		}
		entry := EpicEntry{Epic: issue}
		for _, d := range descendants(children, issue.ID) {
			entry.Total++
			if d.Closed {
				entry.Closed++
			}
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(a, b EpicEntry) int { return cmp.Compare(a.Epic.ID, b.Epic.ID) })
	return entries
}

// descendants returns every Issue beneath id, at every depth.
func descendants(children map[string][]beads.Issue, id string) []beads.Issue {
	var out []beads.Issue
	for _, child := range children[id] {
		out = append(out, child)
		out = append(out, descendants(children, child.ID)...)
	}
	return out
}
