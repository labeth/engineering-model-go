// ENGMODEL-OWNER-UNIT: FU-MODEL-CHANGE
package main

import (
	"bytes"
	"strings"
	"testing"
)

// engspec -h exits 0 and says what it renders, with an example.
//
// TRLC-LINKS: REQ-EMG-081
func TestSpecHelpSaysWhatItRenders(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("engspec -h exits %d, want 0", code)
	}
	for _, want := range []string{"usage: engspec --model", "engmodel.RenderSpecDelta", "--capability yaw-damping"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("engspec -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
