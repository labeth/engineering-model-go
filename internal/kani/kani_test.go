// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package kani

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// realRun parses testdata/cargo-kani-0.68.0.log: the output of a real
// `cargo kani -Z function-contracts` run (Kani 0.68.0, CBMC 6.11.0) on a
// six-harness crate with a passing harness with a satisfied cover, a bounded
// loop, a failing assertion, contradicting assumptions (unreachable assertion
// and cover), an unsatisfiable cover and a contract harness.
func realRun(t *testing.T) map[string]HarnessRun {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "cargo-kani-0.68.0.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	run, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if run.KaniVersion != "0.68.0" || run.CBMCVersion != "6.11.0" || len(run.Harnesses) != 6 {
		t.Fatalf("run: %s %s %d harnesses", run.KaniVersion, run.CBMCVersion, len(run.Harnesses))
	}
	out := map[string]HarnessRun{}
	for _, h := range run.Harnesses {
		out[h.Harness] = h
	}
	return out
}

// The parser reads each harness of a real run: verdict, check, failure and
// unreachable counts, covers, failed descriptions and vacuous checks.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-257
func TestParseReadsARealCargoKaniRun(t *testing.T) {
	got := realRun(t)
	want := map[string]HarnessRun{
		"verification::clamp_add_never_wraps": {Verdict: VerdictSuccessful, Checks: 1, Covers: Covers{Total: 1, Satisfied: 1}},
		"verification::half_is_wrong": {Verdict: VerdictFailed, Checks: 4, Failed: 1,
			Failures: []string{"assertion failed: half(x) * 2 == x"}},
		"verification::half_vacuous": {Verdict: VerdictSuccessful, Checks: 3, Unreachable: 2, Covers: Covers{Total: 1, Unreachable: 1},
			Vacuous: []string{"verification::half_vacuous.assertion.1", "verification::half_vacuous.cover.1"}},
		"verification::half_cover_unsatisfied": {Verdict: VerdictSuccessful, Checks: 3, Covers: Covers{Total: 1, Unsatisfiable: 1},
			Vacuous: []string{"verification::half_cover_unsatisfied.cover.1"}},
		"verification::sum_is_bounded": {Verdict: VerdictSuccessful, Checks: 68, Unreachable: 1},
		"verification::div_contract":   {Verdict: VerdictSuccessful, Checks: 90, Unreachable: 1},
	}
	for name, w := range want {
		g := got[name]
		w.Harness = name
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, g, w)
		}
	}
}

// A cut log (the summary names more harnesses than the output holds), a log
// without a harness and a harness without a verdict line are not taken as a
// complete passing run.
// TRLC-LINKS: REQ-EMG-254
func TestParseRefusesIncompleteOutput(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "cargo-kani-0.68.0.log"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	cut := text[:strings.Index(text, "Checking harness verification::sum_is_bounded")] + "Complete - 5 successfully verified harnesses, 1 failures, 6 total.\n"
	if _, err := Parse(strings.NewReader(cut)); err == nil || !strings.Contains(err.Error(), "6 harnesses") {
		t.Errorf("a cut log must fail, got %v", err)
	}
	if _, err := Parse(strings.NewReader("error: could not compile `demo`\n")); !errors.Is(err, errNoHarness) {
		t.Errorf("a log without a harness must fail, got %v", err)
	}
	run, err := Parse(strings.NewReader("Checking harness proofs::h...\nRESULTS:\n"))
	if err != nil || run.Harnesses[0].Verdict != VerdictError {
		t.Errorf("a harness without a verdict is an error: %+v %v", run, err)
	}
}

// The terse output format has no check list; its summary lines give the
// counts and the verdict.
// TRLC-LINKS: REQ-EMG-254
func TestParseReadsTerseOutput(t *testing.T) {
	terse := "Kani Rust Verifier 0.68.0 (cargo plugin)\nChecking harness p::h...\nVERIFICATION RESULT:\n ** 0 of 12 failed (3 unreachable)\n ** 2 of 2 cover properties satisfied\n\nVERIFICATION:- SUCCESSFUL\nComplete - 1 successfully verified harnesses, 0 failures, 1 total.\n"
	run, err := Parse(strings.NewReader(terse))
	if err != nil {
		t.Fatal(err)
	}
	want := HarnessRun{Harness: "p::h", Verdict: VerdictSuccessful, Checks: 12, Unreachable: 3, Covers: Covers{Total: 2, Satisfied: 2}}
	if !reflect.DeepEqual(run.Harnesses[0], want) {
		t.Fatalf("got %+v", run.Harnesses[0])
	}
}

