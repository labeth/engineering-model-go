// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package main

// engkicad checks the KiCad sources of the electronics document against the
// model and writes the files generated from it (ADR-EMG-310). `engkicad
// check` reads the .kicad_sch hierarchy and the XML netlist of each board and
// prints the electronics diagnostics, the same engdoc and engtrace report.
// `engkicad rules` writes the .kicad_dru of the layout constraints and
// `engkicad rust`, `c`, `go`, `ts`, `py` and `sv` the constants of the
// hardware interfaces in each language (generate_langs.go); with --check
// they write nothing and fail when a file differs.

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// Exit codes: 0 no error, 1 an error finding or a stale file, 2 a usage or
// input error.
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

// streams are the standard streams of a run.
type streams struct {
	out, err io.Writer
}

// command is one engkicad subcommand.
type command struct {
	summary string
	run     func(args []string, s streams) int
}

var commands = map[string]command{
	"check": {summary: "check the KiCad sources of the boards against the model", run: runCheck},
	"rules": {summary: "write the .kicad_dru of the layout constraints (electronics.generate.kicadRules and each board's rules)", run: runGenerate("rules")},
}

// TRLC-LINKS: REQ-EMG-311, REQ-EMG-319, REQ-EMG-321
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func main() {
	os.Exit(run(os.Args[1:], streams{out: os.Stdout, err: os.Stderr}))
}

// run dispatches to the subcommand named by args[0].
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func run(args []string, s streams) int {
	if len(args) == 0 {
		usage(s.err)
		return exitUsage
	}
	switch args[0] {
	case "-h", "--help", "help":
		usage(s.out)
		return exitOK
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprintf(s.err, "engkicad: unknown command %q\n", args[0])
		usage(s.err)
		return exitUsage
	}
	return cmd.run(args[1:], s)
}

// guide says what engkicad does.
const guide = `engkicad checks a KiCad design against the electronics document of the model
(documents.electronics): every sheet and symbol in a block, the EM_BLOCK,
EM_IF, EM_REQ and EM_PART properties resolving, the connector pins of the
interface ports on their nets, the rail budgets, the power inputs on rails,
the supply voltages within the part ratings, unique I2C addresses per bus,
complete parts and a simulator for each board that covers every part the
firmware sees (the ENGMODEL-SIMULATES markers of the code under the model
folder). It reads the .kicad_sch files directly and the nets from the XML
netlist of each board:

  kicad-cli sch export netlist --format kicadxml -o hw/board.net.xml hw/board.kicad_sch
  engkicad check --model engmod.yml
  engkicad rules --model engmod.yml          # writes electronics.generate.kicadRules
  engkicad rust --model engmod.yml --check   # fails when the Rust constants drift
  engkicad c --model engmod.yml              # the C header; go, ts, py and sv alike
`

// usage prints the command list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func usage(w io.Writer) {
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Fprintln(w, "usage: engkicad <command> --model <engmod.yml> [flags]")
	fmt.Fprintln(w)
	fmt.Fprint(w, guide)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, name := range names {
		fmt.Fprintf(w, "  %-8s %s\n", name, commands[name].summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "run engkicad <command> -h for the flags of a command")
}

// loadModel loads the model of --model, or reports why it cannot.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FU-MODEL-LOADER
func loadModel(path string, s streams) (model.Bundle, bool) {
	if strings.TrimSpace(path) == "" {
		fmt.Fprintln(s.err, "engkicad: --model is required")
		return model.Bundle{}, false
	}
	b, err := model.LoadBundle(path)
	if err != nil {
		fmt.Fprintln(s.err, "error:", err)
		return model.Bundle{}, false
	}
	if !b.Sources.Has("electronics") {
		fmt.Fprintln(s.err, "engkicad: the model names no electronics document (documents.electronics in engmod.yml)")
		return model.Bundle{}, false
	}
	return b, true
}

// runCheck runs engkicad check.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-312, REQ-EMG-313, REQ-EMG-314, REQ-EMG-315, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318, REQ-EMG-340, REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD, FLOW-ELECTRONICS-CHECK, DO-MODEL-DIAGNOSTICS
func runCheck(args []string, s streams) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(s.err)
	modelPath := fs.String("model", "", "path to engmod.yml manifest")
	format := fs.String("format", "text", "output format: text or json")
	if fs.Parse(args) != nil {
		return exitUsage
	}
	b, ok := loadModel(*modelPath, s)
	if !ok {
		return exitUsage
	}
	scan := electronics.Scan(b)
	diags := append(validate.ElectronicsDiagnostics(b), scan.Diagnostics...)
	diags = validate.SortDiagnostics(validate.ApplyTierPolicy(b, append(diags, codescan.SimulatorDiagnostics(b, scan)...)))
	printDiagnostics(s, diags, *format)
	if validate.HasErrors(diags) {
		return exitFail
	}
	return exitOK
}

