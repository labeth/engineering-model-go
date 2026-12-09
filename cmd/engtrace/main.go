// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/export/exportgate"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// traceGuide says what engtrace writes and when it fails.
const traceGuide = `engtrace writes the machine-readable traceability matrix: per requirement its
status (implemented, verified, delegated, orphan), the code and tests that
link it, its parents, children and requirement links, and the dangling code
trace links. --format csv gives a spreadsheet-friendly matrix instead of JSON.
It exits non-zero when it finds dangling code trace links
(code.dangling_requirement_link, code.dangling_model_link), so it doubles as
a CI gate. --tier-gap prints what a target tier requires that the model does
not meet, instead of the matrix.

  engtrace --model engmod.yml --format json --out generated/TRACE-MATRIX.json
`

// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, IF-CLI-ENGTRACE, FLOW-ARTIFACT-EXPORT
func main() {
	modelPath := flag.String("model", "", "path to engmod.yml manifest")
	codeRoot := flag.String("code-root", "", "code root to scan for trace links, relative to the current directory (default: the module root)")
	out := flag.String("out", "", "output file (default stdout)")
	format := flag.String("format", "json", "output format: json|csv")
	tierGap := flag.String("tier-gap", "", "print, as JSON, what the target tier (poc|prototype|mvp|product|operational) requires that the model does not meet, instead of the matrix")
	modelEnv := cliflags.Register(nil)
	flag.Usage = cliflags.Usage(flag.CommandLine, "engtrace --model <engmod.yml> [--code-root <dir>] [--format json|csv] [--out <file>] [--tier-gap <tier>]", traceGuide)
	flag.Parse()
	if strings.TrimSpace(*modelPath) == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	modelEnv.MustApply()
	*codeRoot = cliflags.MustCodeRoot(*codeRoot)
	if target := strings.TrimSpace(*tierGap); target != "" {
		os.Exit(printTierGap(tierGapArgs{
			modelPath: *modelPath,
			codeRoot:  *codeRoot,
			target:    target,
			out:       *out,
		}))
	}

	// The matrix builder reports trace findings only; the validation gate
	// refuses a model with errors (a missing lifecycle among them) first.
	printed, failure := gateModel(*modelPath)
	exitOnFailure(failure)

	matrix, diags, err := engmodel.BuildTraceMatrixFromFiles(*modelPath, *codeRoot)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	data, code := encodeMatrix(matrix, *format)
	exitOnCode(code)
	exitOnCode(emitMatrix(data, matrix, strings.TrimSpace(*out)))

	printNewDiagnostics(diags, printed)
	if validate.HasErrors(diags) {
		os.Exit(1)
	}
}

// printNewDiagnostics writes the diagnostics of the trace build except those
// the validation gate printed: the gate validated the model composed and
// printed the composition diagnostics already, and the build resolves the
// composition again.
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-065
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CLI-ORCHESTRATION
func printNewDiagnostics(diags []validate.Diagnostic, printed map[string]bool) {
	for _, d := range diags {
		if !printed[d.Line()] {
			validate.WriteDiagnostic(os.Stderr, d)
		}
	}
}

// exitOnFailure exits with status 1 when failure is non-nil.
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION
func exitOnFailure(failure error) {
	if failure != nil {
		os.Exit(1)
	}
}

// exitOnCode exits with code when it is not 0.
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION
func exitOnCode(code int) {
	if code != 0 {
		os.Exit(code)
	}
}

// gateModel runs the validation gate (composed, as engdoc validates) and
// returns the diagnostic lines it printed; the returned error is non-nil
// after the message was printed.
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-065, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION
func gateModel(modelPath string) (map[string]bool, error) {
	var out bytes.Buffer
	_, ok, err := exportgate.ValidationGate(modelPath, &out)
	_, _ = os.Stderr.Write(out.Bytes())
	if err != nil {
		fmt.Fprintln(os.Stderr, "error loading model:", err)
		return nil, err
	}
	if !ok {
		fmt.Fprintln(os.Stderr, "error: model validation failed; no traceability matrix written")
		return nil, errors.New("model validation failed")
	}
	printed := map[string]bool{}
	for _, line := range strings.Split(out.String(), "\n") {
		printed[line] = true
	}
	return printed, nil
}

// encodeMatrix renders the matrix in format and returns the exit code to end
// with (0 when the matrix was encoded).
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION
func encodeMatrix(matrix engmodel.TraceMatrix, format string) ([]byte, int) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return matrix.CSV(), 0
	case "json", "":
		b, err := json.MarshalIndent(matrix, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "error encoding matrix:", err)
			return nil, 1
		}
		return append(b, '\n'), 0
	}
	fmt.Fprintln(os.Stderr, "unknown format:", format)
	return nil, 2
}

// emitMatrix writes the encoded matrix to out, or to stdout when out is empty,
// and returns the exit code to end with (0 on success).
//
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-063, REQ-EMG-064, REQ-EMG-134, REQ-EMG-168
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION
func emitMatrix(data []byte, matrix engmodel.TraceMatrix, out string) int {
	if out == "" {
		os.Stdout.Write(data)
		return 0
	}
	if err := cliflags.WriteOutputFile(out, data); err != nil {
		fmt.Fprintln(os.Stderr, "error writing output:", err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Wrote traceability matrix: %s (%d requirements, %d implemented, %d test-linked, %d delegated, %d orphan, %d dangling)\n",
		out, matrix.Summary.Requirements, matrix.Summary.Implemented, matrix.Summary.TestLinked, matrix.Summary.Delegated, matrix.Summary.Orphan, matrix.Summary.DanglingLinks)
	return 0
}

// tierGapArgs are the inputs of the --tier-gap report.
type tierGapArgs struct {
	modelPath string
	codeRoot  string
	target    string
	out       string
}

// printTierGap writes the tier gap report as JSON to a.out (default stdout);
// it exits 0, 1 on an error and 2 for an unknown tier.
// TRLC-LINKS: REQ-EMG-134
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-CLI-ORCHESTRATION
func printTierGap(a tierGapArgs) int {
	if engmodel.TierRank(a.target) == 0 {
		fmt.Fprintf(os.Stderr, "unknown tier %q: want poc, prototype, mvp, product or operational\n", a.target)
		return 2
	}
	report, err := engmodel.TierGapFromFiles(engmodel.TraceFiles{ModelPath: a.modelPath, CodeRoot: a.codeRoot}, a.target)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error encoding tier gap:", err)
		return 1
	}
	data = append(data, '\n')
	if o := strings.TrimSpace(a.out); o != "" {
		if err := cliflags.WriteOutputFile(o, data); err != nil {
			fmt.Fprintln(os.Stderr, "error writing output:", err)
			return 1
		}
		return 0
	}
	_, _ = os.Stdout.Write(data)
	return 0
}
