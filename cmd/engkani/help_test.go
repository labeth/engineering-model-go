// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package main

import (
	"strings"
	"testing"
)

// engkani record -h says what it writes, how a run is recorded and what its
// exit codes mean, before its flags.
//
// TRLC-LINKS: REQ-EMG-254
func TestRecordHelpSaysHowARunIsRecorded(t *testing.T) {
	code, _, stderr := runCLI("", "record", "-h")
	if code != exitOK {
		t.Errorf("engkani record -h exits %d, want %d", code, exitOK)
	}
	for _, want := range []string{
		"usage: engkani record --model",
		"generated/kani/results.json",
		"cargo kani --default-unwind 8",
		"Exit codes:",
		"go doc ./internal/kani",
		"-default-unwind int",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("engkani record -h lacks %q:\n%s", want, stderr)
		}
	}
}
