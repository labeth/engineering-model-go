// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// The parser reads lists, bare and quoted atoms with escapes and the line
// each node starts on.
// Mutation: not counting the newline inside a string puts the next node on
// the wrong line.
// TRLC-LINKS: REQ-EMG-311
func TestParseReadsListsAtomsAndLines(t *testing.T) {
	doc, err := Parse("(kicad_sch\n\t(property \"Ref\\\"x\" \"a\nb\")\n\t(pin \"1\" (uuid u))\n)")
	if err != nil {
		t.Fatal(err)
	}
	pin := doc.First("pin")
	if pin == nil {
		t.Fatalf("no pin in %+v", doc)
	}
	got := fmt.Sprintf("%s %q %s %d %s", doc.Head(), doc.Properties()[`Ref"x`], pin.Arg(1), pin.Line, pin.Value("uuid"))
	if want := `kicad_sch "a\nb" 1 4 u`; got != want {
		t.Errorf("parsed %s, want %s", got, want)
	}
}

// Unbalanced, unterminated, too deep and stray input is an error, never a
// partial tree.
// Mutation: dropping the depth limit lets a deeply nested file through.
// TRLC-LINKS: REQ-EMG-311
func TestParseRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"unbalanced":   "(a (b)",
		"extra close":  "(a))",
		"unterminated": `(a "b)`,
		"stray atom":   "a (b)",
		"too deep":     strings.Repeat("(", MaxExprDepth+1) + strings.Repeat(")", MaxExprDepth+1),
		"empty":        "",
	}
	for name, src := range cases {
		if _, err := Parse(src); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// A file outside the tree, a symlink, a file behind a symlinked folder and
// a file above the size limit are refused.
// Mutation: following symlinks reads the target outside the tree.
// TRLC-LINKS: REQ-EMG-311
func TestReadBoundedRefusesUnsafeFiles(t *testing.T) {
	tree, outside := t.TempDir(), t.TempDir()
	testutil.WriteFile(t, filepath.Join(outside, "x.kicad_sch"), "(kicad_sch)")
	testutil.WriteFile(t, filepath.Join(tree, "ok.kicad_sch"), "(kicad_sch)")
	link := filepath.Join(tree, "link.kicad_sch")
	dirLink := filepath.Join(tree, "sub")
	if os.Symlink(filepath.Join(outside, "x.kicad_sch"), link) != nil || os.Symlink(outside, dirLink) != nil {
		t.Skip("symlinks are not available")
	}
	big := filepath.Join(tree, "big.kicad_sch")
	testutil.WriteFile(t, big, "("+strings.Repeat(" ", MaxFileBytes)+")")
	if _, err := ReadBounded(tree, filepath.Join(tree, "ok.kicad_sch")); err != nil {
		t.Fatalf("a plain file is refused: %v", err)
	}
	for name, path := range map[string]string{
		"outside": filepath.Join(outside, "x.kicad_sch"), "symlink": link,
		"symlinked folder": filepath.Join(dirLink, "x.kicad_sch"), "too large": big,
		"missing": filepath.Join(tree, "none.kicad_sch"), "parent": filepath.Join(tree, "..", "x"),
	} {
		if _, err := ReadBounded(tree, path); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// The schematic reader walks the sheet hierarchy by sheet names, reads the
// properties of sheets and symbols, the pins with their names and types
// from the library cache, and skips power symbols' references from the
// orphan checks by marking them.
// TRLC-LINKS: REQ-EMG-311
func TestReadSchematicOfTheFixture(t *testing.T) {
	tree, _ := filepath.Abs(filepath.Join("..", "electronics", "testdata", "node"))
	sch, problems := ReadSchematic(tree, filepath.Join(tree, "hardware", "node.kicad_sch"))
	if len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
	var sheets []string
	for _, s := range sch.Sheets {
		sheets = append(sheets, s.Path+"<"+s.Parent+">"+s.Properties["EM_BLOCK"])
	}
	if got, want := strings.Join(sheets, ","), "/<>,/power/</>BLK-POWER,/sensor/</>BLK-SENSOR"; got != want {
		t.Errorf("sheets = %s, want %s", got, want)
	}
	i := slices.IndexFunc(sch.Symbols, func(s Symbol) bool { return s.Reference == "U2" })
	if i < 0 || len(sch.Symbols[i].Pins) == 0 {
		t.Fatalf("no U2 with pins in %+v", sch.Symbols)
	}
	u2 := sch.Symbols[i]
	got := fmt.Sprintf("%s %s %d %s %s", u2.Sheet, u2.Properties["EM_PART"], len(u2.Pins), u2.Pins[0].Name, u2.Pins[0].Type)
	if want := "/sensor/ PART-TEMP 4 VDD power_in"; got != want {
		t.Errorf("U2 = %s, want %s", got, want)
	}
}

// A sheet that includes an ancestor is a problem and is not read twice.
// TRLC-LINKS: REQ-EMG-311
func TestReadSchematicRefusesSheetCycles(t *testing.T) {
	tree := t.TempDir()
	sheet := func(file string) string {
		return `(kicad_sch (sheet (property "Sheetname" "loop") (property "Sheetfile" "` + file + `") (uuid "u1")))`
	}
	testutil.WriteFile(t, filepath.Join(tree, "a.kicad_sch"), sheet("b.kicad_sch"))
	testutil.WriteFile(t, filepath.Join(tree, "b.kicad_sch"), sheet("a.kicad_sch"))
	sch, problems := ReadSchematic(tree, filepath.Join(tree, "a.kicad_sch"))
	if len(problems) == 0 || !strings.Contains(problems[0].Message, "a.kicad_sch") {
		t.Fatalf("no cycle problem: %+v", problems)
	}
	if len(sch.Sheets) != 2 {
		t.Errorf("sheets = %d, want 2", len(sch.Sheets))
	}
}

// The netlist reader gives the net of each pin, the pins of a reference
// with the library pin name and type, and the component references.
// Mutation: taking the pin name from pinfunction gives VDD_1 instead of VDD.
// TRLC-LINKS: REQ-EMG-311
func TestParseNetlistOfTheFixture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "electronics", "testdata", "node", "hardware", "node.net.xml"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := ParseNetlist(data)
	if err != nil {
		t.Fatal(err)
	}
	net, _ := n.PinNet("J1", "3")
	pins := n.PinsOf("U2")
	i := slices.IndexFunc(pins, func(p PinOnNet) bool { return p.Pin == "1" })
	if i < 0 {
		t.Fatalf("no U2.1 in %+v", pins)
	}
	got := fmt.Sprintf("J1.3=%s U2.1=%s/%s/%s refs=%s", net, pins[i].Name, pins[i].Type, pins[i].Net, strings.Join(n.References(), ","))
	if want := "J1.3=I2C_SDA U2.1=VDD/power_in/+3V3 refs=C1,C2,C3,D1,J1,R1,R2,U1,U2,U3"; got != want {
		t.Errorf("netlist = %s\nwant      %s", got, want)
	}
	if _, err := ParseNetlist([]byte("<export><nets>")); err == nil {
		t.Error("a truncated netlist parses")
	}
}

// A board file escapes the slash and the other characters of a net name;
// the reader gives the name the netlist writes.
// Mutation: reading the raw name reports every unconnected pad of a
// multi-function pin as on another net.
// TRLC-LINKS: REQ-EMG-323
func TestBoardFileNetNamesAreUnescaped(t *testing.T) {
	for raw, want := range map[string]string{
		"unconnected-(U1-PB7{slash}PB8-Pad1)": "unconnected-(U1-PB7/PB8-Pad1)",
		"A{colon}B{dblquote}C{lt}D{gt}":       `A:B"C<D>`,
		"+3V3":                                "+3V3",
	} {
		if got := UnescapeNet(raw); got != want {
			t.Errorf("UnescapeNet(%q) = %q, want %q", raw, got, want)
		}
	}
}
