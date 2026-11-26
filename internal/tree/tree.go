// Package tree turns a beads Snapshot into what the panes show. It is pure
// logic: no bd, no rendering.
package tree

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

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

// Epics returns the Epics pane's entries: every Top-level Epic ordered by id
// (see compareIDs).
// Closed Issues are hidden, so a Top-level Epic is left out when it and all its
// descendants are Closed.
func Epics(snap beads.Snapshot) []EpicEntry {
	children := childrenByParent(snap)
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
	slices.SortFunc(entries, func(a, b EpicEntry) int { return byID(a.Epic, b.Epic) })

	noEpic := EpicEntry{NoEpic: true}
	noEpic.Closed, noEpic.Total = progress(noEpicIssues(snap))
	if noEpic.Closed < noEpic.Total {
		entries = append(entries, noEpic)
	}
	return entries
}

// Row is one row of the Issues pane.
type Row struct {
	Issue beads.Issue
	// Depth is how far beneath the pane's top level the Issue sits: 0 for a
	// Child of the selected Epic or a No-epic Issue without a parent.
	Depth int
}

// Issues returns the Issues pane's rows for entry: the descendants of its
// Epic, or the No-epic Issues, as a tree in depth-first order with siblings
// ordered by id (see compareIDs). Closed Issues are hidden, except a Closed Issue with a
// descendant that is not Closed, so no Issue appears without its ancestors.
func Issues(snap beads.Snapshot, entry EpicEntry) []Row {
	children := childrenByParent(snap)
	var roots []beads.Issue
	if entry.NoEpic {
		for _, issue := range noEpicIssues(snap) {
			if issue.Parent == "" {
				roots = append(roots, issue)
			}
		}
		slices.SortFunc(roots, byID)
	} else {
		roots = children[entry.Epic.ID]
	}

	var rows []Row
	var walk func(issues []beads.Issue, depth int)
	walk = func(issues []beads.Issue, depth int) {
		for _, issue := range issues {
			closed, total := progress(descendants(children, issue.ID))
			if issue.Closed && closed == total {
				continue
			}
			rows = append(rows, Row{Issue: issue, Depth: depth})
			walk(children[issue.ID], depth+1)
		}
	}
	walk(roots, 0)
	return rows
}

func byID(a, b beads.Issue) int { return compareIDs(a.ID, b.ID) }

// compareIDs orders Issue ids segment by segment, splitting at each ".", so
// Children's numbered ids sort by number: x.2 before x.10. Segments that are
// both numbers compare as numbers, any others as text, and an id sorts before
// the ids that extend it.
func compareIDs(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(as), len(bs)) {
		if c := compareSegments(as[i], bs[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(as), len(bs))
}

func compareSegments(a, b string) int {
	an, aErr := strconv.ParseUint(a, 10, 64)
	bn, bErr := strconv.ParseUint(b, 10, 64)
	if aErr == nil && bErr == nil {
		return cmp.Compare(an, bn)
	}
	return cmp.Compare(a, b)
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

// childrenByParent returns each Issue's Children, by the parent's id, ordered
// by id.
func childrenByParent(snap beads.Snapshot) map[string][]beads.Issue {
	children := map[string][]beads.Issue{}
	for _, issue := range snap.Issues {
		if issue.Parent != "" {
			children[issue.Parent] = append(children[issue.Parent], issue)
		}
	}
	for _, siblings := range children {
		slices.SortFunc(siblings, byID)
	}
	return children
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
