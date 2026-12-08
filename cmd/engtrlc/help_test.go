// ENGMODEL-OWNER-UNIT: FU-TRLC-EXPORTER
package main

import (
	"bytes"
	"strings"
	"testing"
)

// engtrlc -h says what it writes and how to check its output, before its
// flags.
//
// TRLC-LINKS: REQ-EMG-006
func TestTrlcHelpSaysWhatItWritesAndHowToCheckIt(t *testing.T) {
	var stdout, stderr bytes.Buffer
	run([]string{"-h"}, &stdout, &stderr)
	for _, want := range []string{
		"usage: engtrlc --model",
		"model.rsl and",
		"scripts/validate-trlc.sh",
		"python3 -m pip install --user trlc",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("engtrlc -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