// printDiagnostics prints the findings as text lines with their fixes, or
// as a JSON list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func printDiagnostics(s streams, diags []validate.Diagnostic, format string) {
	if format == "json" {
		enc := json.NewEncoder(s.out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(append([]validate.Diagnostic{}, diags...))
		return
	}
	for _, d := range diags {
		fmt.Fprintln(s.out, d.Line())
		if d.Remedy != "" {
			fmt.Fprintln(s.out, "  fix:", d.Remedy)
		}
	}
	if len(diags) == 0 {
		fmt.Fprintln(s.out, "ok: no electronics findings")
	}
}

// runGenerate is engkicad rules, rust, c, go, ts, py or sv: it writes the
// generated files of the subcommand, or with --check compares them.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD, FLOW-ELECTRONICS-OUTPUTS
func runGenerate(name string) func(args []string, s streams) int {
	return func(args []string, s streams) int {
		fs := flag.NewFlagSet(name, flag.ContinueOnError)
		fs.SetOutput(s.err)
		modelPath := fs.String("model", "", "path to engmod.yml manifest")
		check := fs.Bool("check", false, "write nothing; exit 1 when a file differs from what the model generates")
		if fs.Parse(args) != nil {
			return exitUsage
		}
		b, ok := loadModel(*modelPath, s)
		if !ok {
			return exitUsage
		}
		if !validModel(b, s) {
			return exitFail
		}
		return generate(b, genRequest{command: name, check: *check}, s)
	}
}

// validModel reports whether the electronics document has no error at the
// tier; it prints the errors otherwise, and the generators then write
// nothing (INV-MODEL-GENERATION-ONLY-WHEN-VALID).
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, DO-MODEL-DIAGNOSTICS
func validModel(b model.Bundle, s streams) bool {
	diags := validate.SortDiagnostics(validate.ApplyTierPolicy(b, validate.ElectronicsDiagnostics(b)))
	if !validate.HasErrors(diags) {
		return true
	}
	for _, d := range diags {
		if d.Severity == validate.SeverityError {
			fmt.Fprintln(s.err, d.Line())
		}
	}
	fmt.Fprintln(s.err, "engkicad: the electronics document has errors (engkicad check lists them with their fixes); nothing is written")
	return false
}

// genRequest is the engkicad subcommand whose generated files a run
// writes, and whether it only checks them.
type genRequest struct {
	command string
	check   bool
}

// generate writes or checks the generated files of a subcommand; the
// worst exit code of the files is the run's.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func generate(b model.Bundle, req genRequest, s streams) int {
	root := filepath.Dir(b.ManifestPath)
	code, found := exitOK, false
	for _, g := range electronics.GeneratedFiles(b) {
		if g.Command != req.command {
			continue
		}
		found = true
		code = max(code, req.run()(g, root, s))
	}
	if !found {
		fmt.Fprintf(s.err, "engkicad: the electronics document names no file engkicad %s writes: set %s\n", req.command, fieldOf(req.command))
		return exitUsage
	}
	return code
}

// run is what the request does with each generated file: check it, or
// write it.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (req genRequest) run() func(electronics.Generated, string, streams) int {
	if req.check {
		return checkGenerated
	}
	return writeGenerated
}

// checkGenerated reports whether a generated file is current.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func checkGenerated(g electronics.Generated, root string, s streams) int {
	if g.Stale(root) {
		fmt.Fprintf(s.err, "%s is stale: run engkicad without --check to regenerate it\n", g.Path)
		return exitFail
	}
	fmt.Fprintf(s.out, "ok: %s is current\n", g.Path)
	return exitOK
}

// writeGenerated writes a generated file inside the model folder. The write
// goes through an os.Root of the model folder, so a symlinked folder or
// target that leads out of it is refused instead of followed.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func writeGenerated(g electronics.Generated, root string, s streams) int {
	rel := filepath.FromSlash(g.Path)
	if !filepath.IsLocal(rel) {
		fmt.Fprintf(s.err, "engkicad: %s is outside the model folder\n", g.Path)
		return exitUsage
	}
	if err := writeInRoot(root, rel, []byte(g.Content)); err != nil {
		fmt.Fprintln(s.err, "error:", err)
		return exitFail
	}
	fmt.Fprintf(s.out, "wrote %s\n", g.Path)
	return exitOK
}

// writeInRoot writes the file rel below root through an os.Root, making its
// folders; no symlink on the way may leave root.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func writeInRoot(root, rel string, data []byte) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := r.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		return err
	}
	return r.WriteFile(rel, data, 0o644)
}
