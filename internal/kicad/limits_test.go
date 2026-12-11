// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// The reader limits are the documented numbers, written as literals so that
// a changed constant fails here: 256 nested lists and 4 Mi nodes parse, one
// more does not; a file of 8 MiB is read, one byte more is refused.
// Mutation: raising MaxExprDepth, MaxExprNodes or MaxFileBytes by one.
// TRLC-LINKS: REQ-EMG-311
func TestParserAndFileLimitsAreTheDocumentedNumbers(t *testing.T) {
	nested := func(n int) string { return strings.Repeat("(", n) + strings.Repeat(")", n) }
	atoms := func(n int) string { return "(" + strings.Repeat("a ", n) + ")" }
	limitHolds(t, limitCase{"256 nested lists", parseErr(nested(256)), parseErr(nested(257)), "deeper than 256"})
	limitHolds(t, limitCase{"4194304 nodes", parseErr(atoms(4194303)), parseErr(atoms(4194304)), "more than 4194304 nodes"})
	tree := t.TempDir()
	testutil.WriteFile(t, filepath.Join(tree, "fits.kicad_sch"), strings.Repeat(" ", 8388608))
	testutil.WriteFile(t, filepath.Join(tree, "over.kicad_sch"), strings.Repeat(" ", 8388609))
	limitHolds(t, limitCase{"8388608 bytes", readErr(tree, "fits.kicad_sch"), readErr(tree, "over.kicad_sch"), "larger than 8388608 bytes"})
}

// The sheet hierarchy is read 32 levels below the root sheet and 512 sheet
// files deep; level 33 and the 513th file are problems.
// Mutation: raising MaxSheetDepth or MaxSheetFiles by one.
// TRLC-LINKS: REQ-EMG-311
func TestSheetLimitsAreTheDocumentedNumbers(t *testing.T) {
	limitHolds(t, limitCase{"32 sheet levels", sheetProblems(sheetChain(t, 32)), sheetProblems(sheetChain(t, 33)), "sheets nested deeper than 32"})
	limitHolds(t, limitCase{"512 sheet files", sheetProblems(sheetFan(t, 511)), sheetProblems(sheetFan(t, 512)), "more than 512 sheet files"})
}

// limitCase is the result of one input at a limit and one past it, and the
// message the one past it must have.
type limitCase struct {
	name     string
	at, past error
	want     string
}

// limitHolds fails the test unless the input at the limit passed and the
// one past it failed with the wanted message.
func limitHolds(t *testing.T, c limitCase) {
	t.Helper()
	if c.at != nil {
		t.Errorf("%s: refused at the limit: %v", c.name, c.at)
	}
	if c.past == nil || !strings.Contains(c.past.Error(), c.want) {
		t.Errorf("%s: past the limit: %v, want %q", c.name, c.past, c.want)
	}
}

// parseErr is the error of parsing the text.
func parseErr(src string) error {
	_, err := Parse(src)
	return err
}

// readErr is the error of reading a file of the tree within the limits.
func readErr(tree, name string) error {
	_, err := ReadBounded(tree, filepath.Join(tree, name))
	return err
}

// sheetProblems reads the hierarchy of the root sheet and joins its
// problems into one error, nil without any.
func sheetProblems(tree string) error {
	_, problems := ReadSchematic(tree, filepath.Join(tree, "s0.kicad_sch"))
	var errs []error
	for _, p := range problems {
		errs = append(errs, errors.New(p.Message))
	}
	return errors.Join(errs...)
}

// sheetFile is a schematic that includes the named sheet files.
func sheetFile(children ...string) string {
	var b strings.Builder
	b.WriteString("(kicad_sch (uuid \"u\")\n")
	for i, c := range children {
		fmt.Fprintf(&b, "(sheet (uuid \"s%d\") (property \"Sheetname\" \"n%d\") (property \"Sheetfile\" %q))\n", i, i, c)
	}
	b.WriteString(")\n")
	return b.String()
}

// sheetChain is a tree whose root sheet s0 nests levels sheets, one below
// the other.
func sheetChain(t *testing.T, levels int) string {
	t.Helper()
	tree := t.TempDir()
	for i := 0; i < levels; i++ {
		testutil.WriteFile(t, filepath.Join(tree, fmt.Sprintf("s%d.kicad_sch", i)), sheetFile(fmt.Sprintf("s%d.kicad_sch", i+1)))
	}
	testutil.WriteFile(t, filepath.Join(tree, fmt.Sprintf("s%d.kicad_sch", levels)), sheetFile())
	return tree
}

// sheetFan is a tree whose root sheet s0 includes one leaf sheet n times.
func sheetFan(t *testing.T, n int) string {
	t.Helper()
	tree := t.TempDir()
	testutil.WriteFile(t, filepath.Join(tree, "s0.kicad_sch"), sheetFile(slicesRepeat("leaf.kicad_sch", n)...))
	testutil.WriteFile(t, filepath.Join(tree, "leaf.kicad_sch"), sheetFile())
	return tree
}

// slicesRepeat is n copies of s.
func slicesRepeat(s string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}
