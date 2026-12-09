// ENGMODEL-OWNER-UNIT: FU-CODE-HEALTH
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
)

// checkArgs are the parsed arguments of enghealth check.
type checkArgs struct {
	options engmodel.HealthCheckOptions
	format  string
	out     string
}

// checkSynopsis is the command line of enghealth check.
const checkSynopsis = "enghealth check --model <engmod.yml> [--base REV | base...head] [--head REV] [--tier t] [--format text|json|sarif] [--out file] [--cache] [--no-cache] [paths...]"

// checkGuide says what enghealth check compares and when it fails.
const checkGuide = `enghealth check compares the changed source files with a base revision and
fails only on a regression (ADR-EMG-053, ADR-EMG-059): a new or worsened
finding of severity high. A finding is worsened when its severity rose or its
metric grew by at least 20 percent; a renamed or moved function with the same
body is not new, and a waived finding is never a regression. The comparison is
with the merge base of --base and the head, as git diff base...head does; the
base file is read with git show and nothing is checked out. The check also
fails on a changed file below the floor of 10.0 that no baseline entry covers,
on a changed file that was skipped or gained syntax errors, and on a policy
weakening without a recorded policyDecision, where those codes are errors.

  enghealth check --model engmod.yml                        # uncommitted work against HEAD
  enghealth check --model engmod.yml --base origin/main     # the work tree against a branch
  enghealth check --model engmod.yml --base origin/main...HEAD --format sarif --out regressions.sarif
  enghealth check --model engmod.yml --base v1.2.0 --head HEAD~1 --tier product internal/health

health.regression is a warning below product and an error from product (from
mvp with the safety bundle). Each blocking regression is printed as
  file:line function: code (new|worsened) metric before -> metric after
json is the delta report engmod-health-delta/1; sarif has the regressions as
results. The limits, excludes, waivers and the result cache are those of scan.

Exit codes: 0 no regression, or only warnings at the tier; 1 a regression, a
skipped or newly broken changed file, a file below the floor or an unrecorded
policy weakening that is an error at the tier; 2 a setup error, never a pass
(the model does not load, a bad flag, tier, path or revision, no git work
tree, a base the clone lacks: fetch more history, for example fetch-depth: 0
in CI). The rules are the package documentation of internal/health
(go doc ./internal/health).
`

// parseCheckArgs parses the flags of enghealth check. The exit code is -1
// when the arguments are fine and the check should run.
//
// TRLC-LINKS: REQ-EMG-158
func parseCheckArgs(args []string, stderr io.Writer) (checkArgs, int) {
	flags := flag.NewFlagSet("enghealth check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var a checkArgs
	flags.StringVar(&a.options.ManifestPath, "model", "", "path to the engmod.yml manifest")
	flags.StringVar(&a.options.Base, "base", "", "revision to compare with, or base...head (default HEAD: the uncommitted work)")
	flags.StringVar(&a.options.Head, "head", "", "revision to check (default: the working tree)")
	flags.StringVar(&a.options.Tier, "tier", "", "check at this life-cycle tier instead of the one the manifest declares")
	flags.StringVar(&a.format, "format", "text", "output format: text, json or sarif")
	flags.StringVar(&a.out, "out", "", "write the output to this file instead of stdout")
	flags.BoolVar(&a.options.NoCache, "no-cache", false, "do not read or write the result cache under .engmod/cache/health")
	flags.BoolVar(&a.options.UseCache, "cache", false, "use the result cache although CI is set (it is off in CI by default)")
	flags.Usage = cliflags.Usage(flags, checkSynopsis, checkGuide)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return a, exitOK
		}
		return a, exitUsage
	}
	if code := a.validate(flags.Usage, stderr); code >= 0 {
		return a, code
	}
	a.options.Paths = flags.Args()
	a.options.Notes = stderr
	return a, -1
}

