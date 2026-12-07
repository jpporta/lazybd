package app_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestYCopiesTheIdAndShiftYCopiesThePrompt(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// detail opens seed-a.2's detail page rather than leaving the cursor
		// on its row.
		detail    bool
		key, want string
		says      string
	}{
		{name: "y in a listing", key: "y", want: "seed-a.2", says: "Copied seed-a.2"},
		{name: "Y in a listing", key: "Y", want: "/implement-spec seed-a.2", says: "Copied /implement-spec seed-a.2"},
		{name: "y on the detail page", detail: true, key: "y", want: "seed-a.2", says: "Copied seed-a.2"},
		{name: "Y on the detail page", detail: true, key: "Y", want: "/implement-spec seed-a.2", says: "Copied /implement-spec seed-a.2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launch(t, bdtest.SeededReplay(t))
			s.press("lj")
			if tt.detail {
				s.pressKey(enter)
			}

			s.press(tt.key)

			if want := []string{tt.want}; !slices.Equal(s.copied, want) {
				t.Errorf("after %s the clipboard got %q, want %q", tt.key, s.copied, want)
			}
			if s.line(tt.says) == "" {
				t.Errorf("after %s the screen does not say %q:\n%s", tt.key, tt.says, s.screen())
			}
		})
	}
}

func TestYCopiesATopLevelEpicsId(t *testing.T) {
	t.Parallel()
	// seed-a is under the cursor at launch.
	s := launch(t, bdtest.SeededReplay(t))

	s.press("y")

	if want := []string{"seed-a"}; !slices.Equal(s.copied, want) {
		t.Errorf("the clipboard got %q, want %q", s.copied, want)
	}
}

func TestYAndShiftYCopyNothingOnTheNoEpicEntry(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.press("j")

	s.press("yY")

	if len(s.copied) != 0 {
		t.Errorf("on the No-epic Issues entry the clipboard got %q, want nothing", s.copied)
	}
}

func TestAFailedCopySaysWhy(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.clipboardErr = errors.New("pbcopy: not found")

	s.press("y")

	if want := "Could not copy seed-a: pbcopy: not found"; s.line(want) == "" {
		t.Errorf("after a failed copy the screen does not say %q:\n%s", want, s.screen())
	}
}
