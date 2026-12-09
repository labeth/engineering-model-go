// ENGMODEL-OWNER-UNIT: FU-NAF-EXPORTER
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
	"github.com/labeth/engineering-model-go/internal/validate"
)

// TRLC-LINKS: REQ-EMG-042, REQ-EMG-043
// ENGMODEL-LINKS: FU-NAF-EXPORTER, IF-CLI-ENGNAF, DO-NAF-V4-ARCHITECTURE, FLOW-ARTIFACT-EXPORT
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// nafGuide says what engnaf writes.
const nafGuide = `engnaf writes the NATO Architecture Framework 4.1 architecture document of the
model as AsciiDoc. The NAF metadata lives in the naf block of views.yml:
stakeholders, concerns and products, each product naming an existing view of
the model by viewRef, so capability, service, logical, resource, interface,
behavior and requirement concepts stay represented once in the canonical
model. The official NAF 4.1 viewpoint codes (C*, S*, L*, P* and A*, including
roadmap and cross-domain viewpoints) are accepted; the schema rejects other
framework versions and viewpoint codes, and validation checks the actor,
stakeholder, concern and view references. The output is a framework-aligned
architecture description, not a claim of NATO certification.

  engnaf --model engmod.yml --out generated/ARCHITECTURE.naf.adoc
`

// parseArgs reads the model and output paths; done is true when the command
// ends with code (help, a bad flag or no model).
// TRLC-LINKS: REQ-EMG-042, REQ-EMG-043
func parseArgs(args []string, stderr io.Writer) (modelPath, outPath string, code int, done bool) {
	flags := flag.NewFlagSet("engnaf", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&modelPath, "model", "", "path to engmod.yml manifest")
	flags.StringVar(&outPath, "out", "", "optional output file path; defaults to stdout")
	flags.Usage = cliflags.Usage(flags, "engnaf --model <engmod.yml> [--out <file>]", nafGuide)
	err := flags.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return "", "", 0, true
	case err != nil:
		return "", "", 2, true
	case strings.TrimSpace(modelPath) == "":
		flags.Usage()
		return "", "", 2, true
	}
	return modelPath, strings.TrimSpace(outPath), 0, false
}

// TRLC-LINKS: REQ-EMG-042, REQ-EMG-043
func run(args []string, stdout, stderr io.Writer) int {
	modelPath, outPath, code, done := parseArgs(args, stderr)
	if done {
		return code
	}
	result, err := engmodel.GenerateNAFV41FromFile(modelPath)
	for _, diagnostic := range result.Diagnostics {
		validate.WriteDiagnostic(stderr, diagnostic)
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if outPath == "" {
		_, _ = io.WriteString(stdout, result.Document)
		return 0
	}
	if err := cliflags.WriteOutputFile(outPath, []byte(result.Document)); err != nil {
		fmt.Fprintln(stderr, "error writing output:", err)
		return 1
	}
	return 0
}
