// ENGMODEL-OWNER-UNIT: FU-STRUCTURIZR-EXPORTER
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

// structGuide says what engstruct writes and how to check it.
const structGuide = `engstruct writes the C4 model of the architecture as a Structurizr DSL workspace.

  engstruct --model engmod.yml --out generated/STRUCTURIZR.dsl

Check a written file with scripts/validate-structurizr.sh <file>; it runs the
official structurizr/structurizr container under Podman or Docker.
`

// TRLC-LINKS: REQ-EMG-005
// ENGMODEL-LINKS: IF-CLI-ENGSTRUCT, DO-STRUCTURIZR-DSL, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-STRUCTURIZR-EXPORTER, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED, FLOW-ARTIFACT-EXPORT
func main() {
	modelPath := flag.String("model", "", "path to engmod.yml manifest")
	outPath := flag.String("out", "", "optional output file path; defaults to stdout")
	flag.Usage = cliflags.Usage(flag.CommandLine, "engstruct --model <engmod.yml> [--out <file>]", structGuide)
	flag.Parse()

	if strings.TrimSpace(*modelPath) == "" {
		flag.Usage()
		os.Exit(2)
	}

	res, err := engmodel.GenerateStructurizrDSLFromFile(*modelPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		printDiagnostics(res.Diagnostics)
		os.Exit(1)
	}

	if strings.TrimSpace(*outPath) == "" {
		_, _ = os.Stdout.WriteString(res.DSL)
	} else {
		if err := cliflags.WriteOutputFile(*outPath, []byte(res.DSL)); err != nil {
			fmt.Fprintln(os.Stderr, "error writing output:", err)
			os.Exit(1)
		}
	}

	printDiagnostics(res.Diagnostics)
	if validate.HasErrors(res.Diagnostics) {
		os.Exit(1)
	}
}

// TRLC-LINKS: REQ-EMG-005
// ENGMODEL-LINKS: IF-CLI-ENGSTRUCT, FU-STRUCTURIZR-EXPORTER, DO-STRUCTURIZR-DSL, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func printDiagnostics(diags []validate.Diagnostic) {
	for _, d := range diags {
		validate.WriteDiagnostic(os.Stderr, d)
	}
}
