// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// sysmlmetamodel -h names the pinned release and Ecore sources with their
// hashes and what the check counts, before its flags.
//
// TRLC-LINKS: REQ-EMG-038
func TestMetamodelHelpNamesThePinnedSources(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("sysmlmetamodel -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: sysmlmetamodel",
		"9baca5908ca28b53da085de69336fde48420ea8f",
		"be71998ca0d9bb7e6081a25e8ead93ce49d623a47ca414b30ee8c572d6d0d753",
		"175 metaclasses",
		"-mode string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("sysmlmetamodel -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
