// ENGMODEL-OWNER-UNIT: FU-SYSML-EXPORTER
package main

import (
	"bytes"
	"strings"
	"testing"
)

// engsysml -h says what it writes, how the KPAR is built and verified through
// Sysand and which scripts check it, before its flags.
//
// TRLC-LINKS: REQ-EMG-036, REQ-EMG-037
func TestSysMLHelpSaysWhatItWritesAndHowItIsChecked(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("engsysml -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engsysml --model",
		"--verify-kpar",
		"scripts/install-sysml-toolchain.sh",
		"scripts/validate-sysml.sh",
		"-kpar-out string",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("engsysml -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
