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
	// Issue beneath it passes the Filter. An entry whose Children are all
	// hidden is not Drillable.
	Drillable bool
	// Closed and Total count the entry's descendants (for the No-epic Issues
	// entry, the No-epic Issues themselves) at every depth, Closed ones
	// included.
	Closed, Total int
}

// Filter decides which Issues a listing shows. The zero Filter hides Closed
// Issues and nothing else.
type Filter struct {
	// ShowClosed shows Closed Issues too.
	ShowClosed bool
	// Text, when not empty, shows only the Issues whose id or title contains
	// it, ignoring case.
	Text string
	// Ready shows only Ready Issues.
	Ready bool
	// Mine shows only the Issues assigned to Me; none while Me is "".
	Mine bool
	// Me is the exact Assignee string Mine compares against.
	Me string
	// Status, when not empty, shows only the Issues with that status.
	Status string
}

// passes reports whether issue passes every part of f.
func (f Filter) passes(issue beads.Issue) bool {
	switch {
	case issue.Closed && !f.ShowClosed,
		f.Ready && !issue.Ready,
		f.Mine && (f.Me == "" || issue.Assignee != f.Me),
		f.Status != "" && issue.Status != f.Status:
		return false
	}
	text := strings.ToLower(f.Text)
	return strings.Contains(strings.ToLower(issue.ID), text) ||
		strings.Contains(strings.ToLower(issue.Title), text)
}

// Top returns the top-level listing under filter: every Top-level Epic
// ordered by id (see compareIDs), then the No-epic Issues entry. A Top-level
// Epic is left out when neither it nor any of its descendants passes filter,
// and the No-epic Issues entry when no No-epic Issue does.
func Top(snap beads.Snapshot, filter Filter) []Entry {
	children := childrenByParent(snap)
	var entries []Entry
	for _, issue := range snap.Issues {
		if issue.IsEpic() && issue.Parent == "" {
			if entry, visible := newEntry(children, issue, filter); visible {
				entries = append(entries, entry)
			}
		}
	}
	slices.SortFunc(entries, func(a, b Entry) int { return byID(a.Issue, b.Issue) })

	issues := noEpicIssues(snap)
	noEpic := Entry{NoEpic: true}
	noEpic.Closed, noEpic.Total = progress(issues)
	// An Issue that passes is listed, or its top-level ancestor is.
	if slices.ContainsFunc(issues, filter.passes) {
		noEpic.Drillable = true
		entries = append(entries, noEpic)
	}
	return entries
}

// Children returns the listing beneath parent under filter: its Children, or
// for the No-epic Issues entry the No-epic Issues without a parent, ordered
// by id (see compareIDs). An Issue that fails filter is hidden unless one of
// its descendants passes, so drilling in leads to every Issue that passes.
func Children(snap beads.Snapshot, parent Entry, filter Filter) []Entry {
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
		if entry, visible := newEntry(children, issue, filter); visible {
			entries = append(entries, entry)
		}
	}
	return entries
}

// newEntry returns issue's entry under filter and whether it is visible:
// passing filter, or with a descendant that does.
func newEntry(children map[string][]beads.Issue, issue beads.Issue, filter Filter) (entry Entry, visible bool) {
	entry = Entry{Issue: issue}
	below := descendants(children, issue.ID)
	entry.Closed, entry.Total = progress(below)
	entry.Drillable = slices.ContainsFunc(below, filter.passes)
	return entry, entry.Drillable || filter.passes(issue)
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

// progress counts how many of issues are Closed out of the total.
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
