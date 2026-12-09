// ENGMODEL-OWNER-UNIT: FU-LOBSTER-EXPORTER
package main

import (
	"bytes"
	"strings"
	"testing"
)

// englobster -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-006
func TestLobsterHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("englobster -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: englobster --model",
		"scripts/generate-lobster-report.sh",
		"report.html",
		"coverage gap",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("englobster -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
