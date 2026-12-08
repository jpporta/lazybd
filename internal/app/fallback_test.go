package app_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// narrowLayouts are the layouts that fall back to the single view on a
// narrow terminal: the config choosing each, the narrowest terminal it is
// shown in, and how many column borders it draws there.
var narrowLayouts = []struct {
	name     string
	config   string
	minWidth int
	borders  int
}{
	{name: "panel", config: panelConfig, minWidth: 80, borders: 1},
	{name: "miller", config: millerConfig, minWidth: 100, borders: 2},
}

func TestBelowItsMinimumWidthALayoutShowsTheSingleView(t *testing.T) {
	t.Parallel()
	for _, layout := range narrowLayouts {
		for _, width := range []int{layout.minWidth - 1, 40} {
			t.Run(fmt.Sprintf("%s at %d", layout.name, width), func(t *testing.T) {
				t.Parallel()
				replay := bdtest.SeededReplay(t)
				s := launchWithConfig(t, replay, layout.config)
				s.resize(width, 20)
				s.press(atSeedA21)
				s.settle()
				single := launch(t, bdtest.SeededReplay(t))
				single.resize(width, 20)
				single.press(atSeedA21)
				single.settle()

				if got, want := s.screen(), single.screen(); got != want {
					t.Errorf("the %s layout %d columns wide shows\n%s\nwant the single view:\n%s", layout.name, width, got, want)
				}
				if n := detailLoads(replay, "seed-a.2.1"); n != 0 {
					t.Errorf("the single view loaded the detail of the row under the cursor %d times, want none", n)
				}
			})
		}
	}
}

func TestAtItsMinimumWidthALayoutIsShown(t *testing.T) {
	t.Parallel()
	for _, layout := range narrowLayouts {
		t.Run(layout.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), layout.config)
			s.resize(layout.minWidth, 20)
			s.press("l")

			if got := len(s.borderColumns()); got != layout.borders {
				t.Errorf("%d columns wide the %s layout shows %d column borders, want %d:\n%s", layout.minWidth, layout.name, got, layout.borders, s.screen())
			}
		})
	}
}

func TestCrossingTheMinimumWidthSwitchesLayoutKeepingWhereTheUserIs(t *testing.T) {
	t.Parallel()
	for _, layout := range narrowLayouts {
		for _, start := range []string{"wide", "narrow"} {
			t.Run(layout.name+" from "+start, func(t *testing.T) {
				t.Parallel()
				s := launchWithConfig(t, bdtest.SeededReplay(t), layout.config)
				wide, narrow := layout.minWidth, layout.minWidth-1
				widths := []int{wide, narrow, wide}
				if start == "narrow" {
					widths = []int{narrow, wide, narrow}
				}
				s.resize(widths[0], 20)
				// Closed shown, drilled into seed-a, the cursor on seed-a.2.
				s.press("clj")
				s.settle()

				for _, width := range widths[1:] {
					s.resize(width, 20)
					s.settle()

					if got := s.header(); got != "/seed-a" {
						t.Errorf("resized to %d the header is %q, want /seed-a", width, got)
					}
					if got := s.selected(); !strings.Contains(got, "seed-a.2 ") {
						t.Errorf("resized to %d the row under the cursor is %q, want seed-a.2", width, got)
					}
					if got := s.statusLine(); strings.Contains(got, "Closed hidden") {
						t.Errorf("resized to %d the status line is %q, want Closed still shown", width, got)
					}
					borders := s.borderColumns()
					if width == narrow {
						if len(borders) != 0 {
							t.Errorf("resized to %d the screen still shows column borders:\n%s", width, s.screen())
						}
						continue
					}
					if len(borders) != layout.borders {
						t.Fatalf("resized to %d the screen shows %d column borders, want %d:\n%s", width, len(borders), layout.borders, s.screen())
					}
					detail := strings.Join(s.columnRight(borders[len(borders)-1]), "\n")
					if !strings.Contains(detail, "Payment providers") {
						t.Errorf("resized to %d the detail column does not show seed-a.2:\n%s", width, s.screen())
					}
				}
			})
		}
	}
}

