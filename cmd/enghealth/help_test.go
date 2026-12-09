// ENGMODEL-OWNER-UNIT: FU-CODE-HEALTH
package main

import (
	"strings"
	"testing"
)

// enghealth scan -h and check -h say what each measures or compares, their
// exit codes and where the rules are documented, before their flags.
//
// TRLC-LINKS: REQ-EMG-158
func TestHealthHelpSaysWhatEachCommandDoes(t *testing.T) {
	for sub, wants := range map[string][]string{
		"scan":  {"usage: enghealth scan --model", "engmod-health/1", "not CodeScene's Code Health", "Exit codes:", "go doc ./internal/health", "-fail-on-error"},
		"check": {"usage: enghealth check --model", "merge base", "engmod-health-delta/1", "fetch-depth: 0", "Exit codes:", "-base string"},
	} {
		code, _, stderr := runCLI(sub, "-h")
		if code != exitOK {
			t.Errorf("enghealth %s -h exits %d, want %d", sub, code, exitOK)
		}
		if missing := missingTexts(stderr, wants); len(missing) > 0 {
			t.Errorf("enghealth %s -h lacks %q:\n%s", sub, missing, stderr)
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
