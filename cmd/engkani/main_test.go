// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/kani"
)

// fixture is the crate and the output of a real cargo kani run of it.
const fixture = "../../internal/kani/testdata"

// runCLI runs engkani with args and stdin.
func runCLI(stdin string, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, streams{in: strings.NewReader(stdin), out: &stdout, err: &stderr})
	return code, stdout.String(), stderr.String()
}

// demoModel writes engmod.yml and the demo crate under crates/demo of a fresh
// model root and returns the root.
func demoModel(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{"kanidemo/lib.rs.txt": "crates/demo/src/lib.rs", "kanidemo/Cargo.toml.txt": "crates/demo/Cargo.toml"}
	for src, dst := range files {
		data, err := os.ReadFile(filepath.Join(fixture, src))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, filepath.FromSlash(dst))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "engmod.yml"), []byte("schemaVersion: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// rowFacts is what a test reads of a record row.
func rowFacts(row kani.Row) string {
	return fmt.Sprintf("%s %s line=%d verdict=%s failed=%d/%d failures=%d unwind=%d/%s", row.Crate, row.CrateDir, row.Line, row.Verdict,
		row.FailedChecks, row.Checks, len(row.Failures), row.Unwind, row.UnwindSource)
}

// recordedRows reads the record of the model at root by harness.
func recordedRows(t *testing.T, root string) map[string]kani.Row {
	t.Helper()
	results, err := kani.ReadResults(filepath.Join(root, "generated", "kani", "results.json"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]kani.Row{}
	for _, row := range results.Harnesses {
		rows[row.Harness] = row
	}
	return rows
}

// record writes one row per harness of the real run, located in the crate
// sources, with the crate hash; it exits 1 because one harness failed, and a
// second record of the same crate replaces its rows.
// TRLC-LINKS: REQ-EMG-254
func TestRecordWritesOneRowPerHarness(t *testing.T) {
	root := demoModel(t)
	args := []string{"record", "--model", filepath.Join(root, "engmod.yml"), "--crate", filepath.Join(root, "crates", "demo"), "--log", filepath.Join(fixture, "cargo-kani-0.68.0.log")}
	code, stdout, stderr := runCLI("", append(args, "--default-unwind", "8")...)
	requireEqual(t, []any{code, strings.Contains(stdout, "recorded 6 harnesses of crate kanidemo (5 passed, 1 failed) in generated/kani/results.json"), strings.Contains(stderr, "FAIL verification::half_is_wrong")}, []any{exitFail, true, true})
	rows := recordedRows(t, root)
	sha, _ := kani.SourceHash(filepath.Join(root, "crates", "demo"))
	for _, row := range rows {
		requireEqual(t, []string{row.SourceSha256, row.File}, []string{sha, "crates/demo/src/lib.rs"})
	}
	requireEqual(t, len(rows), 6)
	requireEqual(t, []string{rowFacts(rows["verification::sum_is_bounded"]), rowFacts(rows["verification::clamp_add_never_wraps"]), rowFacts(rows["verification::half_is_wrong"])}, []string{
		"kanidemo crates/demo line=44 verdict=successful failed=0/68 failures=0 unwind=5/attribute",
		"kanidemo crates/demo line=33 verdict=successful failed=0/1 failures=0 unwind=8/default",
		"kanidemo crates/demo line=52 verdict=failed failed=1/4 failures=1 unwind=8/default",
	})
	code, _, _ = runCLI("", args...)
	requireEqual(t, []int{code, len(recordedRows(t, root))}, []int{exitFail, 6})
}

// requireEqual fails unless got deeply equals want.
func requireEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// A passing run read from stdin exits 0; usage errors, a directory without a
// crate and output without a harness exit 2 and write nothing.
// TRLC-LINKS: REQ-EMG-254
func TestRecordInputsAndUsage(t *testing.T) {
	root := demoModel(t)
	model := filepath.Join(root, "engmod.yml")
	crate := filepath.Join(root, "crates", "demo")
	pass := "Kani Rust Verifier 0.68.0 (cargo plugin)\nChecking harness verification::clamp_add_never_wraps...\n ** 0 of 1 failed\nVERIFICATION:- SUCCESSFUL\nComplete - 1 successfully verified harnesses, 0 failures, 1 total.\n"
	code, stdout, _ := runCLI(pass, "record", "--model", model, "--crate", crate)
	requireEqual(t, []any{code, strings.Contains(stdout, "1 passed, 0 failed")}, []any{exitOK, true})
	var codes []int
	for _, args := range [][]string{
		{"record"},
		{"record", "--model", model},
		{"record", "--model", model, "--crate", root},
		{"record", "--model", model, "--crate", crate, "--default-unwind", "-1"},
		{"nope"},
		{},
	} {
		code, _, _ := runCLI("", args...)
		codes = append(codes, code)
	}
	requireEqual(t, codes, []int{exitUsage, exitUsage, exitUsage, exitUsage, exitUsage, exitUsage})
	code, _, stderr := runCLI("error: could not compile\n", "record", "--model", model, "--crate", crate)
	requireEqual(t, []any{code, strings.Contains(stderr, "no harness")}, []any{exitUsage, true})
	code, stdout, _ = runCLI("", "help")
	requireEqual(t, []any{code, strings.Contains(stdout, "record")}, []any{exitOK, true})
}
