// ENGMODEL-OWNER-UNIT: FU-MODEL-CHANGE
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engchange -h lists its operations under commands: with what each does and
// what a delta holds; engchange apply -h prints the flags of apply.
//
// TRLC-LINKS: REQ-EMG-031
func TestChangeHelpListsTheOperations(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("engchange -h exits %d, want 0", code)
	}
	for _, want := range []string{"usage: engchange <command>", "requirements.add", "commands:\n  validate ", "  apply "} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engchange -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}

// engchange apply -h exits 0 with the command line and flags of apply.
//
// TRLC-LINKS: REQ-EMG-031
func TestChangeSubcommandHelpPrintsItsFlags(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "apply", "-h")
	if code != 0 {
		t.Errorf("engchange apply -h exits %d, want 0", code)
	}
	for _, want := range []string{"usage: engchange apply --root", "-delta string"} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engchange apply -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
