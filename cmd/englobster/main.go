// ENGMODEL-OWNER-UNIT: FU-LOBSTER-EXPORTER
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/export/exportgate"
)

// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-LOBSTER-EXPORTER, CTRL-TRACEABILITY-COVERAGE, FU-TRLC-EXPORTER, FLOW-ARTIFACT-EXPORT
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// lobsterGuide says what englobster writes and how the full LOBSTER report
// is made.
const lobsterGuide = `englobster writes the LOBSTER activities of the tests: one activity per test
that carries a TRLC-LINKS: REQ-* marker, traced to the TRLC requirements package.

scripts/generate-lobster-report.sh <model-dir> <TRLC package> makes the whole
report: it runs engtrlc and englobster and the LOBSTER tools, and writes
requirements.lobster, activities.lobster, lobster.conf, report.lobster and
report.html to <model-dir>/generated/lobster. It needs
python3 -m pip install --user trlc bmw-lobster-core bmw-lobster-tool-trlc.
A requirement without a linked test is a coverage gap of the report, not a
failure of the tools.
`

// run validates the model, then exports the activity trace of the tests: a
// model with errors (a missing lifecycle among them) is refused with its
// diagnostics and the fix of each required-switch error, and nothing is
// written.
//
// TRLC-LINKS: REQ-EMG-006, REQ-EMG-168
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FU-LOBSTER-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("englobster", flag.ContinueOnError)
	flags.SetOutput(stderr)
	modelPath := flags.String("model", "", "path to engmod.yml manifest of the model the tests trace to")
	testsDir := flags.String("tests-dir", "", "path to tests directory")
	reqPackage := flags.String("requirements-package", "Requirements", "TRLC requirements package name")
	activityNamespace := flags.String("activity-namespace", "tests", "activity tag namespace")
	outPath := flags.String("out", "", "output .lobster JSON file")
	flags.Usage = cliflags.Usage(flags, "englobster --model <engmod.yml> --tests-dir <dir> --out <activity.lobster> [--requirements-package <pkg>] [--activity-namespace <ns>]", lobsterGuide)
	if err := flags.Parse(args); err != nil {
		return parseExit(err)
	}

	if anyBlank(*modelPath, *testsDir, *outPath) {
		flags.Usage()
		return 2
	}

	if code := gateExit(*modelPath, stderr); code != 0 {
		return code
	}

	res, err := engmodel.GenerateLobsterActivityTraceFromDir(strings.TrimSpace(*testsDir), engmodel.LobsterActivityExportOptions{
		RequirementsPackage: strings.TrimSpace(*reqPackage),
		ActivityNamespace:   strings.TrimSpace(*activityNamespace),
	})
	if errors.Is(err, engmodel.ErrNoLobsterActivities) {
		return skipInapplicable(strings.TrimSpace(*outPath), err, stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	if err := cliflags.WriteOutputFile(strings.TrimSpace(*outPath), []byte(res.JSON)); err != nil {
		fmt.Fprintln(stderr, "error writing output:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Generated activity lobster trace: %s\n", strings.TrimSpace(*outPath))
	return 0
}

// parseExit is the exit code of a flag parse error: 0 when -h asked for the
// help, else 2.
//
// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FU-LOBSTER-EXPORTER
func parseExit(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

// anyBlank reports whether any of the values is empty after trimming.
//
// TRLC-LINKS: REQ-EMG-006, REQ-EMG-168
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FU-LOBSTER-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func anyBlank(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return true
		}
	}
	return false
}

// gateExit runs the validation gate and returns 0 when the model passes, 1
// after printing why it does not.
//
// TRLC-LINKS: REQ-EMG-006, REQ-EMG-168
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FU-LOBSTER-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func gateExit(modelPath string, stderr io.Writer) int {
	_, ok, err := exportgate.ValidationGate(modelPath, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "error loading model:", err)
		return 1
	}
	if !ok {
		fmt.Fprintln(stderr, "error: model validation failed; no LOBSTER activity output written")
		return 1
	}
	return 0
}

// skipInapplicable removes a stale output when the tests have no activities.
//
// TRLC-LINKS: REQ-EMG-006, REQ-EMG-168
// ENGMODEL-LINKS: IF-CLI-ENGLOBSTER, FU-LOBSTER-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func skipInapplicable(outPath string, cause error, stderr io.Writer) int {
	if removeErr := os.Remove(outPath); removeErr != nil && !os.IsNotExist(removeErr) {
		fmt.Fprintln(stderr, "error removing inapplicable output:", removeErr)
		return 1
	}
	fmt.Fprintln(stderr, "skip LOBSTER activity output:", cause)
	return 0
}
