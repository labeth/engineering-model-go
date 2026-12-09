// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engtrace -h says what the matrix holds and that dangling links fail it,
// before its flags.
//
// TRLC-LINKS: REQ-EMG-030
func TestTraceHelpSaysWhatItWritesAndWhenItFails(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("engtrace -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engtrace --model",
		"code.dangling_requirement_link",
		"--format csv",
		"-tier-gap string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engtrace -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
