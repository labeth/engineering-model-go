// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package reference

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/labeth/engineering-model-go/internal/export/quint/check"
	"github.com/labeth/engineering-model-go/internal/health"
	"github.com/labeth/engineering-model-go/internal/kani"
	"github.com/labeth/engineering-model-go/internal/process"
)

// formatVersions are the format names of the reports and records the
// engine writes.
var formatVersions = [][2]string{
	{"Code health report (`enghealth scan --format json`, [health-report.schema.json](health-report.schema.json))", "`" + health.ReportSchema + "`"},
	{"Code health delta (`enghealth check --format json`)", "`" + health.DeltaSchema + "`"},
	{"Kani run record `generated/kani/results.json`", "`" + kani.Schema + "`"},
	{"Quint results", "`" + check.ResultsSchema + "`"},
	{"Formal evidence `test-results/quint-formal.json`", "`" + check.EvidenceSchema + "`"},
	{"Process projection (`engprocess export`)", "`" + process.ProjectionSchema + "`"},
}

// subcommandLine matches a line of the commands: block of a tool's help: two
// spaces and the subcommand name.
var subcommandLine = regexp.MustCompile(`^  ([a-z][a-z0-9-]*)(?:\s|$)`)

// Subcommands returns the subcommands a tool's help lists in its commands:
// block, in the order written: each line that starts with two spaces and a
// name, up to the first blank line.
// TRLC-LINKS: REQ-EMG-292
func Subcommands(help string) []string {
	_, block, ok := strings.Cut(help, "\ncommands:\n")
	if !ok {
		return nil
	}
	var names []string
	for _, line := range strings.Split(block, "\n") {
		if strings.TrimSpace(line) == "" {
			break
		}
		if m := subcommandLine.FindStringSubmatch(line); m != nil {
			names = append(names, m[1])
		}
	}
	return names
}

// writeCommands writes each command with the usage it prints for -h, and the
// usage of each of its subcommands.
// TRLC-LINKS: REQ-EMG-292
func writeCommands(b *strings.Builder, commands []Command) {
	b.WriteString("## Commands\n\n")
	b.WriteString("Each command of `cmd/` with the text it prints for `-h`. Run one with `go run ./cmd/<name>`.\n\n")
	for _, c := range commands {
		fmt.Fprintf(b, "- [%s](#%s)\n", c.Name, Anchor(c.Name))
	}
	b.WriteString("\n")
	for _, c := range commands {
		fmt.Fprintf(b, "### %s\n\n%s", c.Name, fence(c.Help))
		for _, s := range c.Subs {
			fmt.Fprintf(b, "#### %s %s\n\n%s", c.Name, s.Name, fence(s.Help))
		}
	}
}

// fence puts help text in a text code block.
// TRLC-LINKS: REQ-EMG-292
func fence(text string) string {
	return "````text\n" + strings.TrimRight(text, "\n") + "\n````\n\n"
}

// writeTools writes the MCP tools with their descriptions.
// TRLC-LINKS: REQ-EMG-292
func writeTools(b *strings.Builder, tools []Tool) {
	b.WriteString("## MCP tools\n\n")
	fmt.Fprintf(b, "The %d tools `engmcp` lists for `tools/list`, with the description it sends.\n\n", len(tools))
	b.WriteString("| Tool | Description |\n|---|---|\n")
	for _, t := range tools {
		fmt.Fprintf(b, "| `%s` | %s |\n", t.Name, cell(t.Description))
	}
}
