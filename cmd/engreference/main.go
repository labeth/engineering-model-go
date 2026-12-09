// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/mcp"
	"github.com/labeth/engineering-model-go/internal/reference"
)

const guide = `engreference writes docs/reference.md from the engine code: the diagnostic
rules with their severity by tier and remedy, the required model switches,
the tier policy, the rule rollout, the schema versions, every command of cmd/
with the text it prints for -h (each built into a temporary directory and run
with an empty environment) and the MCP tools; and docs/health-report.schema.json,
the published copy of the schema internal/health embeds. With -check it
writes nothing and exits 1 when a file differs from a fresh generation.

  go run ./cmd/engreference
  go run ./cmd/engreference -check
`

// main regenerates docs/reference.md, or with -check reports that it is
// out of date.
// TRLC-LINKS: REQ-EMG-292
func main() {
	fs := flag.NewFlagSet("engreference", flag.ExitOnError)
	root := fs.String("root", ".", "repository root that holds cmd/ and docs/")
	check := fs.Bool("check", false, "report an out-of-date page instead of writing it")
	fs.Usage = cliflags.Usage(fs, "engreference [-root <dir>] [-check]", guide)
	_ = fs.Parse(os.Args[1:])
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "engreference:", err)
		os.Exit(1)
	}
}

// run generates the files and writes them, or compares them with the
// committed ones.
// TRLC-LINKS: REQ-EMG-292
func run(root string, check bool) error {
	files, err := Generate(root)
	if err != nil {
		return err
	}
	if !check {
		return write(root, files)
	}
	if stale := Stale(root, files); len(stale) > 0 {
		return fmt.Errorf("out of date: %s; run %s", strings.Join(stale, ", "), reference.UpdateCommand)
	}
	return nil
}

// write writes the generated files under root.
// TRLC-LINKS: REQ-EMG-292
func write(root string, files map[string]string) error {
	for _, path := range reference.Paths {
		if err := os.WriteFile(filepath.Join(root, path), []byte(files[path]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Stale lists the generated files under root that differ from files.
// TRLC-LINKS: REQ-EMG-292
func Stale(root string, files map[string]string) []string {
	var stale []string
	for _, path := range reference.Paths {
		current, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(current) != files[path] {
			stale = append(stale, path)
		}
	}
	return stale
}

// Generate builds every command of root/cmd into a temporary directory,
// captures its help and renders the generated files.
// TRLC-LINKS: REQ-EMG-292
func Generate(root string) (map[string]string, error) {
	names, err := reference.CommandNames(root)
	if err != nil {
		return nil, err
	}
	bin, err := os.MkdirTemp("", "engreference-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(bin)
	build := exec.Command("go", "build", "-o", bin+string(filepath.Separator), "./cmd/...")
	build.Dir, build.Stderr = root, os.Stderr
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("go build ./cmd/...: %w", err)
	}
	commands, err := reference.Capture(root, bin, names)
	if err != nil {
		return nil, err
	}
	return reference.Files(reference.Inputs{Commands: commands, Tools: tools()}), nil
}

// tools returns the MCP tools the server lists, sorted by name.
// TRLC-LINKS: REQ-EMG-292
func tools() []reference.Tool {
	listed := mcp.NewServer().Tools()
	out := make([]reference.Tool, 0, len(listed))
	for _, t := range listed {
		out = append(out, reference.Tool{Name: t.Name, Description: t.Description})
	}
	return out
}
