// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// runCLI runs engkicad with the arguments and returns the exit code and
// both streams.
func runCLI(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, streams{out: &out, err: &errOut})
	return code, out.String(), errOut.String()
}

// engkicad -h lists its commands under commands: and exits 0; no command or
// an unknown one is a usage error.
// TRLC-LINKS: REQ-EMG-311
func TestHelpListsTheCommands(t *testing.T) {
	code, stdout, _ := runCLI("-h")
	if code != exitOK {
		t.Errorf("engkicad -h exits %d", code)
	}
	for _, want := range []string{"usage: engkicad <command>", "commands:\n", "  check ", "  rules ", "  rust ", "  bom ", "  release "} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help lacks %q:\n%s", want, stdout)
		}
	}
	if code, _, _ := runCLI(); code != exitUsage {
		t.Errorf("no command exits %d", code)
	}
	if code, _, _ := runCLI("nope"); code != exitUsage {
		t.Errorf("an unknown command exits %d", code)
	}
}

// check exits 0 on the clean fixture; a model without the electronics
// document is a usage error.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-317
func TestCheckExitCodes(t *testing.T) {
	clean := testutil.ElectronicsFixture(t)
	if code, stdout, stderr := runCLI("check", "--model", clean); code != exitOK || !strings.Contains(stdout, "ok: no electronics findings") {
		t.Fatalf("clean check = %d\n%s%s", code, stdout, stderr)
	}
	plain := testutil.ElectronicsFixture(t, testutil.Edit{File: "engmod.yml", Old: "  electronics: [model/electronics.yml]\n", New: ""})
	if code, _, stderr := runCLI("check", "--model", plain); code != exitUsage || !strings.Contains(stderr, "documents.electronics") {
		t.Errorf("check without the document = %d: %s", code, stderr)
	}
}

// check exits 1 on a broken fixture and lists the findings in JSON.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-317
func TestCheckReportsFindingsInJSON(t *testing.T) {
	broken := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "address: 0x50", New: "address: 0x48"})
	code, stdout, _ := runCLI("check", "--model", broken, "--format", "json")
	var diags []struct{ Code, Severity string }
	if code != exitFail || json.Unmarshal([]byte(stdout), &diags) != nil {
		t.Fatalf("broken check = %d\n%s", code, stdout)
	}
	codes := map[string]bool{}
	for _, d := range diags {
		codes[d.Code] = true
	}
	if !codes["electronics.i2c_address_duplicate"] || !codes["electronics.generated_stale"] {
		t.Errorf("findings = %+v; want the duplicate address and the stale constants", diags)
	}
}

// rules and rust --check pass on the committed files, fail after a model
// change, and without --check write the file so the next check passes.
// Mutation: writing outside the model folder or not writing the file at
// all leaves the second check failing.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
func TestGeneratorsWriteAndCheck(t *testing.T) {
	manifest := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    value: 0.4\n", New: "    value: 0.6\n"})
	if code, _, _ := runCLI("rust", "--model", manifest, "--check"); code != exitOK {
		t.Errorf("rust --check fails on the committed constants")
	}
	if code, _, stderr := runCLI("rules", "--model", manifest, "--check"); code != exitFail || !strings.Contains(stderr, "stale") {
		t.Fatalf("rules --check after a change = %d: %s", code, stderr)
	}
	if code, stdout, _ := runCLI("rules", "--model", manifest); code != exitOK || !strings.Contains(stdout, "wrote hardware/node.kicad_dru") {
		t.Fatalf("rules = %d: %s", code, stdout)
	}
	assertWritten(t, filepath.Join(filepath.Dir(manifest), "hardware", "node.kicad_dru"), "(min 0.6mm)")
	if code, _, _ := runCLI("rules", "--model", manifest, "--check"); code != exitOK {
		t.Errorf("rules --check fails after writing")
	}
}

