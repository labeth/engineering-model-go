// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
// Command engprocess exports the process and method documents of a model,
// composed with the dependencies they name, as the process projection JSON
// (engmod-process-projection/1), computes the standards coverage, renders
// the standards mappings as Gemara mapping documents and checks the flow
// versions against an earlier revision (ADR-EMG-264).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/validate"
)

const usageText = `usage:
  engprocess export   --model <engmod.yml> [--out <file>] [--workspace off|<path>] [--lock check|write]
  engprocess coverage --model <engmod.yml> [--flow <ref>]... [--tier <tier>] [--bundle <bundle>]... [--standard <ref>]... [--confirmed-only] [--out <file>]
  engprocess gemara   --model <engmod.yml> --out-dir <dir> [--author <name>] [--author-id <id>] [--version <v>] [--date <date>]
  engprocess versions --model <engmod.yml> --base <git ref> [--repo <dir>]

commands:
  export     write the composed process projection as JSON
  coverage   count the clauses each standard's flows cover
  gemara     write one Gemara mapping document per standard
  versions   fail when a flow bumps its version less than its changes need

` + processGuide

// processGuide says what each subcommand writes and checks.
const processGuide = `export writes the composed process of the model and its dependencies as the
process projection, engmod-process-projection/1 JSON. Every reference is
canonical (<module path>::ID, ::PROC-ID/STEP, ::STD-ID/CLAUSE); one that does
not resolve keeps its text and has a diagnostic. Only what the selected
publications expose is exported, lists are sorted and paths are relative to
the model directory, so the export is reproducible. It exits 1 on an error.

coverage counts, per standard, the clauses covered, partly covered, not
applicable, handled by an external flow and the gaps, for every flow or the
flows given with --flow rolled up through their subflows, at --tier and
--bundle.

gemara writes one OpenSSF Gemara mapping document per standard that has a
mapping (process-mapping-<standard>.yaml).

versions compares the flows with the model at --base (the previous release
tag) and fails with process.flow_version_unbumped when a flow bumps less than
its changes need; engws release-check runs the same check and also needs the
release tag to bump at least as much as the largest flow change.

The fields and rules of the process and method documents are the comments of
internal/model/schema/process.cue and method.cue, listed in docs/data-model.md.`

// main runs engprocess and exits with its code: 0 ok, 1 an error
// diagnostic or a failed check, 2 a usage or input error.
// TRLC-LINKS: REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// listFlag is a repeatable string flag.
type listFlag []string

// String joins the values.
// TRLC-LINKS: REQ-EMG-269
func (l *listFlag) String() string { return strings.Join(*l, ",") }

// Set adds a value.
// TRLC-LINKS: REQ-EMG-269
func (l *listFlag) Set(v string) error {
	if v = strings.TrimSpace(v); v != "" {
		*l = append(*l, v)
	}
	return nil
}

// args are the flags of every subcommand.
type args struct {
	model, out, outDir, tier, base, repo string
	author, authorID, version, date      string
	flows, bundles, standards            listFlag
	confirmedOnly                        bool
}

// subcommands maps each subcommand to its runner.
var subcommands = map[string]func(a args, stdout, stderr io.Writer) int{
	"export": runExport, "coverage": runCoverage, "gemara": runGemara, "versions": runVersions,
}

// run parses the command line and runs the subcommand.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-270, REQ-EMG-271, REQ-EMG-272
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS
func run(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 || subcommands[argv[0]] == nil {
		fmt.Fprintln(stderr, usageText)
		return helpCode(argv)
	}
	a, err := parse(argv[0], argv[1:], stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	return subcommands[argv[0]](a, stdout, stderr)
}

// helpCode is the exit code of a command line without a known subcommand: 0
// when it asked for the help, else 2.
// TRLC-LINKS: REQ-EMG-270
func helpCode(argv []string) int {
	if len(argv) > 0 && slices.Contains([]string{"-h", "--help", "help"}, argv[0]) {
		return 0
	}
	return 2
}

// parse reads the flags of a subcommand and applies --workspace and --lock.
// TRLC-LINKS: REQ-EMG-063, REQ-EMG-064, REQ-EMG-270
func parse(name string, argv []string, stderr io.Writer) (args, error) {
	var a args
	fs := flag.NewFlagSet("engprocess "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&a.model, "model", "", "path to engmod.yml")
	fs.StringVar(&a.out, "out", "", "output file (default stdout)")
	fs.StringVar(&a.outDir, "out-dir", "", "output directory of the Gemara mapping documents")
	fs.StringVar(&a.tier, "tier", "", "count only what applies at this tier (poc, prototype, mvp, product, operational)")
	fs.Var(&a.bundles, "bundle", "count only what applies with this bundle (repeatable)")
	fs.Var(&a.flows, "flow", "roll the coverage up from this flow, a canonical reference <module path>::PROC-ID (repeatable)")
	fs.Var(&a.standards, "standard", "report this standard only, a canonical reference <module path>::STD-ID (repeatable)")
	fs.BoolVar(&a.confirmedOnly, "confirmed-only", false, "count confirmed mappings only")
	fs.StringVar(&a.base, "base", "", "git ref of the earlier revision, normally the previous release tag")
	fs.StringVar(&a.repo, "repo", "", "git repository of the model (default the directory of --model)")
	fs.StringVar(&a.author, "author", "", "Gemara metadata.author.name")
	fs.StringVar(&a.authorID, "author-id", "", "Gemara metadata.author.id")
	fs.StringVar(&a.version, "version", "", "Gemara metadata.version")
	fs.StringVar(&a.date, "date", "", "Gemara metadata.date (RFC 3339)")
	env := cliflags.Register(fs)
	fs.Usage = func() { fmt.Fprintln(stderr, usageText); fs.PrintDefaults() }
	if err := fs.Parse(argv); err != nil {
		return a, err
	}
	if strings.TrimSpace(a.model) == "" || fs.NArg() > 0 {
		return a, fmt.Errorf("--model is required and no other argument is allowed\n%s", usageText)
	}
	return a, env.Apply()
}

// load loads the projection of the model, printing its diagnostics.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
func load(a args, stderr io.Writer) (engmodel.ProcessProjection, bool) {
	p, err := engmodel.LoadProcessProjection(a.model, engmodel.ResolutionOptions{})
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return p, false
	}
	for _, d := range p.Diagnostics {
		fmt.Fprintln(stderr, d.Line())
		if fix := d.FixLine(); fix != "" {
			fmt.Fprintln(stderr, fix)
		}
	}
	return p, true
}

