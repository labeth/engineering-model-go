// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engdoc -h says what it writes and how the document is built, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-003
func TestEngdocHelpSaysWhatItWrites(t *testing.T) {
	_, stdout, stderr := testutil.RunMain(t, main, "-h")
	for _, want := range []string{
		"usage: engdoc --model",
		"architecture decision records",
		"traceability appendix",
		"proven-docs render",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engdoc -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
