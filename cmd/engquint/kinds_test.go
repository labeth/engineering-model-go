// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const kindsFixtureDir = "../../internal/export/quint/testdata/kinds"

// copyKindsFixture copies the requirement kinds fixture into a temporary
// directory and returns the path of its engmod.yml.
func copyKindsFixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(kindsFixtureDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(kindsFixtureDir, path)
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dst, "engmod.yml")
}

// requireLines reports every wanted fragment the output lacks.
func requireLines(t *testing.T, output string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(output, want) {
			t.Errorf("output lacks %q:\n%s", want, output)
		}
	}
}

// engquint generate says, for each requirement with a kind field, which
// checks cover it, and that a relational one has no Quint output.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-290
func TestGenerateReportsTheRequirementKinds(t *testing.T) {
	manifest := copyKindsFixture(t)
	code, stdout, stderr := runCLI("generate", "--model", manifest)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
	requireLines(t, stdout,
		"requirement REQ-FW-001 (invariant) in SM-FW-AUDIO [inv_fw_001]: invariant: checked in every state; quantified over TERM-FW-MEMORY-BLOCK\n",
		"requirement REQ-FW-002 (bounded-response) in SM-FW-AUDIO [deadline_req_fw_002]: bounded-response: the response comes within 2 ticks of cycles (a generated step counter)\n",
		"requirement REQ-FW-003 (liveness) in SM-FW-AUDIO [live_req_fw_003]: liveness: checked by quint verify with TLC under weak fairness of step; run mode reports it as not checked\n",
		"requirement REQ-FW-006 (relational): relational: no Quint output, a relation between two runs is not a property of one machine; verified by test, translation-validation\n")
}

// engquint check in run mode prints the liveness property as not checked in
// run mode, and passes.
//
// TRLC-LINKS: REQ-EMG-287, REQ-EMG-290
func TestCheckSaysLivenessIsNotCheckedInRunMode(t *testing.T) {
	fakeQuint(t)
	manifest := copyKindsFixture(t)
	if code, _, stderr := runCLI("generate", "--model", manifest); code != 0 {
		t.Fatalf("generate: %d %s", code, stderr)
	}
	code, stdout, stderr := runCheckCLI("--model", manifest)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
	requireLines(t, stdout, "live_req_fw_003", "REQ-FW-003  run: not checked in run mode\n", "deadline_req_fw_002", "result: pass",
		"requirement REQ-FW-006 (relational): relational: no Quint output")
	if strings.Contains(stdout, "run: not-checked") {
		t.Error("the run column must say not checked in run mode")
	}
}
