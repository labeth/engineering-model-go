// ENGMODEL-OWNER-UNIT: FU-NAF-EXPORTER
package main

import (
	"bytes"
	"strings"
	"testing"
)

// engnaf -h says what it writes, where the NAF metadata lives and that the
// output is no certification claim, before its flags.
//
// TRLC-LINKS: REQ-EMG-042, REQ-EMG-043
func TestNAFHelpSaysWhatItWritesAndWhatItIsNot(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("engnaf -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engnaf --model",
		"naf block of views.yml",
		"not a claim of NATO certification",
		"-out string",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("engnaf -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
