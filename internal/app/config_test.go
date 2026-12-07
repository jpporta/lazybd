package app_test

import (
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestRefreshIntervalSetsHowOftenTheTimerReloads(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		// every is the refresh interval lazybd must use.
		every time.Duration
	}{
		{name: "with no setting, every 3s", config: "", every: 3 * time.Second},
		{name: "every 10s", config: `refresh_interval = "10s"`, every: 10 * time.Second},
		{name: "every 500ms", config: `refresh_interval = "500ms"`, every: 500 * time.Millisecond},
		{name: "zero falls back to 3s", config: `refresh_interval = "0s"`, every: 3 * time.Second},
		{name: "negative falls back to 3s", config: `refresh_interval = "-5s"`, every: 3 * time.Second},
		{name: "unparsable falls back to 3s", config: `refresh_interval = "soon"`, every: 3 * time.Second},
		{name: "not a string falls back to 3s", config: `refresh_interval = 10`, every: 3 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			replay := bdtest.SeededReplay(t)
			s := launchWithConfig(t, replay, tt.config)

			s.tickAt(launchedAt.Add(tt.every - time.Millisecond))
			if got := snapshotLoads(replay); got != 1 {
				t.Errorf("a tick just before %s had passed left %d snapshot loads, want only the one at launch", tt.every, got)
			}
			s.tickAt(launchedAt.Add(tt.every))
			if got := snapshotLoads(replay); got != 2 {
				t.Errorf("a tick once %s had passed left %d snapshot loads, want 2", tt.every, got)
			}
		})
	}
}
