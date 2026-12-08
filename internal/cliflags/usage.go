// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"flag"
	"fmt"
)

// Usage returns the usage function of a command: the synopsis line, the
// guide that says what the command writes and how to check its output, and
// the flags with their defaults, all to the output of the flag set. A
// command sets it as the Usage of its flag set and calls it when a required
// flag is missing, so -h and a wrong call print the same help.
//
// TRLC-LINKS: REQ-EMG-182
func Usage(fs *flag.FlagSet, synopsis, guide string) func() {
	return func() {
		w := fs.Output()
		fmt.Fprintf(w, "usage: %s\n\n%s\nflags:\n", synopsis, guide)
		fs.PrintDefaults()
	}
}
