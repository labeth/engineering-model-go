// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// Each language subcommand passes --check on the committed file of its
// electronics.generate field, fails it once the file is gone, and writes
// it again so the next check passes; a language without a path is a
// usage error that names the field.
// Mutation: registering a language under the field of another writes
// the wrong file.
// TRLC-LINKS: REQ-EMG-338
func TestLanguageGeneratorsWriteAndCheck(t *testing.T) {
	manifest := testutil.ElectronicsFixture(t)
	for cmd, file := range map[string]string{"c": "firmware/include/board.h", "go": "host/hwcontract/board.go", "ts": "host/board.ts", "py": "host/board.py", "sv": "rtl/board.sv"} {
		regenerate(t, manifest, langFile{cmd: cmd, file: file})
	}
	bare := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    py: host/board.py\n", New: ""})
	if code, _, stderr := runCLI("py", "--model", bare); code != exitUsage || !strings.Contains(stderr, "electronics.generate.py") {
		t.Errorf("py without a path = %d: %s", code, stderr)
	}
}

// langFile is a language subcommand and the fixture file it writes.
type langFile struct{ cmd, file string }

// regenerate checks the committed file of a subcommand, removes it, checks
// that --check fails and writes it again with its marker.
func regenerate(t *testing.T, manifest string, lf langFile) {
	t.Helper()
	cmd, file := lf.cmd, lf.file
	abs := filepath.Join(filepath.Dir(manifest), filepath.FromSlash(file))
	if code, _, stderr := runCLI(cmd, "--model", manifest, "--check"); code != exitOK {
		t.Errorf("%s --check fails on the committed file: %s", cmd, stderr)
	}
	if err := os.Remove(abs); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(cmd, "--model", manifest, "--check"); code != exitFail {
		t.Errorf("%s --check passes without %s", cmd, file)
	}
	if code, stdout, stderr := runCLI(cmd, "--model", manifest); code != exitOK || !strings.Contains(stdout, "wrote "+file) {
		t.Fatalf("%s = %d: %s%s", cmd, code, stdout, stderr)
	}
	assertWritten(t, abs, "ENGMODEL-GENERATED: engkicad "+cmd)
}

// engkicad rules writes the rules of a board with its own rules path too.
// Mutation: generating only the document's kicadRules leaves the board's
// file unwritten.
// TRLC-LINKS: REQ-EMG-338
func TestRulesWritesTheRulesOfEachBoard(t *testing.T) {
	manifest := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    rules: hardware/node.kicad_dru\n", New: "    rules: hardware/board.kicad_dru\n"})
	if code, _, _ := runCLI("rules", "--model", manifest, "--check"); code != exitFail {
		t.Fatalf("rules --check passes without the board's file")
	}
	if code, stdout, _ := runCLI("rules", "--model", manifest); code != exitOK || !strings.Contains(stdout, "wrote hardware/board.kicad_dru") {
		t.Fatalf("rules = %d: %s", code, stdout)
	}
	if code, _, stderr := runCLI("rules", "--model", manifest, "--check"); code != exitOK {
		t.Errorf("rules --check fails after writing: %s", stderr)
	}
}
