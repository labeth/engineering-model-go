// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

import (
	"os"
	"path/filepath"
	"testing"
)

// TRLC-LINKS: REQ-EMG-010, REQ-EMG-030
func TestCFamilyOwnershipAndTestTraceInference(t *testing.T) {
	for _, ext := range []string{"c", "h", "hh", "hpp", "hxx", "cc", "cpp", "cxx"} {
		t.Run(ext, func(t *testing.T) { checkCFamilyInference(t, ext) })
	}
}

// checkCFamilyInference infers ownership, code items and checks of an
// implementation file and a file under tests/ of one extension.
func checkCFamilyInference(t *testing.T, ext string) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "tests"), 0o700); err != nil {
		t.Fatal(err)
	}
	impl := "sir_event." + ext
	writeSourceFiles(t, root, map[string]string{
		impl:                          "/* ENGMODEL-OWNER-UNIT: FU-FAUST-SIR */\n/* TRLC-LINKS: REQ-TC-001 */\nint emit(void) { return 1; }\n",
		"tests/sir_event_test." + ext: "// ENGMODEL-OWNER-UNIT: FU-TEST\n// TRLC-LINKS: REQ-TC-001, REQ-TC-002\nint check(void) { return 0; }\n",
	})
	if metadata := scanCodeMetadata(root, nil); metadata[impl].Owner != "FU-FAUST-SIR" {
		t.Fatalf("ownership lost: %+v", metadata)
	}
	assertCleanInference(t, root, "REQ-TC-001", "REQ-TC-002")
	want := map[bool]string{true: "c", false: "cpp"}[ext == "c"]
	if LanguageFromPath(impl) != want {
		t.Fatalf("publication language of %s is %q, want %q", impl, LanguageFromPath(impl), want)
	}
}
