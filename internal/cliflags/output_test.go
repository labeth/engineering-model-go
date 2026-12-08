// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An output path below directories that do not exist yet is written: the
// directories are created. A path whose parent is a file fails with a message
// that names the path.
// Mutation: dropping the MkdirAll fails this test.
// TRLC-LINKS: REQ-EMG-003
func TestWriteOutputFileCreatesTheDirectories(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "generated", "nested", "ARCHITECTURE.adoc")
	if err := WriteOutputFile(out, []byte("= Doc\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "= Doc\n" {
		t.Fatalf("read back %q, %v", data, err)
	}
	blocked := filepath.Join(dir, "generated", "nested", "ARCHITECTURE.adoc", "x.json")
	err := WriteOutputFile(blocked, []byte("{}"))
	if err == nil || !strings.Contains(err.Error(), blocked) {
		t.Fatalf("a file as parent: %v, want an error naming %s", err, blocked)
	}
}
