// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A relative --code-root names a directory below the current directory, not
// below the model's, and one that does not exist is an error; an empty value
// stays empty (the module root).
// Mutation: returning the value unchanged, or accepting a missing directory,
// fails this test.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-063
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestCodeRootIsRelativeToTheCurrentDirectory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "model"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for value, want := range map[string]string{"": "", ".": dir, " ./model ": filepath.Join(dir, "model"), dir: dir} {
		requireCodeRoot(t, value, want)
	}
	_, err = CodeRoot("src")
	if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "src")) {
		t.Errorf("a missing code root must be an error naming the resolved path, got %v", err)
	}
}

// requireCodeRoot fails the test unless CodeRoot resolves value to want.
func requireCodeRoot(t *testing.T, value, want string) {
	t.Helper()
	if got, err := CodeRoot(value); err != nil || got != want {
		t.Errorf("CodeRoot(%q) = %q, %v; want %q", value, got, err, want)
	}
}
