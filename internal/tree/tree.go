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

// Filters are the view filters that decide which Issues are visible.
type Filters struct {
	// ShowClosed makes Closed Issues visible; they are hidden by default.
	ShowClosed bool
}

// visible reports whether issue passes f on its own, ignoring descendants.
func (f Filters) visible(issue beads.Issue) bool {
	return f.ShowClosed || !issue.Closed
}

// Epics returns the Epics pane's entries: every Top-level Epic ordered by id.
// A Top-level Epic is left out when it and all its descendants are hidden by f.
func Epics(snap beads.Snapshot, f Filters) []EpicEntry {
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
		anyVisible := f.visible(issue)
		for _, d := range descendants(children, issue.ID) {
			entry.Total++
			if d.Closed {
				entry.Closed++
			}
			anyVisible = anyVisible || f.visible(d)
		}
		if anyVisible {
			entries = append(entries, entry)
		}
	}
	slices.SortFunc(entries, func(a, b EpicEntry) int { return cmp.Compare(a.Epic.ID, b.Epic.ID) })

	noEpic := EpicEntry{NoEpic: true}
	anyVisible := false
	for _, issue := range noEpicIssues(snap) {
		noEpic.Total++
		if issue.Closed {
			noEpic.Closed++
		}
		anyVisible = anyVisible || f.visible(issue)
	}
	if anyVisible {
		entries = append(entries, noEpic)
	}
	return entries
}

// noEpicIssues returns the Issues that are neither an Epic nor beneath one.
func noEpicIssues(snap beads.Snapshot) []beads.Issue {
	byID := make(map[string]beads.Issue, len(snap.Issues))
	for _, issue := range snap.Issues {
		byID[issue.ID] = issue
	}
	underEpic := func(issue beads.Issue) bool {
		// seen guards against a parent cycle in a damaged database.
		seen := map[string]bool{}
		for id := issue.Parent; id != "" && !seen[id]; id = byID[id].Parent {
			seen[id] = true
			if byID[id].IsEpic() {
				return true
			}
		}
		return false
	}
	var out []beads.Issue
	for _, issue := range snap.Issues {
		if !issue.IsEpic() && !underEpic(issue) {
			out = append(out, issue)
		}
	}
	return out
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
