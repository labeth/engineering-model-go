// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package main

// engkani records Kani proof runs as evidence for the trace (ADR-EMG-252).
// `engkani record` reads the output of one `cargo kani` run of one crate and
// writes one row per harness into generated/kani/results.json next to the
// model: crate, harness, verdict, checks, failed and unreachable checks, the
// cover results, the unwind bound and the sha256 of the crate's sources. It
// never runs Kani itself: CI runs cargo kani (pinned and installed by the
// project) and pipes or saves its output, so the evidence names exactly the
// run that produced it.

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/codemap"
	"github.com/labeth/engineering-model-go/internal/kani"
)

// Exit codes: 0 recorded and every harness passed, 1 recorded with a failed
// harness or the record could not be written, 2 a usage or input error.
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

// streams are the standard streams of a run.
type streams struct {
	in       io.Reader
	out, err io.Writer
}

// command is one engkani subcommand.
type command struct {
	summary string
	run     func(args []string, s streams) int
}

var commands = map[string]command{
	"record": {summary: "record the output of a cargo kani run of one crate in generated/kani/results.json", run: runRecord},
}

// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, IF-CLI-ENGKANI
func main() {
	os.Exit(run(os.Args[1:], streams{in: os.Stdin, out: os.Stdout, err: os.Stderr}))
}

// run dispatches to the subcommand named by args[0].
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, IF-CLI-ENGKANI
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
		fmt.Fprintf(s.err, "engkani: unknown command %q\n", args[0])
		usage(s.err)
		return exitUsage
	}
	return cmd.run(args[1:], s)
}

// usage prints the command list.
// TRLC-LINKS: REQ-EMG-254
func usage(w io.Writer) {
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Fprintln(w, "usage: engkani <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, name := range names {
		fmt.Fprintf(w, "  %-10s %s\n", name, commands[name].summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "run engkani <command> -h for the flags of a command")
}

// recordArgs are the flags of engkani record.
type recordArgs struct {
	modelPath, crate, log, results string
	defaultUnwind                  int
}

// recordSynopsis is the command line of engkani record.
const recordSynopsis = "engkani record --model <engmod.yml> --crate <dir> [--log <cargo kani output>|-] [--default-unwind N] [--results <path>]"

// recordGuide says what engkani record writes and how a run is recorded.
const recordGuide = `engkani record reads the output of one cargo kani run of one crate and writes
one row per harness into generated/kani/results.json next to the model. It
never runs Kani: CI runs the pinned Kani and saves or pipes its output, and a
second record of a crate replaces its rows.

  (cd crates/pay && cargo kani --default-unwind 8) 2>&1 | tee kani.log
  engkani record --model engmod.yml --crate crates/pay --log kani.log --default-unwind 8
  git add generated/kani/results.json

Exit codes: 0 every harness passed; 1 a harness failed (it is recorded) or the
record could not be written; 2 a usage error, a directory without a crate,
output without a harness, or a cut output (the final Complete - ... line names
more harnesses than the output holds). The record, the trace results and the
proof rules are the package documentation of internal/kani
(go doc ./internal/kani).
`

// parseRecordFlags parses the record flags; done is true when the command
// ends with code.
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, IF-CLI-ENGKANI
func parseRecordFlags(args []string, stderr io.Writer) (a recordArgs, code int, done bool) {
	flags := flag.NewFlagSet("engkani record", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&a.modelPath, "model", "", "path to the engmod.yml manifest; the record is written next to it")
	flags.StringVar(&a.crate, "crate", "", "directory of the crate that cargo kani ran in (a Cargo.toml with [package])")
	flags.StringVar(&a.log, "log", "-", "file with the complete output of the cargo kani run; - reads standard input")
	flags.IntVar(&a.defaultUnwind, "default-unwind", 0, "the --default-unwind the run used; recorded for each harness without #[kani::unwind]")
	flags.StringVar(&a.results, "results", "", "run record to update; defaults to "+kani.ResultsPath+" next to the model")
	flags.Usage = cliflags.Usage(flags, recordSynopsis, recordGuide)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return a, exitOK, true
		}
		return a, exitUsage, true
	}
	if flags.NArg() > 0 || !a.complete() {
		flags.Usage()
		return a, exitUsage, true
	}
	return a, exitOK, false
}

// complete reports whether the model and the crate are named and the default
// unwind bound is not negative.
// TRLC-LINKS: REQ-EMG-254
func (a recordArgs) complete() bool {
	named := strings.TrimSpace(a.modelPath) != "" && strings.TrimSpace(a.crate) != ""
	return named && a.defaultUnwind >= 0
}

// runRecord records one cargo kani run.
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, IF-CLI-ENGKANI
func runRecord(args []string, s streams) int {
	a, code, done := parseRecordFlags(args, s.err)
	if done {
		return code
	}
	rec, err := newRecording(a)
	if err == nil {
		err = rec.parse(s.in)
	}
	if err != nil {
		fmt.Fprintln(s.err, "engkani record:", err)
		return exitUsage
	}
	rows := rec.rows()
	if err := rec.write(rows); err != nil {
		fmt.Fprintln(s.err, "engkani record:", err)
		return exitFail
	}
	return rec.report(s, rows)
}

// report prints what was recorded and returns 1 when a harness failed.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) report(s streams, rows []kani.Row) int {
	failed := 0
	for _, row := range rows {
		failed += noteRow(s.err, row)
	}
	fmt.Fprintf(s.out, "recorded %d harnesses of crate %s (%d passed, %d failed) in %s\n", len(rows), r.crateName, len(rows)-failed, failed, r.resultsRel())
	if failed > 0 {
		return exitFail
	}
	return exitOK
}

