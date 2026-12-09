// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package main

import (
	"bytes"
	"strings"
	"testing"
)

// engprocess without a subcommand prints the subcommands and what each
// writes and checks.
//
// TRLC-LINKS: REQ-EMG-270
func TestEngprocessHelpSaysWhatEachSubcommandDoes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("exit %d, want 0", code)
	}
	for _, want := range []string{
		"engprocess export",
		"commands:\n  export ",
		"engmod-process-projection/1",
		"process.flow_version_unbumped",
		"process-mapping-<standard>.yaml",
		"docs/data-model.md",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("engprocess -h lacks %q:\n%s", want, stderr.String())
		}
	}
}