// validate checks the parsed flags: the exit code is -1 when they are fine.
//
// TRLC-LINKS: REQ-EMG-158
func (a checkArgs) validate(usage func(), stderr io.Writer) int {
	if !validFormat(a.format) {
		fmt.Fprintf(stderr, "enghealth check: unknown format %q; use text, json or sarif\n", a.format)
		return exitUsage
	}
	if strings.TrimSpace(a.options.ManifestPath) == "" {
		usage()
		return exitUsage
	}
	if a.options.UseCache && a.options.NoCache {
		fmt.Fprintln(stderr, "enghealth check: --cache and --no-cache cannot be combined")
		return exitUsage
	}
	return -1
}

// renderCheck renders a report in a format.
//
// TRLC-LINKS: REQ-EMG-157, REQ-EMG-158
func renderCheck(report engmodel.HealthCheckReport, format string) ([]byte, error) {
	switch format {
	case "json":
		return engmodel.EncodeHealthCheck(report)
	case "sarif":
		return engmodel.HealthCheckSARIF(report)
	}
	return []byte(renderCheckText(report)), nil
}

// runCheck compares the changed files with a base revision and fails on a
// regression that is an error at the tier. Exit 0: no regression, or only
// regressions that are warnings at the tier. Exit 1: at least one regression
// that is an error, a changed file that was skipped (too large, not a regular
// file) where a regression is an error, or a weakening of the health policy
// against the base revision that no policyDecision records where
// health.policy_weakened is an error. Exit 2: a setup error (the model does not load, a bad flag,
// tier, path or revision, an unavailable base, no git work tree, an unwritable
// output), which is never a pass.
//
// TRLC-LINKS: REQ-EMG-156, REQ-EMG-158
// ENGMODEL-LINKS: FU-CODE-HEALTH, IF-CLI-ENGHEALTH
func runCheck(args []string, stdout, stderr io.Writer) int {
	a, code := parseCheckArgs(args, stderr)
	if code >= 0 {
		return code
	}
	report, err := engmodel.CheckHealth(a.options)
	if err != nil {
		fmt.Fprintln(stderr, "enghealth check:", safeText(err.Error()))
		return exitUsage
	}
	data, err := renderCheck(report, a.format)
	if err != nil {
		fmt.Fprintln(stderr, "enghealth check: render:", safeText(err.Error()))
		return exitUsage
	}
	if err := writeOutput(data, a.out, stdout); err != nil {
		fmt.Fprintln(stderr, "enghealth check: write output:", safeText(err.Error()))
		return exitUsage
	}
	return checkVerdict(report, a.format == "text" && strings.TrimSpace(a.out) == "", stderr)
}

// checkVerdict returns the exit code of a report. When it fails and the text
// summary is not already on stdout, the regressions are printed to stderr, so
// that a log shows what failed whatever the format of the output file.
//
// TRLC-LINKS: REQ-EMG-156, REQ-EMG-158
func checkVerdict(report engmodel.HealthCheckReport, textOnStdout bool, stderr io.Writer) int {
	if !report.Failed {
		return exitOK
	}
	if !textOnStdout {
		fmt.Fprint(stderr, regressionLines(report), floorLines(report), failureLines(report))
	}
	fmt.Fprintf(stderr, "enghealth check: %s\n", failureSummary(report))
	return exitFail
}

// failureSummary is the last line of a failed check: the regressions that are
// errors at the tier, and what else failed it.
//
// TRLC-LINKS: REQ-EMG-155, REQ-EMG-156, REQ-EMG-158
func failureSummary(r engmodel.HealthCheckReport) string {
	parts := []string{}
	if len(r.Blocking) > 0 {
		parts = append(parts, fmt.Sprintf("%d regression(s) are errors at tier %s", len(r.Blocking), tierName(r.Tier)))
	}
	if n := skippedErrors(r); n > 0 {
		parts = append(parts, fmt.Sprintf("%d changed file(s) were skipped and were not analysed", n))
	}
	if n := floorErrors(r); n > 0 {
		parts = append(parts, fmt.Sprintf("%d changed file(s) are below the floor and no baseline entry covers them", n))
	}
	if n := policyErrors(r); n > 0 {
		parts = append(parts, fmt.Sprintf("%d weakening(s) of the health policy against the base revision are not recorded by a policyDecision", n))
	}
	return strings.Join(parts, "; ")
}

