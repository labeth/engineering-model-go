// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CodeRoot resolves the --code-root value of a command. An empty value stays
// empty: the library scans the module root. A relative path names a directory
// below the current directory, as a shell user means it: the library resolves
// a relative code root against the directory of the model, so before this
// `engdoc --model model/engmod.yml --code-root .` scanned model/ only and
// reported none of the code findings. A path that does not exist is an error,
// never a scan of nothing or a silent fallback to the module root.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-063
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func CodeRoot(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	abs, err := filepath.Abs(value)
	if err != nil {
		return "", fmt.Errorf("--code-root %s: %w", value, err)
	}
	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("--code-root %s (resolved against the current directory to %s): %w", value, abs, err)
	}
	return abs, nil
}

// MustCodeRoot is CodeRoot for main functions: it prints the error and exits
// with status 2.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-063
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func MustCodeRoot(value string) string {
	root, err := CodeRoot(value)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	return root
}
