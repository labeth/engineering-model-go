// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package testutil

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Edit replaces Old with New once in File of a fixture copy; the test fails
// when Old is not in the file, so an edit cannot silently miss.
type Edit struct {
	File, Old, New string
}

// ElectronicsFixture copies the generic sensor node board of
// internal/electronics/testdata/node into a temporary directory, applies the
// edits and returns the manifest path. The model workspace is off.
// TRLC-LINKS: REQ-EMG-310
func ElectronicsFixture(t testing.TB, edits ...Edit) string {
	t.Helper()
	NoWorkspace(t)
	_, self, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(self), "..", "electronics", "testdata", "node")
	dir := t.TempDir()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		data, err := os.ReadFile(path)
		if err == nil {
			WriteFile(t, filepath.Join(dir, rel), string(data))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range edits {
		ApplyEdit(t, dir, e)
	}
	return filepath.Join(dir, "engmod.yml")
}

// ApplyEdit applies one edit to a file below dir.
// TRLC-LINKS: REQ-EMG-310
func ApplyEdit(t testing.TB, dir string, e Edit) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(e.File))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), e.Old) {
		t.Fatalf("edit of %s: %q is not in the file", e.File, e.Old)
	}
	WriteFile(t, path, strings.Replace(string(data), e.Old, e.New, 1))
}