func TestInTheFallbackOverlaysAndTheWarningLineAreTheSingleViews(t *testing.T) {
	t.Parallel()
	// Help, the status filter menu, the status setter, the priority prompt
	// and the Assignee picker.
	for _, layout := range narrowLayouts {
		for _, keys := range []string{"", "?", "f", "t", "p", "A"} {
			t.Run(fmt.Sprintf("%s %q", layout.name, keys), func(t *testing.T) {
				t.Parallel()
				// A detail width out of range is warned about on line 2 of
				// either config file.
				s := launchWithConfig(t, bdtest.SeededReplay(t), layout.config+"detail_width = 95\n")
				s.resize(layout.minWidth-1, 30)
				single := launchWithConfig(t, bdtest.SeededReplay(t), "layout = \"single\"\ndetail_width = 95\n")
				single.resize(layout.minWidth-1, 30)
				if !strings.Contains(single.screen(), "detail_width") {
					t.Fatalf("the single view shows no warning about detail_width:\n%s", single.screen())
				}
				s.press(keys)
				single.press(keys)

				if got, want := s.screen(), single.screen(); got != want {
					t.Errorf("after %q the %s layout's fallback shows\n%s\nwant what the single view shows:\n%s", keys, layout.name, got, want)
				}
			})
		}
	}
}

// columnRight returns the text right of the column border at col on each
// row of the screen's body, without trailing spaces.
func (s *session) columnRight(col int) []string {
	var out []string
	for _, l := range s.body() {
		rs := []rune(l)
		out = append(out, strings.TrimRight(string(rs[col+1:]), " "))
	}
	return out
}

// squeezingLayouts are layouts at a detail width that leaves the listing
// little room: the config choosing each, the narrowest terminal that leaves
// the listing its minimum of 32 columns, and how many column borders the
// layout draws there.
var squeezingLayouts = []struct {
	name     string
	config   string
	minWidth int
	borders  int
}{
	{name: "panel", config: panelConfig + "detail_width = 80\n", minWidth: 161, borders: 1},
	{name: "panel on the left", config: panelConfig + "detail_width = 80\ndetail_position = \"left\"\n", minWidth: 161, borders: 1},
	{name: "miller", config: millerConfig + "detail_width = 80\n", minWidth: 241, borders: 2},
}

func TestAtAHighDetailWidthALayoutLeavingTheListingTooLittleRoomShowsTheSingleView(t *testing.T) {
	t.Parallel()
	for _, layout := range squeezingLayouts {
		// Wide enough for the layout at the default detail width, and one
		// column short of the room the listing needs.
		for _, width := range []int{100, layout.minWidth - 1} {
			t.Run(fmt.Sprintf("%s at %d", layout.name, width), func(t *testing.T) {
				t.Parallel()
				s := launchWithConfig(t, bdtest.SeededReplay(t), layout.config)
				s.resize(width, 20)
				s.press(atSeedA21)
				s.settle()
				single := launch(t, bdtest.SeededReplay(t))
				single.resize(width, 20)
				single.press(atSeedA21)
				single.settle()

				if got, want := s.screen(), single.screen(); got != want {
					t.Errorf("the %s layout %d columns wide shows\n%s\nwant the single view:\n%s", layout.name, width, got, want)
				}
			})
		}
	}
}

func TestAtAHighDetailWidthALayoutIsShownOnceTheListingHasRoom(t *testing.T) {
	t.Parallel()
	for _, layout := range squeezingLayouts {
		t.Run(layout.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), layout.config)
			s.resize(layout.minWidth, 20)

			borders := s.borderColumns()
			if len(borders) != layout.borders {
				t.Fatalf("%d columns wide the %s layout shows %d column borders, want %d:\n%s", layout.minWidth, layout.name, len(borders), layout.borders, s.screen())
			}
			// The listing is right of the parent column in the miller
			// layout, right of the detail column with the detail on the
			// left, and at the left edge otherwise.
			listing := borders[0]
			switch {
			case layout.borders == 2:
				listing = borders[1] - borders[0] - 1
			case strings.Contains(layout.config, "left"):
				listing = layout.minWidth - borders[0] - 1
			}
			if listing != 32 {
				t.Errorf("the listing is %d columns wide, want 32:\n%s", listing, s.screen())
			}
			if !strings.Contains(s.screen(), "Checkout redesign") {
				t.Errorf("the listing does not show seed-a's title:\n%s", s.screen())
			}
		})
	}
}
