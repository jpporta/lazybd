// Package tree turns a beads Snapshot into what the panes show. It is pure
// logic: no bd, no rendering.
package tree

import (
	"cmp"
	"slices"

	"github.com/jpporta/lazybd/internal/beads"
)

// EpicEntry is one entry of the Epics pane: a Top-level Epic, or the
// No-epic Issues entry, listed as "(no epic)".
type EpicEntry struct {
	// Epic is the Top-level Epic; zero for the No-epic Issues entry.
	Epic beads.Issue
	// NoEpic marks the No-epic Issues entry.
	NoEpic bool
	// Closed and Total count the entry's descendants (for the No-epic Issues
	// entry, the No-epic Issues themselves) at every depth, Closed ones
	// included.
	Closed, Total int
}

// Epics returns the Epics pane's entries: every Top-level Epic ordered by id.
// Closed Issues are hidden, so a Top-level Epic is left out when it and all its
// descendants are Closed.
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
		entry.Closed, entry.Total = progress(descendants(children, issue.ID))
		if !issue.Closed || entry.Closed < entry.Total {
			entries = append(entries, entry)
		}
	}
	slices.SortFunc(entries, func(a, b EpicEntry) int { return cmp.Compare(a.Epic.ID, b.Epic.ID) })

	noEpic := EpicEntry{NoEpic: true}
	noEpic.Closed, noEpic.Total = progress(noEpicIssues(snap))
	if noEpic.Closed < noEpic.Total {
		entries = append(entries, noEpic)
	}
	return entries
}

// progress counts how many of issues are Closed out of the total. Fewer Closed
// than total means at least one of them is visible.
func progress(issues []beads.Issue) (closed, total int) {
	for _, issue := range issues {
		if issue.Closed {
			closed++
		}
	}
	return closed, len(issues)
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