// skippedErrors counts the skipped changed files that fail the report: all of
// them where a regression is an error, else none.
//
// TRLC-LINKS: REQ-EMG-156, REQ-EMG-158
func skippedErrors(r engmodel.HealthCheckReport) int {
	if r.RegressionLevel != "error" {
		return 0
	}
	return len(r.Skipped)
}

// floorErrors counts the changed files below the floor that no baseline entry
// covers when that is an error at the tier.
//
// TRLC-LINKS: REQ-EMG-210
func floorErrors(r engmodel.HealthCheckReport) int {
	if r.FloorLevel != "error" {
		return 0
	}
	return len(r.BelowFloor)
}

// policyErrors counts the weakenings of the health policy that fail the report.
//
// TRLC-LINKS: REQ-EMG-155, REQ-EMG-158
func policyErrors(r engmodel.HealthCheckReport) int {
	if r.PolicyLevel != "error" || r.PolicyDecision != "" {
		return 0
	}
	return len(r.Policy)
}

// floorLines lists the changed files below the floor, one per line.
//
// TRLC-LINKS: REQ-EMG-210
func floorLines(r engmodel.HealthCheckReport) string {
	var b strings.Builder
	for _, f := range r.BelowFloor {
		fmt.Fprintf(&b, "  %s\n", safeText(f.Message()))
	}
	return b.String()
}

// floorSection is the text section of the changed files below the floor, or
// nothing when there is none.
//
// TRLC-LINKS: REQ-EMG-210
func floorSection(r engmodel.HealthCheckReport) string {
	if len(r.BelowFloor) == 0 {
		return ""
	}
	return fmt.Sprintf("\nfiles below the floor (%d, %s at tier %s):\n%s", len(r.BelowFloor), r.FloorLevel, tierName(r.Tier), floorLines(r))
}

// failureLines lists the skipped files and the policy weakenings, one per line.
//
// TRLC-LINKS: REQ-EMG-155, REQ-EMG-156, REQ-EMG-158
func failureLines(r engmodel.HealthCheckReport) string {
	var b strings.Builder
	for _, s := range r.Skipped {
		fmt.Fprintf(&b, "  skipped %s: %s\n", safeText(s.Path), safeText(s.Reason))
	}
	for _, c := range r.Policy {
		fmt.Fprintf(&b, "  policy weakened (%s): %s\n", safeText(c.Aspect), safeText(c.Message))
	}
	return b.String()
}

// writeOutput writes data to the file out through writeFileAtomic, or to
// stdout when out is empty.
//
// TRLC-LINKS: REQ-EMG-158
func writeOutput(data []byte, out string, stdout io.Writer) error {
	if strings.TrimSpace(out) != "" {
		return writeFileAtomic(out, data)
	}
	_, err := stdout.Write(data)
	return err
}

// shortRev abbreviates a commit id for the text summary.
//
// TRLC-LINKS: REQ-EMG-158
func shortRev(rev string) string {
	if len(rev) > 12 {
		return rev[:12]
	}
	return rev
}

// scoreText renders a file score and band, or "-" for a side that is absent.
//
// TRLC-LINKS: REQ-EMG-158
func scoreText(score *float64, band string) string {
	if score == nil {
		return "-"
	}
	return fmt.Sprintf("%.1f %s", *score, band)
}

// regressionLines lists the regressions, one per entry: file:line, function,
// code, before -> after and the message.
//
// TRLC-LINKS: REQ-EMG-156, REQ-EMG-158
func regressionLines(r engmodel.HealthCheckReport) string {
	var b strings.Builder
	for _, e := range r.Blocking {
		fmt.Fprintf(&b, "  %s:%d %s: %s (%s) %s\n", safeText(e.Path), e.StartLine, safeText(e.Function), e.Code, e.Change, e.Transition())
		fmt.Fprintf(&b, "      %s\n", safeText(e.Message))
	}
	return b.String()
}

