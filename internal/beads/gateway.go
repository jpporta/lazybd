// Package beads is lazybd's gateway to beads: it speaks in glossary terms and
// owns every bd flag and all decoding of bd's JSON. It reaches bd only through
// a bd.Runner.
package beads

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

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
	// Ready reports whether bd ready lists the Issue.
	Ready bool
}

// IsEpic reports whether the Issue is an Epic.
func (i Issue) IsEpic() bool { return i.Type == "epic" }

// Snapshot is every Issue in the repository, Closed ones included, in no
// particular order, and the statuses the repository offers.
type Snapshot struct {
	Issues []Issue
	// Statuses are the built-in statuses in lifecycleOrder, then the custom
	// ones by name.
	Statuses []Status
}

// Status is one of the statuses a repository offers.
type Status struct {
	Name string
	// Icon is the symbol beads gives the status, or "" when it has none.
	Icon string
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

// readyArgs lists every Ready Issue, without bd's default limit of 50.
var readyArgs = []string{"ready", "--json", "-n", "0"}

// LoadSnapshot loads every Issue with one unlimited list call, the
// repository's statuses to tell which Issues are Closed and give each status
// its symbol, and the Ready Issues as bd ready decides them.
//
// Outcomes:
//
//	every call succeeds         -> Snapshot, nil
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
	var ready []struct {
		ID string `json:"id"`
	}
	if err := g.readJSON(ctx, &ready, readyArgs...); err != nil {
		return Snapshot{}, fmt.Errorf("loading snapshot: %w", err)
	}
	isReady := map[string]bool{}
	for _, r := range ready {
		isReady[r.ID] = true
	}
	byName := map[string]status{}
	snap := Snapshot{Issues: make([]Issue, 0, len(listed))}
	for _, s := range statuses {
		byName[s.Name] = s
		snap.Statuses = append(snap.Statuses, Status{Name: s.Name, Icon: s.Icon})
	}
	for _, l := range listed {
		snap.Issues = append(snap.Issues, Issue{
			ID:         l.ID,
			Title:      l.Title,
			Status:     l.Status,
			StatusIcon: byName[l.Status].Icon,
			Type:       l.Type,
			Priority:   l.Priority,
			Assignee:   l.Assignee,
			Parent:     l.parent(),
			Closed:     byName[l.Status].Category == "done",
			Ready:      isReady[l.ID],
		})
	}
	return snap, nil
}

// Repository returns the name of the repository bd finds from the directory
// it runs in: the name of the directory holding the beads database. When
// BEADS_DIR points bd at a beads directory kept outside the repository, that
// is the name of the directory holding it instead, since bd reports only the
// beads directory and not the repository it serves.
//
// Outcomes:
//
//	a beads database is found   -> its repository's name, nil
//	bd exits non-zero           -> error wrapping ErrCommandFailed
//	bd cannot be run            -> error wrapping bd.ErrNotRunnable
//	bd prints unexpected output -> error describing the decoding failure
func (g Gateway) Repository(ctx context.Context) (string, error) {
	var where struct {
		// Path is the beads directory, inside the repository.
		Path string `json:"path"`
	}
	if err := g.readJSON(ctx, &where, "where", "--json"); err != nil {
		return "", fmt.Errorf("finding the repository: %w", err)
	}
	if where.Path == "" {
		return "", errors.New("finding the repository: bd where reported no beads directory")
	}
	return filepath.Base(filepath.Dir(where.Path)), nil
}

// meArgs previews creating an Issue without creating it. bd names its actor
// as the preview's creator, resolved as bd resolves it for every write:
// $BEADS_ACTOR, else git user.name, else $USER.
var meArgs = []string{"create", "--dry-run", "--json", "lazybd: who is Me"}

// Me returns Me: the identity bd writes as assignee when the user claims an
// Issue, read from bd rather than resolved again, so it is the exact string
// bd would record.
//
// Outcomes:
//
//	bd names its actor          -> that name, nil
//	bd exits non-zero           -> error wrapping ErrCommandFailed or ErrNoDatabase
//	bd cannot be run            -> error wrapping bd.ErrNotRunnable
//	bd prints unexpected output -> error describing the decoding failure
func (g Gateway) Me(ctx context.Context) (string, error) {
	var preview struct {
		CreatedBy string `json:"created_by"`
	}
	if err := g.readJSON(ctx, &preview, meArgs...); err != nil {
		return "", fmt.Errorf("identifying Me: %w", err)
	}
	if preview.CreatedBy == "" {
		return "", errors.New("identifying Me: bd named no actor")
	}
	return preview.CreatedBy, nil
}

