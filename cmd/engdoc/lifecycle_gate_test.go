// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engdoc refuses a model without lifecycle and prints the fix of the
// required-switch error.
//
// TRLC-LINKS: REQ-EMG-003, REQ-EMG-168
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION
func TestEngdocRefusesModelWithoutLifecycle(t *testing.T) {
	manifest := testutil.NoLifecycleModel(t)
	code, stdout, stderr := testutil.RunMain(t, main, "--model", manifest)
	testutil.AssertRefusesWithFix(t, code, stdout+stderr)
}

// A --code-root that does not exist below the current directory stops engdoc
// with status 2 and names the resolved path, instead of a document rendered
// from a scan of nothing.
// Mutation: passing --code-root to the library unchecked fails this test.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-063
// ENGMODEL-LINKS: IF-CLI-ENGDOC, FU-CLI-ORCHESTRATION
func TestEngdocRefusesAMissingCodeRoot(t *testing.T) {
	manifest := testutil.NoLifecycleModel(t)
	code, stdout, stderr := testutil.RunMain(t, main, "--model", manifest, "--code-root", "no-such-dir")
	if code != 2 || !strings.Contains(stderr, "--code-root no-such-dir") {
		t.Fatalf("exit %d, want 2 naming the code root\nstdout:\n%.400s\nstderr:\n%.800s", code, stdout, stderr)
	}
}
