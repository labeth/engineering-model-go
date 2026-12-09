// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/datamodel"
)

const guide = `engdatamodel writes the data model diagrams between the markers of README.md,
docs/data-model.md (every record kind with its fields and their meaning, from
the comments of the CUE schema) and docs/data-model-full.md (every kind and
link), all from the canonical CUE schema in internal/model/schema. With -check
it writes nothing and exits 1 when a file differs from a fresh generation.

  go run ./cmd/engdatamodel
  go run ./cmd/engdatamodel -check
`

// main regenerates the data model diagrams of the README and the data model
// reference from the canonical CUE schema, or with -check lists the files
// that are out of date.
// TRLC-LINKS: REQ-EMG-292
func main() {
	fs := flag.NewFlagSet("engdatamodel", flag.ExitOnError)
	root := fs.String("root", ".", "repository root that holds README.md and docs/")
	check := fs.Bool("check", false, "report out-of-date files instead of writing them")
	fs.Usage = cliflags.Usage(fs, "engdatamodel [-root <dir>] [-check]", guide)
	_ = fs.Parse(os.Args[1:])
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
