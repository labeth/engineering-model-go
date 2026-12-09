// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package main

import (
	"strings"
	"testing"
)

// engquint generate -h and check -h say what each writes, which tools it
// needs and what its exit codes mean, before the flags.
//
// TRLC-LINKS: REQ-EMG-142
func TestQuintHelpSaysWhatEachCommandWritesAndNeeds(t *testing.T) {
	for sub, wants := range map[string][]string{
		"generate": {"usage: engquint generate --model", "generated/quint/<machine>.qnt", "go doc ./internal/export/quint", "-out string"},
		"check": {"usage: engquint check --model", "--backend=typescript", "scripts/install-quint-toolchain.sh",
			"test-results/quint-formal.json", "verification.formal_stale", "Exit codes:", "-max-steps int"},
	} {
		code, _, stderr := runCLI(sub, "-h")
		if code != exitOK {
			t.Errorf("engquint %s -h exits %d, want %d", sub, code, exitOK)
		}
		if missing := missingTexts(stderr, wants); len(missing) > 0 {
			t.Errorf("engquint %s -h lacks %q:\n%s", sub, missing, stderr)
		}
	}
}

// missingTexts returns the wants that text does not contain.
func missingTexts(text string, wants []string) []string {
	var missing []string
	for _, want := range wants {
		if !strings.Contains(text, want) {
			missing = append(missing, want)
		}
	}
	return missing
}
