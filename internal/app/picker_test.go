package app_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/beads"
)

// agentDir returns a new temporary Claude Code agent definition directory
// defining an Agent for each of names, as Claude Code writes them: a
// markdown file whose front matter names the Agent. The file name differs
// from the Agent's, so only the front matter can name it.
func agentDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		definition := "---\nname: " + name + "\ndescription: An Agent for tests.\n---\n\nYou are " + name + ".\n"
		if err := os.WriteFile(filepath.Join(dir, "definition-"+name+".md"), []byte(definition), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// assigneeStyle returns the escape sequences that style name on the row of
// id in the raw View content: those between the end of the previous text and
// name. A colour exists only in those sequences, which screen() strips.
func (s *session) assigneeStyle(id, name string) string {
	s.t.Helper()
	l := s.rawLine(id + " ")
	at := strings.LastIndex(l, name)
	if at < 0 {
		s.t.Fatalf("the row of %s does not show %q:\n%q", id, name, l)
	}
	before := l[:at]
	start := len(before)
	for {
		loc := sgr.FindAllStringIndex(before[:start], -1)
		if len(loc) == 0 || loc[len(loc)-1][1] != start {
			break
		}
		start = loc[len(loc)-1][0]
	}
	return before[start:]
}

func TestAnAssigneeThatIsAnAgentIsColouredDifferentlyFromAPerson(t *testing.T) {
	agents := agentDir(t, "go-backend-engineer")
	// seed-a.2.1 is assigned to go-backend-engineer, and seed-a.1 to Me, a
	// person. Neither is under the cursor, whose styling would differ.
	s := launch(t, bdtest.SeededReplay(t), agentDir(t), agents)
	s.press("lj")
	person := s.assigneeStyle("seed-a.1", "Dana Seed")
	s.press("lj")
	agent := s.assigneeStyle("seed-a.2.1", "go-backend-engineer")

	if agent == person {
		t.Errorf("the Agent go-backend-engineer is drawn with %q, the same as the person Dana Seed", agent)
	}

	// Without the catalogue naming it, the same Assignee is a person.
	s = launch(t, bdtest.SeededReplay(t))
	s.press("ljlj")
	if got := s.assigneeStyle("seed-a.2.1", "go-backend-engineer"); got != person {
		t.Errorf("with no Agent definitions go-backend-engineer is drawn with %q, want %q as a person", got, person)
	}
}

// pickerEntries returns the Assignee picker's entries in screen order, each
// as its words joined by single spaces, without the cursor marker: a name,
// followed by "agent" when the picker marks it as an Agent.
func (s *session) pickerEntries() []string {
	s.t.Helper()
	var out []string
	started := false
	for l := range strings.Lines(s.screen()) {
		inner := strings.TrimSpace(strings.Trim(strings.TrimSpace(l), "│"))
		if !started {
			started = strings.HasPrefix(inner, ">")
			continue
		}
		inner = strings.TrimPrefix(inner, selectionMarker)
		if words := strings.Fields(inner); len(words) > 0 && !strings.HasPrefix(inner, "╰") {
			out = append(out, strings.Join(words, " "))
		}
	}
	return out
}

func TestAListsUnassignedThenEveryAssigneeAndAgentOnce(t *testing.T) {
	// spec-reviewer is defined in both directories, and go-backend-engineer
	// is both defined and an Assignee in the snapshot.
	user := agentDir(t, "frontend-engineer", "spec-reviewer")
	repository := agentDir(t, "go-backend-engineer", "spec-reviewer")
	s := launch(t, bdtest.SeededReplay(t), user, repository)
	s.resize(80, 20)

	s.press("A")

	want := []string{
		"unassigned",
		"Dana Seed",
		"frontend-engineer agent",
		"go-backend-engineer agent",
		"Riley Reviewer",
		"spec-reviewer agent",
	}
	if got := s.pickerEntries(); !slices.Equal(got, want) {
		t.Errorf("A lists\n%q\nwant\n%q\nscreen:\n%s", got, want, s.screen())
	}
	if got := s.selected(); !strings.Contains(got, "unassigned") {
		t.Errorf("A opens with the cursor on %q, want unassigned\nscreen:\n%s", got, s.screen())
	}
}

func TestTypingInThePickerNarrowsItByFuzzyMatch(t *testing.T) {
	agents := agentDir(t, "frontend-engineer", "go-backend-engineer")
	tests := []struct {
		typed string
		want  []string
	}{
		{typed: "gbe", want: []string{"go-backend-engineer agent"}},
		{typed: "RLY", want: []string{"Riley Reviewer"}},
		{typed: "eng", want: []string{"frontend-engineer agent", "go-backend-engineer agent"}},
	}
	for _, tt := range tests {
		t.Run(tt.typed, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t), agents)
			s.resize(80, 20)
			s.press("A")

			s.press(tt.typed)

			if got := s.pickerEntries(); !slices.Equal(got, tt.want) {
				t.Errorf("after typing %q the picker lists\n%q\nwant\n%q\nscreen:\n%s", tt.typed, got, tt.want, s.screen())
			}
		})
	}
}