// assertWritten asserts that the file holds the text.
func assertWritten(t *testing.T, path, text string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), text) {
		t.Fatalf("written file lacks %q: %v\n%s", text, err, data)
	}
}

// A generated path outside the model folder is refused.
// TRLC-LINKS: REQ-EMG-319
func TestGeneratorRefusesPathsOutsideTheModel(t *testing.T) {
	manifest := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    kicadRules: hardware/node.kicad_dru\n", New: "    kicadRules: ../escape.kicad_dru\n"})
	if code, _, stderr := runCLI("rules", "--model", manifest); code != exitUsage || !strings.Contains(stderr, "outside the model folder") {
		t.Errorf("rules outside the model = %d: %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(manifest)), "escape.kicad_dru")); err == nil {
		t.Error("the file outside the model was written")
	}
}

// A generated file is never written through a symlink that leads out of the
// model folder: neither a symlinked folder on its path nor a symlinked
// target. The file outside stays as it was and the run exits 1.
// Mutation: os.MkdirAll and os.WriteFile on the joined path follow both.
// TRLC-LINKS: REQ-EMG-319
func TestGeneratorRefusesSymlinksOutOfTheModel(t *testing.T) {
	for _, c := range []struct{ name, rules, link, target string }{
		{"folder", "gen/node.kicad_dru", "gen", ""},
		{"target", "hardware/out.kicad_dru", "hardware/out.kicad_dru", "outside.kicad_dru"},
	} {
		t.Run(c.name, func(t *testing.T) {
			manifest := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    kicadRules: hardware/node.kicad_dru\n", New: "    kicadRules: " + c.rules + "\n"})
			outside := t.TempDir()
			testutil.WriteFile(t, filepath.Join(outside, "outside.kicad_dru"), "mine")
			if err := os.Symlink(filepath.Join(outside, c.target), filepath.Join(filepath.Dir(manifest), filepath.FromSlash(c.link))); err != nil {
				t.Fatal(err)
			}
			if code, _, stderr := runCLI("rules", "--model", manifest); code != 1 {
				t.Errorf("rules through a symlinked %s = %d: %s", c.name, code, stderr)
			}
			assertOutsideUntouched(t, outside)
		})
	}
}

// assertOutsideUntouched asserts that the folder outside the model holds
// only its own file, unchanged.
func assertOutsideUntouched(t *testing.T, outside string) {
	t.Helper()
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 1 {
		t.Fatalf("the folder outside the model holds %v: %v", entries, err)
	}
	if data, _ := os.ReadFile(filepath.Join(outside, "outside.kicad_dru")); string(data) != "mine" {
		t.Errorf("the file outside the model was overwritten: %q", data)
	}
}

// A generator validates the electronics document first: a layout constraint
// on an unknown net class is an error, so rules prints it, writes nothing and
// exits 1 instead of writing a rule with an empty net class pattern.
// Mutation: generating without validModel writes the rule with an empty pattern.
// TRLC-LINKS: REQ-EMG-319
func TestGeneratorWritesNothingForAnInvalidModel(t *testing.T) {
	manifest := testutil.ElectronicsFixture(t, testutil.Edit{File: "model/electronics.yml", Old: "    netClass: NC-POWER\n", New: "    netClass: NC-GHOST\n"})
	rules := filepath.Join(filepath.Dir(manifest), "hardware", "node.kicad_dru")
	before, err := os.ReadFile(rules)
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runCLI("rules", "--model", manifest)
	if code != 1 || stdout != "" {
		t.Fatalf("rules on an invalid model = %d\n%s%s", code, stdout, stderr)
	}
	for _, want := range []string{"NC-GHOST", "nothing is written"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the error output lacks %q:\n%s", want, stderr)
		}
	}
	if after, _ := os.ReadFile(rules); string(after) != string(before) {
		t.Errorf("rules on an invalid model changed %s:\n%s", filepath.Base(rules), after)
	}
}