// A check of the code under proof whose name holds spaces (a trait method,
// <u8 as core::ops::Add>::add) is a check of its own: its Status line is not
// read as the status of the check before it, so an unreachable overflow check
// in the code does not make the harness's passing assertion vacuous.
// Mutation: a check pattern that stops at the first space fails this test.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-257
func TestParseReadsCheckNamesWithSpaces(t *testing.T) {
	out := "Checking harness proofs::add_is_bounded...\nRESULTS:\n" +
		"Check 1: proofs::add_is_bounded.assertion.1\n\t - Status: SUCCESS\n\t - Description: \"assertion failed: s <= 510\"\n\n" +
		"Check 2: <u8 as core::ops::Add>::add.arithmetic_overflow.1\n\t - Status: UNREACHABLE\n\t - Description: \"attempt to add with overflow\"\n\n" +
		"VERIFICATION:- SUCCESSFUL\nComplete - 1 successfully verified harnesses, 0 failures, 1 total.\n"
	run, err := Parse(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	want := HarnessRun{Harness: "proofs::add_is_bounded", Verdict: VerdictSuccessful}
	if !reflect.DeepEqual(run.Harnesses[0], want) {
		t.Fatalf("got %+v\nwant %+v", run.Harnesses[0], want)
	}
}

// writeCrate writes a crate with a Cargo.toml and the given files.
func writeCrate(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	files["Cargo.toml"] = "[package]\nname = \"demo\"\nversion = \"0.1.0\"\n\n[dependencies]\n"
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// The crate hash changes with any .rs file or Cargo.toml of the crate and not
// with target/, dot-directories, other files or a nested crate.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func TestSourceHashCoversTheCrateSources(t *testing.T) {
	dir := t.TempDir()
	writeCrate(t, dir, map[string]string{"src/lib.rs": "pub fn f() {}\n"})
	base, err := SourceHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeCrate(t, dir, map[string]string{"target/x.rs": "x", ".git/y.rs": "y", "README.md": "r", "inner/Cargo.toml": "[package]\nname = \"inner\"\n", "inner/src/lib.rs": "fn g() {}"})
	if again, _ := SourceHash(dir); again != base {
		t.Fatal("target/, dot-directories, other files and nested crates are not part of the hash")
	}
	writeCrate(t, dir, map[string]string{"src/lib.rs": "pub fn f() { }\n"})
	if changed, _ := SourceHash(dir); changed == base {
		t.Fatal("a change of a .rs file changes the hash")
	}
}

// A file belongs to the deepest directory with a [package] Cargo.toml; a
// workspace-only Cargo.toml is no crate. File modules follow the Rust layout.
// TRLC-LINKS: REQ-EMG-255
func TestCrateDirAndFileModule(t *testing.T) {
	root := t.TempDir()
	writeCrate(t, filepath.Join(root, "crates", "demo"), map[string]string{"src/lib.rs": ""})
	if err := os.WriteFile(filepath.Join(root, "Cargo.toml"), []byte("[workspace]\nmembers = [\"crates/*\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := CrateCache{}
	crate := filepath.Join(root, "crates", "demo")
	if got := cache.CrateDir(filepath.Join(crate, "src", "a", "b.rs")); got != crate {
		t.Fatalf("crate dir %q", got)
	}
	if got := cache.CrateDir(filepath.Join(root, "tools", "x.rs")); got != "" {
		t.Fatalf("a file outside a crate has none, got %q", got)
	}
	for file, want := range map[string]string{"src/lib.rs": "", "src/main.rs": "", "src/a/b.rs": "a::b", "src/a/mod.rs": "a", "tests/t.rs": ""} {
		if got := FileModule(crate, filepath.Join(crate, filepath.FromSlash(file))); got != want {
			t.Errorf("FileModule(%s) = %q, want %q", file, got, want)
		}
	}
	if got := HarnessPath("a", "verification", "h"); got != "a::verification::h" {
		t.Errorf("HarnessPath = %q", got)
	}
}

// requireEqual fails unless got deeply equals want.
func requireEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// found is the harness Find returns for crate directory, module and name, or
// "" when it finds none.
func found(r Results, query [3]string) string {
	row, ok := r.Find(query[0], query[1], query[2])
	if !ok {
		return ""
	}
	return row.Harness
}

// Merge replaces the rows of the recorded crate only; Find matches the full
// harness path, else a unique name, within the crate.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func TestResultsMergeAndFind(t *testing.T) {
	old := Results{Schema: Schema, Harnesses: []Row{{CrateDir: "a", Harness: "m::x"}, {CrateDir: "b", Harness: "old"}}}
	merged := old.Merge(Run{KaniVersion: "0.68.0"}, []Row{{CrateDir: "b", Harness: "v::new"}, {CrateDir: "b", Harness: "v::other"}})
	var harnesses []string
	for _, row := range merged.Harnesses {
		harnesses = append(harnesses, row.CrateDir+":"+row.Harness)
	}
	requireEqual(t, harnesses, []string{"a:m::x", "b:v::new", "b:v::other"})
	requireEqual(t, merged.KaniVersion, "0.68.0")
	requireEqual(t, []string{found(merged, [3]string{"b", "v", "new"}), found(merged, [3]string{"b", "elsewhere", "other"}), found(merged, [3]string{"a", "", "new"})}, []string{"v::new", "v::other", ""})
}

// The record round-trips through Write and ReadResults, which reports a
// missing file and refuses another schema.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func TestResultsRoundTrip(t *testing.T) {
	record := Results{Schema: Schema, KaniVersion: "0.68.0", Harnesses: []Row{{Crate: "demo", CrateDir: ".", Harness: "p::h", Verdict: VerdictSuccessful, Covers: Covers{Total: 1, Satisfied: 1}}}}
	path := filepath.Join(t.TempDir(), "generated", "kani", "results.json")
	if err := record.Write(path); err != nil {
		t.Fatal(err)
	}
	back, err := ReadResults(path)
	requireEqual(t, []any{back, err}, []any{record, error(nil)})
	_, err = ReadResults(filepath.Join(t.TempDir(), "none.json"))
	requireEqual(t, errors.Is(err, ErrNoResults), true)
	if err := os.WriteFile(path, []byte(`{"schema":"other/1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = ReadResults(path)
	requireEqual(t, err != nil && strings.Contains(err.Error(), "schema"), true)
}