// Detail is one Issue's full detail, as the detail page shows it.
type Detail struct {
	ID     string
	Title  string
	Status string
	Type   string
	// Priority runs from 0, the most urgent, to 4.
	Priority int
	// Assignee is the Issue's one Assignee, or "" when it has none.
	Assignee string
	// Description and Notes are markdown, or "" when the Issue has none.
	Description string
	Notes       string
	// Labels are in alphabetical order.
	Labels []string
	// ExternalRef is the Issue's external reference, or "".
	ExternalRef string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// BlockedBy are the Issues that block this one and Blocks the Issues it
	// blocks, each in id order.
	BlockedBy []Related
	Blocks    []Related
	// Comments are in the order they were made, and in comment id order
	// among those made in the same second.
	Comments []Comment
}

// Related is an Issue linked to another by a blocking relationship.
type Related struct {
	ID     string
	Title  string
	Status string
}

// Comment is one comment on an Issue.
type Comment struct {
	Author    string
	Text      string
	CreatedAt time.Time
}

// LoadDetail loads one Issue's full detail, comments included, with one bd
// call.
//
// Outcomes:
//
//	the Issue exists            -> Detail, nil
//	no Issue has id             -> error wrapping ErrCommandFailed, with bd's message
//	no beads database           -> error wrapping ErrNoDatabase, with bd's message
//	bd exits non-zero otherwise -> error wrapping ErrCommandFailed, with bd's message
//	bd cannot be run            -> error wrapping bd.ErrNotRunnable
//	bd prints unexpected output -> error describing the decoding failure
func (g Gateway) LoadDetail(ctx context.Context, id string) (Detail, error) {
	// --include-dependents lists the Issues this one blocks; --brief-deps
	// keeps each related Issue to the identity fields the detail shows.
	var shown []shownIssue
	if err := g.readJSON(ctx, &shown, "show", id, "--json", "--include-comments", "--include-dependents", "--brief-deps"); err != nil {
		return Detail{}, fmt.Errorf("loading detail of %s: %w", id, err)
	}
	if len(shown) != 1 {
		return Detail{}, fmt.Errorf("loading detail of %s: bd show printed %d Issues, want 1", id, len(shown))
	}
	s := shown[0]
	// Labels in alphabetical order; comments by the time they were made, and
	// by id among comments made in the same second, as bd records times only
	// to the second.
	slices.Sort(s.Labels)
	slices.SortFunc(s.Comments, func(a, b shownComment) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), strings.Compare(a.ID, b.ID))
	})
	d := Detail{
		ID:          s.ID,
		Title:       s.Title,
		Status:      s.Status,
		Type:        s.Type,
		Priority:    s.Priority,
		Assignee:    s.Assignee,
		Description: s.Description,
		Notes:       s.Notes,
		Labels:      s.Labels,
		ExternalRef: s.ExternalRef,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
		BlockedBy:   blocking(s.Dependencies),
		Blocks:      blocking(s.Dependents),
	}
	for _, c := range s.Comments {
		d.Comments = append(d.Comments, Comment{Author: c.Author, Text: c.Text, CreatedAt: c.CreatedAt})
	}
	return d, nil
}

