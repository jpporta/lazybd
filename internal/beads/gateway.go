// Package beads is lazybd's gateway to beads: it speaks in glossary terms and
// owns every bd flag and all decoding of bd's JSON. It reaches bd only through
// a bd.Runner.
package beads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jpporta/lazybd/internal/bd"
)

// Issue is one Issue in a Snapshot.
type Issue struct {
	ID     string
	Title  string
	Status string
	// StatusIcon is the symbol beads gives Status, or "" for a status the
	// repository does not define.
	StatusIcon string
	Type       string
	// Priority runs from 0, the most urgent, to 4.
	Priority int
	// Assignee is the Issue's one Assignee, or "" when it has none.
	Assignee string
	// Parent is the id of the Issue this one is a Child of, or "".
	Parent string
	// Closed reports whether Status is in beads' done category.
	Closed bool
}

// IsEpic reports whether the Issue is an Epic.
func (i Issue) IsEpic() bool { return i.Type == "epic" }

// Snapshot is every Issue in the repository, Closed ones included, in no
// particular order.
type Snapshot struct {
	Issues []Issue
}

// ErrCommandFailed means bd ran but exited with a non-zero status; the error
// text carries bd's own message.
var ErrCommandFailed = errors.New("bd command failed")

// ErrNoDatabase means bd ran but found no beads database from the directory it
// runs in; the error text carries bd's own message.
var ErrNoDatabase = errors.New("no beads database")

// noDatabaseMessage is what bd prints on standard error when it finds no
// beads database (bd 1.3.4).
const noDatabaseMessage = "no beads database found"

// Gateway reads and writes beads through a bd.Runner.
type Gateway struct {
	runner bd.Runner
}

// NewGateway returns a Gateway running bd through runner.
func NewGateway(runner bd.Runner) Gateway {
	return Gateway{runner: runner}
}

// listArgs lists every Issue: -n 0 lifts bd's default limit of 50, which would
// otherwise truncate the snapshot silently, and --all includes Closed Issues.
var listArgs = []string{"list", "--all", "--json", "-n", "0"}

// LoadSnapshot loads every Issue with one unlimited list call, and the
// repository's statuses to tell which Issues are Closed and give each status
// its symbol.
//
// Outcomes:
//
//	both calls succeed          -> Snapshot, nil
//	no beads database           -> error wrapping ErrNoDatabase, with bd's message
//	bd exits non-zero otherwise -> error wrapping ErrCommandFailed, with bd's message
//	bd cannot be run            -> error wrapping bd.ErrNotRunnable
//	bd prints unexpected output -> error describing the decoding failure
func (g Gateway) LoadSnapshot(ctx context.Context) (Snapshot, error) {
	statuses, err := g.statuses(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("loading snapshot: %w", err)
	}
	var listed []listedIssue
	if err := g.readJSON(ctx, &listed, listArgs...); err != nil {
		return Snapshot{}, fmt.Errorf("loading snapshot: %w", err)
	}
	snap := Snapshot{Issues: make([]Issue, 0, len(listed))}
	for _, l := range listed {
		snap.Issues = append(snap.Issues, Issue{
			ID:         l.ID,
			Title:      l.Title,
			Status:     l.Status,
			StatusIcon: statuses[l.Status].Icon,
			Type:       l.Type,
			Priority:   l.Priority,
			Assignee:   l.Assignee,
			Parent:     l.parent(),
			Closed:     statuses[l.Status].Category == "done",
		})
	}
	return snap, nil
}

// listedIssue is one Issue as bd list --json prints it.
type listedIssue struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	Type         string `json:"issue_type"`
	Priority     int    `json:"priority"`
	Assignee     string `json:"assignee"`
	Dependencies []struct {
		DependsOn string `json:"depends_on_id"`
		Type      string `json:"type"`
	} `json:"dependencies"`
}

// parent returns the target of the Issue's parent-child dependency, which is
// where bd records a Child's parent.
func (l listedIssue) parent() string {
	for _, d := range l.Dependencies {
		if d.Type == "parent-child" {
			return d.DependsOn
		}
	}
	return ""
}

// status is one of the repository's statuses as bd statuses --json prints it.
type status struct {
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	Category string `json:"category"`
}

// statuses returns the repository's statuses, built-in and custom, by name.
func (g Gateway) statuses(ctx context.Context) (map[string]status, error) {
	var listed struct {
		BuiltIn []status `json:"built_in_statuses"`
		Custom  []status `json:"custom_statuses"`
	}
	if err := g.readJSON(ctx, &listed, "statuses", "--json"); err != nil {
		return nil, err
	}
	byName := map[string]status{}
	for _, s := range append(listed.BuiltIn, listed.Custom...) {
		byName[s.Name] = s
	}
	return byName, nil
}

// readJSON runs bd with args and decodes its standard output into v.
func (g Gateway) readJSON(ctx context.Context, v any, args ...string) error {
	cmd := "bd " + strings.Join(args, " ")
	res, err := g.runner.Run(ctx, args...)
	if err != nil {
		return fmt.Errorf("running %s: %w", cmd, err)
	}
	if res.ExitCode != 0 {
		failure := ErrCommandFailed
		if bytes.Contains(res.Stderr, []byte(noDatabaseMessage)) {
			failure = ErrNoDatabase
		}
		return fmt.Errorf("%s: %w (exit status %d): %s", cmd, failure, res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	if err := json.Unmarshal(res.Stdout, v); err != nil {
		return fmt.Errorf("decoding output of %s: %w", cmd, err)
	}
	return nil
}
