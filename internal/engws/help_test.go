// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"strings"
	"testing"
)

// engws -h lists every command under commands: with one line each, and
// engws <command> -h prints the entry of that command and exits 0.
//
// TRLC-LINKS: REQ-EMG-068
func TestHelpListsEveryCommandAndEachCommandAnswersHelp(t *testing.T) {
	_, help, _ := runMain(t, fakeRegistry{}, "-h")
	_, block, _ := strings.Cut(help, "\ncommands:\n")
	block, _, _ = strings.Cut(block, "\n\n")
	listed := map[string]bool{}
	for _, line := range strings.Split(block, "\n") {
		listed[strings.Fields(line)[0]] = true
	}
	for _, name := range commandNames() {
		if !listed[name] {
			t.Errorf("engws -h lists no %s under commands:\n%s", name, block)
		}
		code, out, _ := runMain(t, fakeRegistry{}, name, "-h")
		if code != 0 || !strings.HasPrefix(out, "usage: engws [--root DIR] "+name) {
			t.Errorf("engws %s -h: exit %d\n%s", name, code, out)
		}
	}
}

// commandNames lists every engws command.
func commandNames() []string {
	names := []string{"model-diff", "normalize"}
	for name := range cliArgCounts {
		names = append(names, name)
	}
	return names
}