// noteRow prints a failed row and a row the record could not locate; it
// returns 1 for a failed row.
// TRLC-LINKS: REQ-EMG-254
func noteRow(w io.Writer, row kani.Row) int {
	if row.File == "" {
		fmt.Fprintf(w, "note: harness %s was not found in the crate sources; the trace cannot attribute it\n", row.Harness)
	}
	if row.Verdict == kani.VerdictSuccessful {
		return 0
	}
	fmt.Fprintf(w, "FAIL %s: %s\n", row.Harness, strings.Join(row.Failures, "; "))
	return 1
}

// recording is one engkani record run.
type recording struct {
	args                     recordArgs
	modelDir, crateDir       string
	crateRel, crateName, sha string
	resultsPath              string
	run                      kani.Run
	harnesses                map[string]located
}

// located is a harness found in the crate sources.
type located struct {
	file   string
	line   int
	unwind int
}

// newRecording resolves the model directory and the crate, hashes the crate
// and finds its harnesses.
// TRLC-LINKS: REQ-EMG-254
func newRecording(a recordArgs) (*recording, error) {
	if _, err := os.Stat(a.modelPath); err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}
	modelDir, err := filepath.Abs(filepath.Dir(a.modelPath))
	if err != nil {
		return nil, err
	}
	crateDir, err := filepath.Abs(a.crate)
	if err != nil {
		return nil, err
	}
	name, ok := kani.PackageName(filepath.Join(crateDir, "Cargo.toml"))
	if !ok {
		return nil, fmt.Errorf("%s has no Cargo.toml with a [package] table", a.crate)
	}
	rec := &recording{args: a, modelDir: modelDir, crateDir: crateDir, crateName: name, resultsPath: a.results}
	rec.crateRel = rec.relToModel(crateDir)
	if rec.resultsPath == "" {
		rec.resultsPath = filepath.Join(modelDir, filepath.FromSlash(kani.ResultsPath))
	}
	if rec.sha, err = kani.SourceHash(crateDir); err != nil {
		return nil, fmt.Errorf("hash crate sources: %w", err)
	}
	loc := &locator{crateDir: crateDir, rel: rec.relToModel, found: map[string]located{}}
	err = loc.walk()
	rec.harnesses = loc.found
	return rec, err
}

// relToModel is a path relative to the model directory, with slashes.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) relToModel(abs string) string {
	rel, err := filepath.Rel(r.modelDir, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

// resultsRel is the record path as printed.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) resultsRel() string { return r.relToModel(r.resultsPath) }

// parse reads the cargo kani output from the log file or stdin.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) parse(stdin io.Reader) error {
	in := stdin
	if r.args.log != "-" {
		f, err := os.Open(r.args.log)
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	run, err := kani.Parse(in)
	r.run = run
	return err
}

// rows are the record rows of the parsed run.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) rows() []kani.Row {
	rows := make([]kani.Row, 0, len(r.run.Harnesses))
	for _, h := range r.run.Harnesses {
		row := kani.Row{
			Crate: r.crateName, CrateDir: r.crateRel, Harness: h.Harness, Verdict: h.Verdict,
			Checks: h.Checks, FailedChecks: h.Failed, UnreachableChecks: h.Unreachable, Covers: h.Covers,
			Failures: h.Failures, VacuousChecks: h.Vacuous, SourceSha256: r.sha,
		}
		if loc, ok := r.harnesses[h.Harness]; ok {
			row.File, row.Line = loc.file, loc.line
			row.Unwind, row.UnwindSource = loc.unwind, kani.UnwindAttribute
		}
		if row.Unwind == 0 && r.args.defaultUnwind > 0 {
			row.Unwind, row.UnwindSource = r.args.defaultUnwind, kani.UnwindDefault
		}
		if row.Unwind == 0 {
			row.UnwindSource = ""
		}
		rows = append(rows, row)
	}
	return rows
}

// write merges the rows into the run record.
// TRLC-LINKS: REQ-EMG-254
func (r *recording) write(rows []kani.Row) error {
	old, err := kani.ReadResults(r.resultsPath)
	if err != nil && !errors.Is(err, kani.ErrNoResults) {
		return err
	}
	return old.Merge(r.run, rows).Write(r.resultsPath)
}

// locator finds every harness of a crate's Rust files by the path Kani
// prints for it.
type locator struct {
	crateDir string
	rel      func(string) string
	found    map[string]located
}

// walk reads the Rust files of the crate.
// TRLC-LINKS: REQ-EMG-254
func (l *locator) walk() error {
	return filepath.WalkDir(l.crateDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return skipDir(l.crateDir, path, d.Name())
		}
		if !strings.HasSuffix(d.Name(), ".rs") {
			return nil
		}
		return l.add(path)
	})
}

// skipDir leaves out target/, dot-directories and nested crates.
// TRLC-LINKS: REQ-EMG-254
func skipDir(crateDir, path, name string) error {
	if path == crateDir {
		return nil
	}
	if name == "target" || strings.HasPrefix(name, ".") {
		return filepath.SkipDir
	}
	if _, ok := kani.PackageName(filepath.Join(path, "Cargo.toml")); ok {
		return filepath.SkipDir
	}
	return nil
}

// add records the harnesses of one Rust file.
// TRLC-LINKS: REQ-EMG-254
func (l *locator) add(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !strings.Contains(string(data), "kani::proof") {
		return nil
	}
	facts, err := codemap.KaniFactsOf(data)
	if err != nil {
		return err
	}
	module := kani.FileModule(l.crateDir, path)
	for _, h := range facts.Harnesses {
		l.found[kani.HarnessPath(module, h.Module, h.Name)] = located{file: l.rel(path), line: h.Line, unwind: h.Unwind}
	}
	return nil
}
