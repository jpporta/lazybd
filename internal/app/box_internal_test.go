package app

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
	"github.com/jpporta/lazybd/internal/tree"
)

// The single layout gives the listing, the detail and the status line the
// whole terminal, so the application tests cannot show them rendered into a
// smaller box. These check each part directly against boxes of other sizes,
// as the layouts that put parts side by side give them.

// boxes are boxes from a wide column down to a sliver.
var boxes = []size{{width: 100, height: 20}, {width: 40, height: 6}, {width: 12, height: 2}, {width: 1, height: 1}}

// checkFills fails t unless lines fill box: exactly as many lines as it is
// tall, none wider than it is wide.
func checkFills(t *testing.T, lines []string, box size) {
	t.Helper()
	if len(lines) != box.height {
		t.Errorf("rendered %d lines into a box %d rows tall:\n%s", len(lines), box.height, strings.Join(lines, "\n"))
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > box.width {
			t.Errorf("line %q is %d columns wide in a box %d columns wide", ansi.Strip(l), w, box.width)
		}
	}
}

func TestTheListingRendersIntoTheBoxItIsGiven(t *testing.T) {
	snapshot, err := beads.NewGateway(bdtest.SeededReplay(t)).LoadSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m := Model{snapshot: snapshot, loadedAt: time.Unix(0, 1), config: config.Default(), filter: tree.Filter{ShowClosed: true}}
	for _, box := range boxes {
		t.Run(fmt.Sprintf("%dx%d", box.width, box.height), func(t *testing.T) {
			lines := m.listingBox(box)

			checkFills(t, lines, box)
			if box.width >= 40 && !strings.Contains(ansi.Strip(lines[0]), "seed-a") {
				t.Errorf("the first row does not show seed-a: %q", ansi.Strip(lines[0]))
			}
		})
	}
}

func TestTheDetailRendersIntoTheBoxItIsGiven(t *testing.T) {
	issue := beads.Detail{ID: "seed-x", Title: "A title long enough to wrap", Status: "open", Description: "Some words to read."}
	th := newTheme(config.Default().Theme)
	for _, box := range boxes {
		t.Run(fmt.Sprintf("%dx%d", box.width, box.height), func(t *testing.T) {
			d := detailState{id: issue.ID, loaded: true, issue: issue}.layout(box.width, th, newMarkdownRenderer(box.width))

			lines := d.view(box)

			checkFills(t, lines, box)
			if box.width >= 12 && !strings.HasPrefix(ansi.Strip(lines[0]), "A title") {
				t.Errorf("the first line is %q, want the title wrapped to the box", ansi.Strip(lines[0]))
			}
		})
	}
}

func TestTheStatusLineRendersIntoTheBoxItIsGiven(t *testing.T) {
	m := Model{config: config.Default(), loadedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), repository: "lazybd",
		message: message{text: "seed-a assigned to someone with a long name"}}
	for _, box := range boxes {
		t.Run(fmt.Sprintf("%dx%d", box.width, box.height), func(t *testing.T) {
			lines := m.statusBox(box)

			checkFills(t, lines, box)
			// The status line is the box's last row, whatever the message
			// above it leaves room for.
			if last := ansi.Strip(lines[len(lines)-1]); box.width >= 40 && !strings.HasSuffix(last, "loaded 03:04:05") {
				t.Errorf("the last row is %q, want the status line", last)
			}
		})
	}
}
