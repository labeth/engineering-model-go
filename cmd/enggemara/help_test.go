// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// enggemara -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-015
func TestGemaraHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	_, stdout, stderr := testutil.RunMain(t, main, "-h")
	for _, want := range []string{
		"usage: enggemara --model",
		"go doc ./internal/export/gemara",
		"scripts/validate-gemara.sh",
		"gemara.validate",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("enggemara -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
