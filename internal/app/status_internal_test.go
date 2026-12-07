package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/config"
)

// The seeded database holds Issues in only some of beads' built-in statuses,
// so the screen cannot show every status side by side. This checks the
// colour table against every built-in status bd reports, and the symbols bd
// gives them, directly.
func TestEveryBuiltInStatusHasADistinctSymbolAndColour(t *testing.T) {
	res, err := bdtest.SeededReplay(t).Run(context.Background(), "statuses", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var statuses struct {
		BuiltIn []struct {
			Name string `json:"name"`
			Icon string `json:"icon"`
		} `json:"built_in_statuses"`
	}
	if err := json.Unmarshal(res.Stdout, &statuses); err != nil {
		t.Fatalf("decoding statuses: %v", err)
	}
	if len(statuses.BuiltIn) == 0 {
		t.Fatal("bd reported no built-in statuses")
	}

	symbols, colours := map[string]string{}, map[config.Colour]string{}
	for _, s := range statuses.BuiltIn {
		colour, ok := config.Default().Theme.Status[s.Name]
		if !ok {
			t.Errorf("built-in status %s has no colour", s.Name)
		} else if other, ok := colours[colour]; ok {
			t.Errorf("%s and %s share the colour %q", other, s.Name, colour)
		} else {
			colours[colour] = s.Name
		}
		if s.Icon == "" {
			continue
		}
		if other, ok := symbols[s.Icon]; ok {
			t.Errorf("%s and %s share the symbol %q", other, s.Name, s.Icon)
		}
		symbols[s.Icon] = s.Name
	}
}
