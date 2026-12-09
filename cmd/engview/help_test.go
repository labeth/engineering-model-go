// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engview -h says which views it writes and in which formats, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-003
func TestViewHelpSaysWhatItWrites(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("engview -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engview --model",
		"<view-id>.mmd",
		"examples/coffee-appliance-six-view",
		"-out-dir string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engview -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
