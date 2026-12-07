// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package kani

// The parser of `cargo kani` output (ADR-EMG-252). It reads the regular text
// output of Kani 0.68 (the format documented in the Kani book, "Verification
// results"): a "Checking harness <path>..." line starts each harness, a
// RESULTS: block lists each check with its Status, Description and Location,
// SUMMARY: lines give the counts (" ** F of N failed (U unreachable)" and
// " ** S of C cover properties satisfied (U unreachable)") and
// "VERIFICATION:- SUCCESSFUL" or "VERIFICATION:- FAILED" ends it. The counts
// are Kani's own summary lines; the check list gives the failed descriptions
// and the vacuous checks. The terse format has no check list: its summary
// lines are read the same way.

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Verdicts of a harness run.
const (
	// VerdictSuccessful is a harness whose run reported VERIFICATION:- SUCCESSFUL.
	VerdictSuccessful = "successful"
	// VerdictFailed is a harness whose run reported VERIFICATION:- FAILED.
	VerdictFailed = "failed"
	// VerdictError is a harness whose output ended without a verdict (a
	// crash, a timeout or a cut log): no evidence, counted as failed.
	VerdictError = "error"
)

// Covers is the cover summary of a harness run.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type Covers struct {
	Total         int `json:"total"`
	Satisfied     int `json:"satisfied"`
	Unsatisfiable int `json:"unsatisfiable"`
	Unreachable   int `json:"unreachable"`
}

// HarnessRun is the result of one harness in one `cargo kani` output.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type HarnessRun struct {
	// Harness is the harness path as Kani prints it (verification::check_x).
	Harness string
	Verdict string
	// Checks, Failed and Unreachable count the property checks (covers not
	// included), as Kani's summary reports them.
	Checks, Failed, Unreachable int
	Covers                      Covers
	// Failures are the descriptions of the failed checks.
	Failures []string
	// Vacuous names the checks that show the harness proves less than it
	// says: an unreachable assertion or cover of the harness itself, or an
	// unsatisfiable cover.
	Vacuous []string
}

// Run is one parsed `cargo kani` output.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type Run struct {
	KaniVersion string
	CBMCVersion string
	Harnesses   []HarnessRun
}

var (
	kaniVersionRe    = regexp.MustCompile(`^Kani Rust Verifier (\S+)`)
	cbmcVersionRe    = regexp.MustCompile(`^CBMC (\d+\.\d+\.\d+)\s*$`)
	checkingRe       = regexp.MustCompile(`^Checking harness (.+?)\.\.\.\s*$`)
	checkRe          = regexp.MustCompile(`^Check \d+: (\S.*?)\s*$`)
	statusRe         = regexp.MustCompile(`^\s*- Status: (\S+)`)
	descriptionRe    = regexp.MustCompile(`^\s*- Description: "(.*)"\s*$`)
	failedSummaryRe  = regexp.MustCompile(`^\s*\*\* (\d+) of (\d+) failed(?: \((\d+) unreachable\))?`)
	coverSummaryRe   = regexp.MustCompile(`^\s*\*\* (\d+) of (\d+) cover propert(?:y|ies) satisfied(?: \((\d+) unreachable\))?`)
	verdictRe        = regexp.MustCompile(`^VERIFICATION:- (SUCCESSFUL|FAILED)`)
	completeRe       = regexp.MustCompile(`^Complete - (\d+) successfully verified harness(?:es)?, (\d+) failures?, (\d+) total\.`)
	errNoHarness     = errors.New("the output reports no harness (no \"Checking harness\" line)")
	maxOutputLineLen = 1 << 20
)

// check is one entry of a RESULTS block.
type check struct {
	name, status, description string
}

// parser is the state of one Parse.
type parser struct {
	run     Run
	current *HarnessRun
	checks  []check
	total   int
}

// Parse reads `cargo kani` output. It fails when no harness is reported, or
// when the final "Complete - ..." line names another number of harnesses than
// the output holds (a cut or merged log). A harness without a verdict line is
// VerdictError.
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func Parse(r io.Reader) (Run, error) {
	p := &parser{total: -1}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxOutputLineLen)
	for scanner.Scan() {
		p.line(strings.TrimRight(scanner.Text(), "\r"))
	}
	if err := scanner.Err(); err != nil {
		return Run{}, fmt.Errorf("read cargo kani output: %w", err)
	}
	p.finish()
	switch {
	case len(p.run.Harnesses) == 0:
		return Run{}, errNoHarness
	case p.total >= 0 && p.total != len(p.run.Harnesses):
		return Run{}, fmt.Errorf("the output reports %d harnesses in its summary but holds %d; record the complete output of one cargo kani run", p.total, len(p.run.Harnesses))
	}
	return p.run, nil
}

