// ENGMODEL-OWNER-UNIT: FU-OSCAL-EXPORTER
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engoscal -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-013
func TestOscalHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	_, stdout, stderr := testutil.RunMain(t, main, "-h")
	for _, want := range []string{
		"usage: engoscal --model",
		"compliance.mappings[]",
		"modelControlRef",
		"not exported",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engoscal -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
