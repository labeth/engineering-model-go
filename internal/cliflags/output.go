// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteOutputFile writes the output of a command to path, creating the
// directories above it first, so `--out generated/X` works in a fresh
// checkout without a `mkdir -p`.
// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func WriteOutputFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create the output directory of %s: %w", path, err)
	}
	return os.WriteFile(path, data, 0o644)
}
