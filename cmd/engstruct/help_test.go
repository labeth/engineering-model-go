// ENGMODEL-OWNER-UNIT: FU-STRUCTURIZR-EXPORTER
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engstruct -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-005
func TestStructurizrHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	_, stdout, stderr := testutil.RunMain(t, main, "-h")
	for _, want := range []string{
		"usage: engstruct --model",
		"Structurizr DSL workspace",
		"scripts/validate-structurizr.sh",
		"-out string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engstruct -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