func TestUnassignedStaysInThePickerOnlyWhileTheTypedTextBeginsIt(t *testing.T) {
	tests := []struct {
		typed string
		want  []string
	}{
		{typed: "UNA", want: []string{"unassigned"}},
		// "sid" fuzzy-matches unassigned but does not begin it, and matches
		// no name, so Enter assigns it as typed rather than unassigning.
		{typed: "sid", want: []string{`Enter assigns "sid"`}},
	}
	for _, tt := range tests {
		t.Run(tt.typed, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(80, 20)
			s.press("A")

			s.press(tt.typed)

			if got := s.pickerEntries(); !slices.Equal(got, tt.want) {
				t.Errorf("after typing %q the picker lists\n%q\nwant\n%q\nscreen:\n%s", tt.typed, got, tt.want, s.screen())
			}
		})
	}
}

func TestEscClosesThePickerWithoutAWrite(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay, agentDir(t, "go-backend-engineer"))
	s.resize(80, 20)
	before := s.screen()
	calls := len(replay.Calls())

	s.press("Ago")
	s.pressKey(esc)

	if got := replay.Calls()[calls:]; len(got) != 0 {
		t.Errorf("A then Esc issued bd commands %q", got)
	}
	if got := s.screen(); got != before {
		t.Errorf("after Esc the screen is\n%s\nwant the listing as before:\n%s", got, before)
	}
}

func TestAOnTheNoEpicEntryOpensNoPicker(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press("j")
	before := s.screen()

	s.press("A")

	if got := s.screen(); got != before {
		t.Errorf("A on (no epic) changed the screen to\n%s\nwant\n%s", got, before)
	}
}

// labelsInBd reads the labels of the Issue with id back through the real bd
// in dir.
func labelsInBd(t *testing.T, dir, id string) []string {
	t.Helper()
	d, err := beads.NewGateway(bdtest.IsolatedExec(dir)).LoadDetail(context.Background(), id)
	if err != nil {
		t.Fatalf("reading %s back through bd: %v", id, err)
	}
	return d.Labels
}

func TestEnterInThePickerAssigns(t *testing.T) {
	t.Parallel()
	agents := agentDir(t, "go-backend-engineer")
	tests := []struct {
		name string
		// keys put the cursor on id; typed is typed into the picker.
		keys, id, typed string
		want            string
	}{
		// seed-a.2.2 has no Assignee and no labels.
		{name: "the highlighted Agent", keys: "ljlj", id: "seed-a.2.2", typed: "gobe", want: "go-backend-engineer"},
		// seed-c is assigned to Riley Reviewer and labelled.
		{name: "the highlighted person", keys: "jl", id: "seed-c", typed: "dana", want: bdtest.MeName},
		{name: "the typed text when nothing matches", keys: "ljlj", id: "seed-a.2.2", typed: "Quinn Q", want: "Quinn Q"},
		// "Sid" fuzzy-matches only unassigned, which it does not begin.
		{name: "the typed text when only unassigned fuzzy-matches it", keys: "ljlj", id: "seed-a.2.2", typed: "Sid", want: "Sid"},
		// seed-a.1 is assigned to Me.
		{name: "no one when unassigned is highlighted", keys: "l", id: "seed-a.1", typed: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := bdtest.Seed(t)
			s := launch(t, bdtest.IsolatedExec(dir), agents)
			s.press(tt.keys)
			labels := labelsInBd(t, dir, tt.id)
			s.press("A" + tt.typed)

			s.pressKey(enter)

			if got := assigneeInBd(t, dir, tt.id); got != tt.want {
				t.Errorf("bd has the Assignee of %s as %q, want %q", tt.id, got, tt.want)
			}
			if got := labelsInBd(t, dir, tt.id); !slices.Equal(got, labels) {
				t.Errorf("assigning changed the labels of %s to %q, want %q", tt.id, got, labels)
			}
			done := tt.id + " assigned to " + tt.want
			if tt.want == "" {
				done = tt.id + " unassigned"
			}
			if s.line(done) == "" {
				t.Errorf("the screen does not say %q:\n%s", done, s.screen())
			}
		})
	}
}