// shownIssue is one Issue as bd show --json prints it.
type shownIssue struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Status       string         `json:"status"`
	Type         string         `json:"issue_type"`
	Priority     int            `json:"priority"`
	Assignee     string         `json:"assignee"`
	Description  string         `json:"description"`
	Notes        string         `json:"notes"`
	Labels       []string       `json:"labels"`
	ExternalRef  string         `json:"external_ref"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	Dependencies []relatedIssue `json:"dependencies"`
	Dependents   []relatedIssue `json:"dependents"`
	Comments     []shownComment `json:"comments"`
}

// shownComment is one comment as bd show --json prints it.
type shownComment struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// relatedIssue is an Issue bd show --json lists as a dependency or a
// dependent, with the kind of relationship joining them.
type relatedIssue struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Type   string `json:"dependency_type"`
}

// blocking returns the related Issues joined by a blocking relationship, in id
// order.
func blocking(related []relatedIssue) []Related {
	var out []Related
	for _, r := range related {
		if r.Type == "blocks" {
			out = append(out, Related{ID: r.ID, Title: r.Title, Status: r.Status})
		}
	}
	slices.SortFunc(out, func(a, b Related) int { return strings.Compare(a.ID, b.ID) })
	return out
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

// statuses returns the repository's statuses: the built-in ones in
// lifecycleOrder, then the custom ones by name. A built-in status missing
// from lifecycleOrder, from a later bd, comes last among the built-in ones,
// by name.
func (g Gateway) statuses(ctx context.Context) ([]status, error) {
	var listed struct {
		BuiltIn []status `json:"built_in_statuses"`
		Custom  []status `json:"custom_statuses"`
	}
	if err := g.readJSON(ctx, &listed, "statuses", "--json"); err != nil {
		return nil, err
	}
	rank := func(s status) int {
		if i := slices.Index(lifecycleOrder, s.Name); i >= 0 {
			return i
		}
		return len(lifecycleOrder)
	}
	slices.SortFunc(listed.BuiltIn, func(a, b status) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Name, b.Name))
	})
	slices.SortFunc(listed.Custom, func(a, b status) int { return cmp.Compare(a.Name, b.Name) })
	return append(listed.BuiltIn, listed.Custom...), nil
}

// lifecycleOrder is the order the built-in statuses are offered in: an
// Issue's way from open to closed, then the statuses outside that way.
var lifecycleOrder = []string{"open", "in_progress", "blocked", "deferred", "closed", "pinned", "hooked"}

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

// WriteError is a change bd refused. Message is bd's own explanation, fit to
// show the user as it is.
type WriteError struct {
	// Args are the arguments bd ran with.
	Args     []string
	ExitCode int
	// Message is the first line bd printed on standard error: bd repeats it
	// in a summary below, which adds nothing.
	Message string
}

func (e *WriteError) Error() string {
	return fmt.Sprintf("bd %s: exit status %d: %s", strings.Join(e.Args, " "), e.ExitCode, e.Message)
}

// Unwrap makes a WriteError match ErrCommandFailed.
func (e *WriteError) Unwrap() error { return ErrCommandFailed }

// Assign makes assignee the one Assignee of the Issue with id, replacing any
// other. It leaves the Issue's status as it is.
//
// Outcomes:
//
//	bd makes the change  -> nil
//	bd refuses it        -> *WriteError with bd's message
//	bd cannot be run     -> error wrapping bd.ErrNotRunnable
func (g Gateway) Assign(ctx context.Context, id, assignee string) error {
	return g.write(ctx, "update", id, "--assignee", assignee)
}

// Unassign leaves the Issue with id with no Assignee. Its outcomes are
// Assign's.
func (g Gateway) Unassign(ctx context.Context, id string) error {
	return g.Assign(ctx, id, "")
}

// SetStatus sets the status of the Issue with id to status, one the
// repository offers. Its outcomes are Assign's.
func (g Gateway) SetStatus(ctx context.Context, id, status string) error {
	return g.write(ctx, "update", id, "--status", status)
}

// SetPriority sets the priority of the Issue with id, from 0, the most
// urgent, to 4. Its outcomes are Assign's.
func (g Gateway) SetPriority(ctx context.Context, id string, priority int) error {
	return g.write(ctx, "update", id, "--priority", strconv.Itoa(priority))
}

// Close closes the Issue with id, recording reason as why when it is not
// empty. Its outcomes are Assign's; bd refuses, for one, to close an Issue
// with Children that are not Closed.
func (g Gateway) Close(ctx context.Context, id, reason string) error {
	args := []string{"close", id}
	if reason != "" {
		args = append(args, "--reason", reason)
	}
	return g.write(ctx, args...)
}

// Reopen reopens the Closed Issue with id. Its outcomes are Assign's.
func (g Gateway) Reopen(ctx context.Context, id string) error {
	return g.write(ctx, "reopen", id)
}

// write runs a bd command that changes beads. What bd prints on success is
// ignored: lazybd reloads the snapshot to see the change.
func (g Gateway) write(ctx context.Context, args ...string) error {
	res, err := g.runner.Run(ctx, args...)
	if err != nil {
		return fmt.Errorf("running bd %s: %w", strings.Join(args, " "), err)
	}
	if res.ExitCode == 0 {
		return nil
	}
	message, _, _ := strings.Cut(strings.TrimSpace(string(res.Stderr)), "\n")
	if message == "" {
		message = fmt.Sprintf("bd exited with status %d", res.ExitCode)
	}
	return &WriteError{Args: slices.Clone(args), ExitCode: res.ExitCode, Message: message}
}
