// Package tree turns a beads Snapshot into the listings lazybd shows. It is
// pure logic: no bd, no rendering.
package tree

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/jpporta/lazybd/internal/beads"
)

// Entry is one row of a listing: an Issue, or, at the top level, the No-epic
// Issues entry, listed as "(no epic)".
type Entry struct {
	// Issue is the entry's Issue; zero for the No-epic Issues entry.
	Issue beads.Issue
	// NoEpic marks the No-epic Issues entry.
	NoEpic bool
	// Drillable reports whether drilling into the entry lists anything: some
	// Issue beneath it is not Closed. An entry whose Children are all Closed
	// is not Drillable.
	Drillable bool
	// Closed and Total count the entry's descendants (for the No-epic Issues
	// entry, the No-epic Issues themselves) at every depth, Closed ones
	// included.
	Closed, Total int
}

// Top returns the top-level listing: every Top-level Epic ordered by id (see
// compareIDs), then the No-epic Issues entry. Closed Issues are hidden, so a
// Top-level Epic is left out when it and all its descendants are Closed, and
// the No-epic Issues entry when every No-epic Issue is.
func Top(snap beads.Snapshot) []Entry {
	children := childrenByParent(snap)
	var entries []Entry
	for _, issue := range snap.Issues {
		if issue.IsEpic() && issue.Parent == "" {
			if entry, visible := newEntry(children, issue); visible {
				entries = append(entries, entry)
			}
		}
	}
	slices.SortFunc(entries, func(a, b Entry) int { return byID(a.Issue, b.Issue) })

	noEpic := Entry{NoEpic: true}
	noEpic.Closed, noEpic.Total = progress(noEpicIssues(snap))
	if noEpic.Closed < noEpic.Total {
		// An Issue that is not Closed is listed, or its top-level ancestor is.
		noEpic.Drillable = true
		entries = append(entries, noEpic)
	}
	return entries
}

// Children returns the listing beneath parent: its Children, or for the
// No-epic Issues entry the No-epic Issues without a parent, ordered by id
// (see compareIDs). Closed Issues are hidden, except a Closed Issue with a
// descendant that is not Closed, so no Issue is unreachable.
func Children(snap beads.Snapshot, parent Entry) []Entry {
	children := childrenByParent(snap)
	var issues []beads.Issue
	if parent.NoEpic {
		for _, issue := range noEpicIssues(snap) {
			if issue.Parent == "" {
				issues = append(issues, issue)
			}
		}
		slices.SortFunc(issues, byID)
	} else {
		issues = children[parent.Issue.ID]
	}

	var entries []Entry
	for _, issue := range issues {
		if entry, visible := newEntry(children, issue); visible {
			entries = append(entries, entry)
		}
	}
	return entries
}

// newEntry returns issue's entry and whether it is visible: not Closed, or
// with a descendant that is not Closed.
func newEntry(children map[string][]beads.Issue, issue beads.Issue) (entry Entry, visible bool) {
	entry = Entry{Issue: issue}
	entry.Closed, entry.Total = progress(descendants(children, issue.ID))
	entry.Drillable = entry.Closed < entry.Total
	return entry, !issue.Closed || entry.Drillable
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
