// ENGMODEL-OWNER-UNIT: FU-AIRBORNE-ASSURANCE-EXPORTER
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engair -h says what it writes and that the package is no compliance
// determination, before its flags.
//
// TRLC-LINKS: REQ-EMG-055
func TestAirHelpSaysWhatItWritesAndWhatItIsNot(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("engair -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engair --model",
		"DRAFT / NOT A COMPLIANCE OR CERTIFICATION DETERMINATION",
		"documents.aviation",
		"-out-dir string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engair -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
