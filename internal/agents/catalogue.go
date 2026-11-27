// Package agents is the agent catalogue: the names of the Agents defined in
// Claude Code agent definition directories. An Assignee is an Agent when its
// name is in the catalogue.
package agents

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Catalogue is the set of Agent names read from agent definition
// directories.
type Catalogue struct {
	names []string
}

// Read returns the catalogue of the Agents defined in dirs, such as the
// user-level and the repository-level Claude Code agent definition
// directories. Each markdown file in a directory defines one Agent, named by
// the name in its front matter, or by its file name when it gives none. A
// directory that does not exist, or a file that cannot be read, defines no
// Agent.
func Read(dirs ...string) Catalogue {
	var names []string
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.md"))
		if err != nil {
			continue
		}
		for _, file := range files {
			content, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			name := frontMatterName(content)
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(file), ".md")
			}
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return Catalogue{names: slices.Compact(names)}
}

// frontMatterName returns the name a definition's front matter gives, or ""
// when it has no front matter or no name in it.
func frontMatterName(content []byte) string {
	lines := bufio.NewScanner(bytes.NewReader(content))
	if !lines.Scan() || strings.TrimSpace(lines.Text()) != "---" {
		return ""
	}
	for lines.Scan() {
		line := lines.Text()
		if strings.TrimSpace(line) == "---" {
			return ""
		}
		if value, ok := strings.CutPrefix(line, "name:"); ok {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}

// Has reports whether name is an Agent's name.
func (c Catalogue) Has(name string) bool {
	_, found := slices.BinarySearch(c.names, name)
	return found
}

// Names returns every Agent's name, in alphabetical order.
func (c Catalogue) Names() []string {
	return slices.Clone(c.names)
}
