// ENGMODEL-OWNER-UNIT: FU-MODEL-CHANGE
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// main runs engchange with the process arguments and exits with its code.
// TRLC-LINKS: REQ-EMG-031
// ENGMODEL-LINKS: FU-MODEL-CHANGE
func main() {
	os.Exit(runEngchange(os.Args[1:]))
}

// engchangeRequest is the parsed command line of engchange.
type engchangeRequest struct {
	operation string
	root      string
	delta     string
}

// changeGuide says what a requirements delta is and what each operation does.
const changeGuide = `engchange plans, inspects and atomically applies a requirements delta: a YAML
file with version: 1 and requirements.add (new requirements), update (whole
requirements by id) and remove (ids). Planning and diffing never write the
model. apply validates the complete candidate model, keeps unchanged YAML
nodes and comments, and atomically replaces model/requirements.yml only when
no blocking diagnostic is present.

  engchange validate --root examples/payments-engineering-sample --delta requirements-delta.yml
  engchange diff     --root examples/payments-engineering-sample --delta requirements-delta.yml
  engchange apply    --root examples/payments-engineering-sample --delta requirements-delta.yml
`

// changeCommands are the operations of engchange with what each does.
var changeCommands = map[string]string{
	"validate": "check the delta and the model it would give; write nothing",
	"diff":     "print the change of model/requirements.yml the delta makes; write nothing",
	"apply":    "validate, then atomically replace model/requirements.yml",
}

// isHelp reports whether arg asks for the help.
// TRLC-LINKS: REQ-EMG-031
func isHelp(arg string) bool {
	return arg == "-h" || arg == "--help" || arg == "help"
}

// parseEngchangeArgs reads the operation and flags. It returns the exit code 2 when the command line is unusable.
// TRLC-LINKS: REQ-EMG-031
// ENGMODEL-LINKS: FU-MODEL-CHANGE, IF-CLI-ENGCHANGE
func parseEngchangeArgs(args []string) (engchangeRequest, int, bool) {
	if len(args) < 1 || isHelp(args[0]) || changeCommands[args[0]] == "" {
		usage()
		return engchangeRequest{}, helpCode(args), false
	}
	operation := args[0]
	flags := flag.NewFlagSet("engchange "+operation, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "model root containing engmod.yml and requirements.yml")
	delta := flags.String("delta", "", "requirements delta YAML")
	flags.Usage = cliflags.Usage(flags, "engchange "+operation+" --root <model-root> --delta <requirements-delta.yml>", changeCommands[operation]+"\n")
	if err := flags.Parse(args[1:]); errors.Is(err, flag.ErrHelp) {
		return engchangeRequest{}, 0, false
	} else if err != nil {
		return engchangeRequest{}, 2, false
	}
	if strings.TrimSpace(*delta) == "" {
		fmt.Fprintln(os.Stderr, "--delta is required")
		return engchangeRequest{}, 2, false
	}
	return engchangeRequest{operation: operation, root: *root, delta: *delta}, 0, true
}

// runEngchange runs one engchange operation and returns the exit code.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-CLI-ORCHESTRATION, IF-CLI-ENGCHANGE, DO-REQUIREMENTS-DELTA, DEP-LOCAL-WORKSPACE, FLOW-ARTIFACT-EXPORT
// ENGMODEL-LINKS: EVT-REQUIREMENTS-DELTA-RECEIVED, EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED, TR-DELTA-REJECT
func runEngchange(args []string) int {
	request, code, ok := parseEngchangeArgs(args)
	if !ok {
		return code
	}
	var (
		result engmodel.RequirementsDeltaResult
		err    error
	)
	if request.operation == "apply" {
		result, err = engmodel.ApplyRequirementsDelta(request.root, request.delta)
	} else {
		result, err = engmodel.PlanRequirementsDelta(request.root, request.delta)
	}
	printDiagnostics(result.Diagnostics)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if validate.HasErrors(result.Diagnostics) {
		return 1
	}
	printEngchangeResult(request.operation, result)
	return 0
}

// printEngchangeResult prints the outcome of a successful operation.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033
// ENGMODEL-LINKS: FU-MODEL-CHANGE, IF-CLI-ENGCHANGE
func printEngchangeResult(operation string, result engmodel.RequirementsDeltaResult) {
	switch operation {
	case "diff":
		fmt.Print(result.Diff)
	case "validate":
		fmt.Printf("requirements delta is valid (%d added, %d updated, %d removed)\n", len(result.Added), len(result.Updated), len(result.Removed))
	case "apply":
		fmt.Printf("applied requirements delta (%d added, %d updated, %d removed)\n", len(result.Added), len(result.Updated), len(result.Removed))
	}
}

// TRLC-LINKS: REQ-EMG-032
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-VALIDATION-ENGINE, IF-CLI-ENGCHANGE
func printDiagnostics(diagnostics []validate.Diagnostic) {
	for _, diagnostic := range diagnostics {
		validate.WriteDiagnostic(os.Stderr, diagnostic)
	}
}

// usage prints the command line, the guide and the operations.
// TRLC-LINKS: REQ-EMG-031
// ENGMODEL-LINKS: FU-MODEL-CHANGE, IF-CLI-ENGCHANGE
func usage() {
	fmt.Fprintf(os.Stderr, "usage: engchange <command> --root <model-root> --delta <requirements-delta.yml>\n\n%s\ncommands:\n", changeGuide)
	for _, name := range []string{"validate", "diff", "apply"} {
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", name, changeCommands[name])
	}
	fmt.Fprintln(os.Stderr, "\nrun engchange <command> -h for the flags of a command")
}

// helpCode is the exit code of a command line that ends with the usage: 0
// when it asked for the help, else 2.
// TRLC-LINKS: REQ-EMG-031
func helpCode(args []string) int {
	if len(args) > 0 && isHelp(args[0]) {
		return 0
	}
	return 2
}
