package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/jpporta/lazybd/internal/config"
)

func TestDefaultConfigPrintsTheDefaultFileAndExits(t *testing.T) {
	// No bd on the PATH: printing the default file must not need it.
	t.Setenv("PATH", t.TempDir())
	var stdout, stderr bytes.Buffer

	code := run([]string{"--default-config"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("lazybd --default-config exited %d, want 0; stderr: %s", code, stderr.String())
	}
	if got, want := stdout.String(), config.DefaultFile(); got != want {
		t.Errorf("lazybd --default-config printed:\n%s\nwant the default file:\n%s", got, want)
	}
	// R reloads the config file, so the Ready filter is on e.
	for _, line := range []string{`filter_ready = ["e"]`, `reload_config = ["R"]`} {
		if !bytes.Contains(stdout.Bytes(), []byte("\n"+line+"\n")) {
			t.Errorf("lazybd --default-config has no line %q:\n%s", line, stdout.String())
		}
	}
}

func TestAnUnknownFlagExitsWithUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--no-such-flag"}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("lazybd --no-such-flag exited %d, want 2", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("-default-config")) {
		t.Errorf("lazybd --no-such-flag did not list the flags on stderr: %s", stderr.String())
	}
}

func TestTheConfigFileFollowsXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	tests := []struct {
		name, xdg, want string
	}{
		{name: "XDG_CONFIG_HOME set", xdg: "/xdg", want: "/xdg/lazybd/config.toml"},
		{name: "XDG_CONFIG_HOME unset", xdg: "", want: filepath.Join(home, ".config", "lazybd", "config.toml")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", tt.xdg)

			if got := configPath(); got != tt.want {
				t.Errorf("the config file is %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTheConfigSourceReadsTheFileOrFindsNone(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(present, []byte(`refresh_interval = "5s"`), 0o600); err != nil {
		t.Fatal(err)
	}
	unreadable := filepath.Join(dir, "unreadable")
	if err := os.Mkdir(unreadable, 0o700); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, path, text string
		found, err       bool
	}{
		{name: "a file", path: present, text: `refresh_interval = "5s"`, found: true},
		{name: "no file", path: filepath.Join(dir, "missing", "config.toml")},
		// A directory in the file's place cannot be read as one.
		{name: "an unreadable file", path: unreadable, found: true, err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, found, err := configFile(tt.path)()

			if text != tt.text || found != tt.found || (err != nil) != tt.err {
				t.Errorf("reading %s gave (%q, %v, %v), want (%q, %v, error %v)", tt.path, text, found, err, tt.text, tt.found, tt.err)
			}
		})
	}
}
