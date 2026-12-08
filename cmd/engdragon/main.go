// ENGMODEL-OWNER-UNIT: FU-THREAT-EXPORTER
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// TRLC-LINKS: REQ-EMG-004, REQ-EMG-011
// ENGMODEL-LINKS: IF-CLI-ENGDRAGON, DO-THREAT-DRAGON-JSON, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-THREAT-EXPORTER, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED, FLOW-ARTIFACT-EXPORT
func main() {
	modelPath := flag.String("model", "", "path to engmod.yml manifest")
	format := flag.String("format", string(engmodel.ThreatModelFormatThreatDragonV2), "export format: threat-dragon-v2 or open-otm")
	outPath := flag.String("out", "", "optional output .json path; defaults to stdout")
	flag.Parse()

	if strings.TrimSpace(*modelPath) == "" {
		fmt.Fprintln(os.Stderr, "usage: engdragon --model <engmod.yml> [--format threat-dragon-v2|open-otm] [--out <file>]")
		os.Exit(2)
	}

	res, err := engmodel.GenerateThreatModelExportFromFile(*modelPath, engmodel.ThreatModelExportOptions{Format: engmodel.ThreatModelFormat(strings.TrimSpace(*format))})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		printDiagnostics(res.Diagnostics)
		os.Exit(1)
	}

	if strings.TrimSpace(*outPath) == "" {
		_, _ = os.Stdout.WriteString(res.JSON)
	} else {
		if err := cliflags.WriteOutputFile(*outPath, []byte(res.JSON)); err != nil {
			fmt.Fprintln(os.Stderr, "error writing output:", err)
			os.Exit(1)
		}
	}

	printDiagnostics(res.Diagnostics)
	if validate.HasErrors(res.Diagnostics) {
		os.Exit(1)
	}
}

// TRLC-LINKS: REQ-EMG-004, REQ-EMG-011
// ENGMODEL-LINKS: IF-CLI-ENGDRAGON, FU-THREAT-EXPORTER, DO-THREAT-DRAGON-JSON, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func printDiagnostics(diags []validate.Diagnostic) {
	for _, d := range diags {
		validate.WriteDiagnostic(os.Stderr, d)
	}
}