// line reads one line of output.
// TRLC-LINKS: REQ-EMG-254
func (p *parser) line(text string) {
	if p.versionLine(text) {
		return
	}
	if m := checkingRe.FindStringSubmatch(text); m != nil {
		p.finish()
		p.current = &HarnessRun{Harness: m[1], Verdict: VerdictError}
		return
	}
	if m := completeRe.FindStringSubmatch(text); m != nil {
		p.total, _ = strconv.Atoi(m[3])
		return
	}
	if p.current != nil {
		p.harnessLine(text)
	}
}

// versionLine records the Kani and CBMC versions from the first lines that
// name them.
// TRLC-LINKS: REQ-EMG-254
func (p *parser) versionLine(text string) bool {
	if m := kaniVersionRe.FindStringSubmatch(text); m != nil && p.run.KaniVersion == "" {
		p.run.KaniVersion = m[1]
		return true
	}
	if m := cbmcVersionRe.FindStringSubmatch(text); m != nil && p.run.CBMCVersion == "" {
		p.run.CBMCVersion = m[1]
		return true
	}
	return false
}

// lineRule reads one kind of line inside a harness's output.
type lineRule struct {
	re   *regexp.Regexp
	read func(p *parser, m []string)
}

// harnessRules are the lines read inside a harness's output, in order.
var harnessRules = []lineRule{
	{checkRe, func(p *parser, m []string) { p.checks = append(p.checks, check{name: m[1]}) }},
	{statusRe, func(p *parser, m []string) { p.lastCheck().status = m[1] }},
	{descriptionRe, func(p *parser, m []string) { p.lastCheck().description = m[1] }},
	{failedSummaryRe, func(p *parser, m []string) {
		p.current.Failed, p.current.Checks, p.current.Unreachable = atoi(m[1]), atoi(m[2]), atoi(m[3])
	}},
	{coverSummaryRe, func(p *parser, m []string) { p.current.Covers = coversOf(m) }},
	{verdictRe, func(p *parser, m []string) { p.current.Verdict = verdictOf(m[1]) }},
}

// harnessLine reads a line inside a harness's output.
// TRLC-LINKS: REQ-EMG-254
func (p *parser) harnessLine(text string) {
	for _, rule := range harnessRules {
		if m := rule.re.FindStringSubmatch(text); m != nil {
			rule.read(p, m)
			return
		}
	}
}

// lastCheck is the check the Status and Description lines belong to; a
// stray line before any check goes to a discarded one.
// TRLC-LINKS: REQ-EMG-254
func (p *parser) lastCheck() *check {
	if len(p.checks) == 0 {
		return &check{}
	}
	return &p.checks[len(p.checks)-1]
}

// coversOf is the cover summary of a " ** S of C cover properties satisfied
// (U unreachable)" line; the rest are unsatisfiable.
// TRLC-LINKS: REQ-EMG-254
func coversOf(m []string) Covers {
	c := Covers{Satisfied: atoi(m[1]), Total: atoi(m[2]), Unreachable: atoi(m[3])}
	c.Unsatisfiable = max(c.Total-c.Satisfied-c.Unreachable, 0)
	return c
}

// verdictOf maps the VERIFICATION line to a verdict.
// TRLC-LINKS: REQ-EMG-254
func verdictOf(word string) string {
	if word == "SUCCESSFUL" {
		return VerdictSuccessful
	}
	return VerdictFailed
}

// finish closes the current harness: its failures and vacuous checks come
// from the check list.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-257
func (p *parser) finish() {
	if p.current == nil {
		return
	}
	h := p.current
	for _, c := range p.checks {
		switch {
		case c.status == "FAILURE" || c.status == "UNDETERMINED":
			h.Failures = append(h.Failures, strings.TrimSpace(c.description))
		case vacuousCheck(h.Harness, c):
			h.Vacuous = append(h.Vacuous, c.name)
		}
	}
	p.run.Harnesses = append(p.run.Harnesses, *h)
	p.current, p.checks = nil, nil
}

// vacuousCheck reports whether a check shows a vacuous proof: a cover that no
// execution satisfies, or an assertion or cover of the harness itself that no
// execution reaches (its assumptions exclude every input). An unreachable
// check in the code under proof is normal and is not one.
// TRLC-LINKS: REQ-EMG-257
func vacuousCheck(harness string, c check) bool {
	if strings.Contains(c.name, ".cover.") && c.status == "UNSATISFIABLE" {
		return true
	}
	if c.status != "UNREACHABLE" || !strings.HasPrefix(c.name, harness+".") {
		return false
	}
	rest := strings.TrimPrefix(c.name, harness+".")
	return strings.HasPrefix(rest, "assertion.") || strings.HasPrefix(rest, "cover.")
}

// atoi is the number in s, 0 when s is empty or no number.
// TRLC-LINKS: REQ-EMG-254
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