// exitOf is 1 when the diagnostics hold an error, else 0.
// TRLC-LINKS: REQ-EMG-270
func exitOf(diags []validate.Diagnostic) int {
	if validate.HasErrors(diags) {
		return 1
	}
	return 0
}

// runExport writes the projection.
// TRLC-LINKS: REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS, DO-PROCESS-PROJECTION
func runExport(a args, stdout, stderr io.Writer) int {
	p, ok := load(a, stderr)
	if !ok {
		return 2
	}
	data, err := engmodel.EncodeProcessProjection(p)
	if err != nil || write(a.out, data, stdout) != nil {
		fmt.Fprintln(stderr, "error: write the projection:", err)
		return 2
	}
	return exitOf(p.Diagnostics)
}

// runCoverage writes the coverage of the selected standards.
// TRLC-LINKS: REQ-EMG-269
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS
func runCoverage(a args, stdout, stderr io.Writer) int {
	p, ok := load(a, stderr)
	if !ok {
		return 2
	}
	coverage := engmodel.ProcessCoverage(p, engmodel.ProcessCoverageOptions{Flows: a.flows, Tier: a.tier, Bundles: a.bundles, Standards: a.standards, ConfirmedOnly: a.confirmedOnly})
	data, err := json.MarshalIndent(coverage, "", "  ")
	if err != nil || write(a.out, append(data, '\n'), stdout) != nil {
		fmt.Fprintln(stderr, "error: write the coverage:", err)
		return 2
	}
	return exitOf(p.Diagnostics)
}

// runGemara writes one Gemara mapping document per mapped standard.
// TRLC-LINKS: REQ-EMG-272
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS
func runGemara(a args, stdout, stderr io.Writer) int {
	if strings.TrimSpace(a.outDir) == "" {
		fmt.Fprintln(stderr, "error: --out-dir is required")
		return 2
	}
	p, ok := load(a, stderr)
	if !ok {
		return 2
	}
	docs, err := engmodel.ProcessGemaraMappingDocuments(p, engmodel.ProcessGemaraOptions{AuthorID: a.authorID, AuthorName: a.author, Version: a.version, Date: a.date})
	if err != nil || writeDocuments(a.outDir, docs) != nil {
		fmt.Fprintln(stderr, "error: write the mapping documents:", err)
		return 2
	}
	fmt.Fprintf(stdout, "engprocess: wrote %d mapping document(s) to %s\n", len(docs), a.outDir)
	return exitOf(p.Diagnostics)
}

// writeDocuments writes each document as <name>.yaml into dir.
// TRLC-LINKS: REQ-EMG-272
func writeDocuments(dir string, docs []engmodel.ProcessGemaraDocument) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, d := range docs {
		if err := os.WriteFile(filepath.Join(dir, d.Name+".yaml"), []byte(d.YAML), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// runVersions compares the flows with the model at a git ref and fails when
// a flow's version bump is smaller than its changes require.
// TRLC-LINKS: REQ-EMG-271
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-CLI-ENGPROCESS
func runVersions(a args, stdout, stderr io.Writer) int {
	if strings.TrimSpace(a.base) == "" {
		fmt.Fprintln(stderr, "error: --base is required")
		return 2
	}
	current, previous, err := revisions(a)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	for _, ch := range engmodel.DiffProcessFlows(previous, current) {
		fmt.Fprintf(stdout, "%s %s -> %s: requires %s, bumped %s\n", ch.Flow, ch.From, ch.To, ch.Required, ch.Actual)
	}
	diags := engmodel.CheckProcessFlowVersions(previous, current)
	for _, d := range diags {
		fmt.Fprintln(stderr, d.Line())
		fmt.Fprintln(stderr, d.FixLine())
	}
	return exitOf(diags)
}

// revisions loads the current model and the model at the base ref.
// TRLC-LINKS: REQ-EMG-271
func revisions(a args) (current, previous engmodel.Bundle, err error) {
	if current, err = engmodel.LoadBundle(a.model); err != nil {
		return current, previous, err
	}
	repo := a.repo
	if repo == "" {
		repo = filepath.Dir(a.model)
	}
	previous, err = engmodel.LoadBundleAtRef(repo, a.base)
	return current, previous, err
}

// write writes data to the file, or to stdout without one.
// TRLC-LINKS: REQ-EMG-270
func write(path string, data []byte, stdout io.Writer) error {
	if strings.TrimSpace(path) == "" {
		_, err := stdout.Write(data)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
