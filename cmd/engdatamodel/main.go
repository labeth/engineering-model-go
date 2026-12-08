// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/labeth/engineering-model-go/internal/datamodel"
)

// main regenerates the data model diagrams of the README and the data model
// reference from the canonical CUE schema, or with -check lists the files
// that are out of date.
// TRLC-LINKS: REQ-EMG-292
func main() {
	root := flag.String("root", ".", "repository root that holds README.md and docs/")
	check := flag.Bool("check", false, "report out-of-date files instead of writing them")
	flag.Parse()
	if err := run(*root, *check); err != nil {
		fmt.Fprintln(os.Stderr, "engdatamodel:", err)
		os.Exit(1)
	}
}

// run writes the generated files, or checks that they are current.
// TRLC-LINKS: REQ-EMG-292
func run(root string, check bool) error {
	if !check {
		return datamodel.Write(root)
	}
	stale, err := datamodel.Stale(root)
	if err != nil {
		return err
	}
	if len(stale) > 0 {
		return fmt.Errorf("out of date: %s; run %s", strings.Join(stale, ", "), datamodel.UpdateCommand)
	}
	return nil
}
