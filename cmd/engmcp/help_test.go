// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package main

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// engmcp -h says how the server is framed and where its tools are
// described, before its flags.
//
// TRLC-LINKS: REQ-EMG-007
func TestMCPHelpSaysHowTheServerIsReached(t *testing.T) {
	code, stdout, stderr := testutil.RunMain(t, main, "-h")
	if code != 0 {
		t.Errorf("engmcp -h exits %d, want 0", code)
	}
	for _, want := range []string{
		"usage: engmcp",
		"Content-Length",
		"initializationOptions.modelPath",
		"go doc ./internal/mcp",
		"-workspace string",
	} {
		if !strings.Contains(stdout+stderr, want) {
			t.Errorf("engmcp -h lacks %q:\n%s", want, stdout+stderr)
		}
	}
}
