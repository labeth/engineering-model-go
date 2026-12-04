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
		got, err := CodeRoot(value)
		if err != nil || got != want {
			t.Errorf("CodeRoot(%q) = %q, %v; want %q", value, got, err, want)
		}
	}
	if _, err := CodeRoot("src"); err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "src")) {
		t.Errorf("a missing code root must be an error naming the resolved path, got %v", err)
	}
}
