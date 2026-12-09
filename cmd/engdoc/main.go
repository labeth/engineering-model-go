// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VIEW-PROJECTION
type viewFlags []string

// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VIEW-PROJECTION
func (v *viewFlags) String() string {
	return strings.Join(*v, ",")
}

// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VIEW-PROJECTION
func (v *viewFlags) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	*v = append(*v, value)
	return nil
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-009, REQ-EMG-014, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FU-VIEW-PROJECTION, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
// ENGMODEL-LINKS: TR-ARTIFACTS-GENERATION-RUN, TR-ARTIFACTS-GENERATION-BLOCKED, TR-ARTIFACTS-VALIDATED, TR-ARTIFACTS-REGENERATED, EVT-VALIDATION-PASSED
func main() {
	args := parseArgs()
	if !args.complete() {
		flag.Usage()
		os.Exit(2)
	}

	res, err := generate(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		printDiagnostics(res.Diagnostics)
		os.Exit(1)
	}
	if err := writeOutputs(args, res); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	diagnostics := validate.SortDiagnostics(res.Diagnostics)
	printDiagnostics(diagnostics)
	if validate.HasErrors(diagnostics) {
		os.Exit(1)
	}
}

// synopsis is the command line of engdoc.
const synopsis = "engdoc --model <engmod.yml> [--code-root <dir>] [--view <id> ...] [--out <file>] [--decisions-out <file>] [--used-by]"

// docGuide says what engdoc writes and how it is built.
const docGuide = `engdoc writes the architecture document of a model as AsciiDoc, and with
--decisions-out its architecture decision records.

It validates the model, infers the runtime and code evidence of the code root,
builds the selected views with their diagrams, the functional groups and units
of each view with their narratives (views.yml), the coverage and gaps of each
view, the document health snapshot, the requirement alignment and the reference
index. The document has an introduction, how to read it, the health snapshot,
the terms, one chapter per view (architecture intent, communication,
deployment, security, traceability), a traceability appendix and the reference
index. The same model gives the same file: ordering, IDs and anchors are
stable.

The document starts with the introduction (model.introduction), scope and
assumptions, how to read it, the document health snapshot (coverage and
confidence per view) and the terms as a Term | Definition table sorted by term,
each shown as Term (ID). Each view has what it answers, its coverage gaps with
the recommended next evidence, and the narratives of views.yml; the security
view is organized as one chapter per attack vector with its diagram and the
related units. The traceability view maps requirements to units and to their
inferred verification results. The appendix holds the requirement details, the
verification inventory (tests and checks mapped to code and requirements) and
the reference index: one chapter per ID with a short description, a key/value
table and Mentioned In backlinks, in the sections authored, catalog, inferred
runtime, inferred code and verification references.

  engdoc --model engmod.yml --out generated/ARCHITECTURE.adoc --decisions-out generated/DECISIONS.adoc
  proven-docs render generated/ARCHITECTURE.adoc --output generated/ARCHITECTURE.proven.pdf

scripts/generate-examples.sh regenerates every maintained example, and
scripts/render-publication-pdfs.sh renders the self-model and every example
publication with the locally installed proven-docs. PDF rendering is separate
from the deterministic model export: review the rendered pages before a
release, as a successful render does not establish visual quality.
`

// docArgs holds the parsed engdoc command line.
type docArgs struct {
	modelPath    string
	codeRoot     string
	outPath      string
	decisionsOut string
	usedBy       bool
	views        viewFlags
}

// complete reports whether the manifest path is set and no stray argument is left.
//
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-009, REQ-EMG-014, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FU-VIEW-PROJECTION, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func (a *docArgs) complete() bool {
	return strings.TrimSpace(a.modelPath) != "" && flag.NArg() == 0
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-009, REQ-EMG-014, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FU-VIEW-PROJECTION, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func parseArgs() *docArgs {
	a := &docArgs{}
	flag.StringVar(&a.modelPath, "model", "", "path to engmod.yml manifest")
	flag.StringVar(&a.codeRoot, "code-root", "", "optional source tree root for TRACE-* code mapping, relative to the current directory (default: the module root)")
	flag.StringVar(&a.outPath, "out", "", "optional output .adoc path; defaults to stdout")
	flag.StringVar(&a.decisionsOut, "decisions-out", "", "optional output path for generated architecture decision records .adoc")
	flag.BoolVar(&a.usedBy, "used-by", false, "add a Used By section listing the requirement links of the other checkouts of the active workspace onto this model's contract items (render-time only; do not commit the output into the child)")
	flag.Var(&a.views, "view", "optional viewpoint ID; repeat to include multiple views")
	modelEnv := cliflags.Register(nil)
	flag.Usage = cliflags.Usage(flag.CommandLine, synopsis, docGuide)
	flag.Parse()
	modelEnv.MustApply()
	return a
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-009, REQ-EMG-014, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FU-VIEW-PROJECTION, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func generate(a *docArgs) (engmodel.AsciiDocResult, error) {
	decisionsDocPath := strings.TrimSpace(a.decisionsOut)
	if decisionsDocPath != "" {
		decisionsDocPath = filepath.Base(decisionsDocPath)
	}
	return engmodel.GenerateAsciiDocFromFile(a.modelPath, engmodel.AsciiDocOptions{
		ViewIDs:          a.views,
		CodeRoot:         cliflags.MustCodeRoot(a.codeRoot),
		DecisionsDocPath: decisionsDocPath,
		UsedBy:           a.usedBy,
	})
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-009, REQ-EMG-014, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FU-VIEW-PROJECTION, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func writeOutputs(a *docArgs, res engmodel.AsciiDocResult) error {
	if strings.TrimSpace(a.outPath) == "" {
		_, _ = os.Stdout.WriteString(res.Document)
	} else if err := cliflags.WriteOutputFile(a.outPath, []byte(res.Document)); err != nil {
		return fmt.Errorf("error writing output: %w", err)
	}
	if strings.TrimSpace(a.decisionsOut) != "" {
		if err := cliflags.WriteOutputFile(a.decisionsOut, []byte(res.DecisionsDocument)); err != nil {
			return fmt.Errorf("error writing decisions output: %w", err)
		}
	}
	return nil
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-009
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION, FU-ASCIIDOC-GENERATOR, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func printDiagnostics(diags []validate.Diagnostic) {
	for _, d := range diags {
		validate.WriteDiagnostic(os.Stderr, d)
	}
}
