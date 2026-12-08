// ENGMODEL-OWNER-UNIT: FU-THREAT-EXPORTER
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engdragon -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-004
func TestThreatDragonHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	_, stdout, stderr := testutil.RunMain(t, main, "-h")
	for _, want := range []string{
		"usage: engdragon --model",
		"--format open-otm",
		"scripts/validate-threat-dragon.sh",
		"scripts/fetch-threat-dragon-schemas.sh",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engdragon -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