// changedFilesText lists the changed files with their score before and after.
//
// TRLC-LINKS: REQ-EMG-158
func changedFilesText(r engmodel.HealthCheckReport) string {
	if len(r.Files) == 0 {
		return "no changed source files\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\nchanged files (%d):\n", len(r.Files))
	for _, f := range r.Files {
		fmt.Fprintf(&b, "  %-40s %s -> %s\n", safeText(f.Path), scoreText(f.ScoreBefore, f.BandBefore), scoreText(f.ScoreAfter, f.BandAfter))
	}
	return b.String()
}

// findingKinds names what the report holds that did not fail it.
//
// TRLC-LINKS: REQ-EMG-158
func findingKinds(r engmodel.HealthCheckReport) []string {
	var kinds []string
	if len(r.Blocking) > 0 {
		kinds = append(kinds, "regressions")
	}
	if len(r.Skipped) > 0 {
		kinds = append(kinds, "skipped files")
	}
	if len(r.BelowFloor) > 0 {
		kinds = append(kinds, "files below the floor")
	}
	if len(r.Policy) > 0 {
		kinds = append(kinds, "policy weakenings")
	}
	return kinds
}

// verdictText is the last line of the text summary.
//
// TRLC-LINKS: REQ-EMG-158
func verdictText(r engmodel.HealthCheckReport) string {
	switch {
	case r.Failed:
		return "result: FAIL, a regression, a skipped file, a file below the floor or an unrecorded policy weakening is an error at this tier\n"
	case len(findingKinds(r)) > 0:
		return "result: ok, the " + strings.Join(findingKinds(r), " and the ") + " only warn at this tier or are recorded by a decision\n"
	}
	return "result: ok, no regressions\n"
}

// renderCheckText is the short summary of a check: the revisions, the changed
// files with their score before and after, the regressions with the level they
// have at the tier, the counts and the verdict.
//
// TRLC-LINKS: REQ-EMG-158
// ENGMODEL-LINKS: FU-CODE-HEALTH, IF-CLI-ENGHEALTH
func renderCheckText(r engmodel.HealthCheckReport) string {
	var b strings.Builder
	base := shortRev(r.Base)
	if base == "" {
		base = "(no commits)"
	}
	fmt.Fprintf(&b, "enghealth check: %s -> %s, tier %s\n", base, shortRev(r.Head), tierName(r.Tier))
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "note: %s\n", safeText(n))
	}
	b.WriteString(changedFilesText(r))
	b.WriteString(regressionSection(r))
	b.WriteString(floorSection(r))
	b.WriteString(failureSection(r))
	c := r.Counts
	fmt.Fprintf(&b, "\nfindings in the changed files: %d new, %d worsened, %d existing, %d waived\n", c.New, c.Worsened, c.Existing, len(r.Waived))
	b.WriteString(verdictText(r))
	return b.String()
}

// regressionSection is the text section of the regressions, or nothing when
// there is none.
//
// TRLC-LINKS: REQ-EMG-158
func regressionSection(r engmodel.HealthCheckReport) string {
	if len(r.Blocking) == 0 {
		return ""
	}
	return fmt.Sprintf("\nregressions (%d, %s at tier %s):\n%s", len(r.Blocking), r.RegressionLevel, tierName(r.Tier), regressionLines(r))
}

// failureSection is the text section of the skipped files and the policy
// weakenings, or nothing when there is none.
//
// TRLC-LINKS: REQ-EMG-155, REQ-EMG-156, REQ-EMG-158
func failureSection(r engmodel.HealthCheckReport) string {
	if len(r.Skipped) == 0 && len(r.Policy) == 0 {
		return ""
	}
	section := fmt.Sprintf("\nskipped files (%s at tier %s) and policy weakenings (%s):\n%s", r.RegressionLevel, tierName(r.Tier), r.PolicyLevel, failureLines(r))
	if r.PolicyDecision != "" && len(r.Policy) > 0 {
		section += fmt.Sprintf("  the weakening is recorded by decision %s\n", safeText(r.PolicyDecision))
	}
	return section
}
