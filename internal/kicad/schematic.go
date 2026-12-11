// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

// The KiCad schematic reader. It reads the .kicad_sch files of a board
// directly, as s-expressions (KiCad 7 and later, where each symbol carries
// its instances): the hierarchy of sheets from the root sheet with the
// properties of each sheet, the symbols with their properties and the pins
// of their library symbols (number, name and electrical type). It does not
// derive connectivity from wire coordinates; the nets come from the XML
// netlist (netlist.go).

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// MaxFileBytes is the largest KiCad file the reader reads, MaxSheetFiles
// the most sheet files one board reads (counting each instance of a reused
// sheet) and MaxSheetDepth the deepest sheet nesting. A larger file, a
// non-regular file (symlink, device, FIFO) and a path outside the tree are
// not read, so an untrusted repository cannot make a scan read an
// unbounded, blocking or foreign file.
const (
	MaxFileBytes  = 8 << 20
	MaxSheetFiles = 512
	MaxSheetDepth = 32
)

// Sheet is one instance of a hierarchical sheet. Path is the sheet path of
// sheet names from the root, as the netlist writes it (/power/; the root is
// /), UUIDPath the same path of sheet UUIDs. Source is file:line of the
// (sheet ...) entry in the parent, or the root file.
type Sheet struct {
	Path       string
	UUIDPath   string
	Name       string
	File       string
	Parent     string
	Properties map[string]string
	Source     string
}

// LibPin is one pin of a library symbol.
type LibPin struct {
	Number string
	Name   string
	Type   string
}

// Symbol is one placed symbol by reference designator (the units of a
// multi-unit symbol are merged): its sheet path, properties, the pins of
// its library symbol and where it is. Power marks a power symbol or flag,
// which is no part.
type Symbol struct {
	Reference  string
	Value      string
	LibID      string
	Sheet      string
	Properties map[string]string
	Pins       []LibPin
	Source     string
	Power      bool
	// OnBoard is false for a symbol marked (on_board no), which the netlist
	// leaves out.
	OnBoard bool
	// DNP is true for a symbol the default variant does not fit (dnp yes).
	DNP bool
}

// Schematic is the hierarchy of a board: its sheets in visit order, its
// symbols by reference and the revision of the root sheet's title block.
type Schematic struct {
	Root     string
	Sheets   []Sheet
	Symbols  []Symbol
	Revision string
}

// Problem is a file the reader could not read, or a structure it skipped.
type Problem struct {
	Path    string
	Message string
}

// reader is the state of one ReadSchematic: the tree the files must stay
// in, the sheets and symbols read so far and the problems.
type reader struct {
	tree     string
	revision string
	files    int
	sheets   []Sheet
	symbols  map[string]*Symbol
	order    []string
	problems []Problem
}

// sheetVisit is one sheet instance to read: the file and the paths of the
// instance.
type sheetVisit struct {
	sheet Sheet
	abs   string
	depth int
	chain map[string]bool
}

// ReadSchematic reads the hierarchy whose root sheet is root (a path inside
// tree). Files that cannot be read are problems; what could be read is
// returned.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE, DO-KICAD-DESIGN
func ReadSchematic(tree, root string) (Schematic, []Problem) {
	r := &reader{tree: tree, symbols: map[string]*Symbol{}}
	rel := r.rel(root)
	r.visit(sheetVisit{sheet: Sheet{Path: "/", File: rel, Properties: map[string]string{}, Source: rel + ":1"}, abs: root, chain: map[string]bool{}})
	out := Schematic{Root: rel, Sheets: r.sheets, Revision: r.revision}
	for _, ref := range r.order {
		out.Symbols = append(out.Symbols, *r.symbols[ref])
	}
	return out, r.problems
}

// rel is a path relative to the tree, with forward slashes.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *reader) rel(abs string) string {
	rel, err := filepath.Rel(r.tree, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

// problem records a problem.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *reader) problem(path, format string, args ...any) {
	r.problems = append(r.problems, Problem{Path: path, Message: fmt.Sprintf(format, args...)})
}

// visit reads one sheet instance and the sheets below it.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (r *reader) visit(v sheetVisit) {
	doc, ok := r.load(v)
	if !ok {
		return
	}
	if v.sheet.UUIDPath == "" {
		v.sheet.UUIDPath = "/" + doc.Value("uuid")
		r.revision = doc.First("title_block").Value("rev")
	}
	r.sheets = append(r.sheets, v.sheet)
	pins := libraryPins(doc)
	for _, s := range doc.All("symbol") {
		r.addSymbol(v.sheet, s, pins)
	}
	chain := withFile(v.chain, v.abs)
	for _, s := range doc.All("sheet") {
		r.visitChild(v, s, chain)
	}
}

// load reads and parses the file of a sheet visit within the limits.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (r *reader) load(v sheetVisit) (*Expr, bool) {
	switch {
	case v.chain[v.abs]:
		r.problem(v.sheet.Source, "sheet %s includes itself (%s)", v.sheet.Path, v.sheet.File)
		return nil, false
	case v.depth > MaxSheetDepth:
		r.problem(v.sheet.Source, "sheets nested deeper than %d", MaxSheetDepth)
		return nil, false
	case r.files >= MaxSheetFiles:
		r.problem(v.sheet.Source, "more than %d sheet files", MaxSheetFiles)
		return nil, false
	}
	r.files++
	doc, err := ReadExprFile(r.tree, v.abs)
	if err != nil {
		r.problem(v.sheet.File, "%v", err)
		return nil, false
	}
	return doc, true
}

// withFile is a copy of the include chain with one more file.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func withFile(chain map[string]bool, abs string) map[string]bool {
	out := make(map[string]bool, len(chain)+1)
	for k := range chain {
		out[k] = true
	}
	out[abs] = true
	return out
}

// visitChild visits the sheet a (sheet ...) entry of the parent places.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *reader) visitChild(parent sheetVisit, s *Expr, chain map[string]bool) {
	props := s.Properties()
	name, file := firstOf(props, "Sheetname", "Sheet name"), firstOf(props, "Sheetfile", "Sheet file")
	source := fmt.Sprintf("%s:%d", parent.sheet.File, s.Line)
	if name == "" || file == "" {
		r.problem(source, "sheet without Sheetname or Sheetfile")
		return
	}
	abs := filepath.Join(filepath.Dir(parent.abs), filepath.FromSlash(file))
	child := Sheet{
		Path: parent.sheet.Path + name + "/", UUIDPath: parent.sheet.UUIDPath + "/" + s.Value("uuid"),
		Name: name, File: r.rel(abs), Parent: parent.sheet.Path, Properties: props, Source: source,
	}
	r.visit(sheetVisit{sheet: child, abs: abs, depth: parent.depth + 1, chain: chain})
}

// firstOf is the first non-empty property of the names.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func firstOf(props map[string]string, names ...string) string {
	for _, n := range names {
		if v := strings.TrimSpace(props[n]); v != "" {
			return v
		}
	}
	return ""
}

// addSymbol adds a placed symbol of a sheet instance, merging the units of
// one reference.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *reader) addSymbol(sheet Sheet, s *Expr, lib map[string]libSymbol) {
	props := s.Properties()
	ref := instanceReference(s, sheet.UUIDPath, props["Reference"])
	if ref == "" {
		return
	}
	ls := lib[s.Value("lib_id")]
	unit, _ := strconv.Atoi(s.Value("unit"))
	if existing, ok := r.symbols[ref]; ok {
		existing.Pins = mergePins(existing.Pins, ls.unitPins(unit))
		return
	}
	r.symbols[ref] = &Symbol{
		Reference: ref, Value: props["Value"], LibID: s.Value("lib_id"), Sheet: sheet.Path, Properties: props,
		Pins: ls.unitPins(unit), Source: fmt.Sprintf("%s:%d", sheet.File, s.Line),
		Power: ls.power || strings.HasPrefix(ref, "#"), OnBoard: s.Value("on_board") != "no", DNP: s.Value("dnp") == "yes",
	}
	r.order = append(r.order, ref)
}

// instanceReference is the reference of a symbol in the sheet instance
// with the UUID path: its (instances (project (path ...))) entry, else its
// Reference property.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func instanceReference(s *Expr, uuidPath, fallback string) string {
	for _, project := range s.First("instances").All("project") {
		if p := pathOf(project, uuidPath); p != nil {
			return strings.TrimSpace(p.Value("reference"))
		}
	}
	return strings.TrimSpace(fallback)
}

// pathOf is the (path ...) entry of a project instance for the UUID path,
// nil when it has none.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func pathOf(project *Expr, uuidPath string) *Expr {
	for _, p := range project.All("path") {
		if p.Arg(1) == uuidPath {
			return p
		}
	}
	return nil
}

// libSymbol is a library symbol of the schematic's cache: its pins by unit
// (0 is common to all units) and whether it is a power symbol.
type libSymbol struct {
	pins  map[int][]LibPin
	power bool
}

// unitPins are the pins of one unit: its own and the common ones.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (l libSymbol) unitPins(unit int) []LibPin {
	if unit == 0 {
		unit = 1
	}
	return mergePins(append([]LibPin(nil), l.pins[0]...), l.pins[unit])
}

// mergePins adds the pins of more that have a number not yet in pins.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func mergePins(pins, more []LibPin) []LibPin {
	seen := map[string]bool{}
	for _, p := range pins {
		seen[p.Number] = true
	}
	for _, p := range more {
		if !seen[p.Number] {
			seen[p.Number] = true
			pins = append(pins, p)
		}
	}
	sort.SliceStable(pins, func(i, j int) bool { return pinLess(pins[i].Number, pins[j].Number) })
	return pins
}

// pinLess orders pin numbers numerically where both are numbers.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func pinLess(a, b string) bool {
	x, errA := strconv.Atoi(a)
	y, errB := strconv.Atoi(b)
	if errA == nil && errB == nil {
		return x < y
	}
	return a < b
}

// libraryPins reads the (lib_symbols ...) cache of a schematic file.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func libraryPins(doc *Expr) map[string]libSymbol {
	out := map[string]libSymbol{}
	for _, s := range doc.First("lib_symbols").All("symbol") {
		ls := libSymbol{pins: map[int][]LibPin{}, power: s.First("power") != nil}
		for _, unit := range s.All("symbol") {
			n := unitNumber(unit.Arg(1))
			ls.pins[n] = append(ls.pins[n], unitLibPins(unit)...)
		}
		out[s.Arg(1)] = ls
	}
	return out
}

// unitNumber is the unit of a unit symbol name NAME_<unit>_<style>.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unitNumber(name string) int {
	parts := strings.Split(name, "_")
	if len(parts) < 3 {
		return 0
	}
	n, _ := strconv.Atoi(parts[len(parts)-2])
	return n
}

// unitLibPins are the pins of one unit symbol.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unitLibPins(unit *Expr) []LibPin {
	var pins []LibPin
	for _, p := range unit.All("pin") {
		pins = append(pins, LibPin{Number: p.Value("number"), Name: p.Value("name"), Type: p.Arg(1)})
	}
	return pins
}

// ReadExprFile reads and parses one KiCad s-expression file inside tree:
// a regular file of at most MaxFileBytes, not a symlink, whose path does
// not leave the tree.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadExprFile(tree, abs string) (*Expr, error) {
	data, err := ReadBounded(tree, abs)
	if err != nil {
		return nil, err
	}
	doc, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(abs), err)
	}
	return doc, nil
}

// ReadBounded reads a file inside tree within the limits of the reader; a
// file in a folder that does not exist is missing, not outside the tree.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadBounded(tree, abs string) ([]byte, error) {
	if !InsideOrNew(tree, abs) {
		return nil, fmt.Errorf("%s is outside the model folder", filepath.Base(abs))
	}
	info, err := os.Lstat(abs)
	switch {
	case err != nil:
		return nil, fmt.Errorf("%s: %w", filepath.Base(abs), os.ErrNotExist)
	case !info.Mode().IsRegular():
		return nil, fmt.Errorf("%s is not a regular file (a symlink is not followed)", filepath.Base(abs))
	case info.Size() > MaxFileBytes:
		return nil, fmt.Errorf("%s is larger than %d bytes", filepath.Base(abs), MaxFileBytes)
	}
	return os.ReadFile(abs)
}

// Inside reports whether abs lies inside tree, lexically and with no
// symlinked folder on the way.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func Inside(tree, abs string) bool {
	return inside(tree, abs, false)
}

// InsideOrNew reports whether abs lies inside tree with no symlinked
// folder on the way, where the folders from the first missing one on are
// yet to be made.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func InsideOrNew(tree, abs string) bool {
	return inside(tree, abs, true)
}

// inside is the walker of Inside and InsideOrNew: abs is inside tree
// lexically and no folder of it below tree is a symlink; with missingOK a
// missing folder ends the walk as inside.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func inside(tree, abs string, missingOK bool) bool {
	rel, err := filepath.Rel(tree, abs)
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	dir := tree
	for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(rel)), "/") {
		dir = filepath.Join(dir, part)
		if ok, done := plainFolder(dir, missingOK); !ok || done {
			return ok
		}
	}
	return true
}

// plainFolder judges one folder of the walk: ok when it is a folder that is
// not a symlink, or missing with missingOK, which also ends the walk (done).
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func plainFolder(dir string, missingOK bool) (ok, done bool) {
	info, err := os.Lstat(dir)
	if missingOK && errors.Is(err, fs.ErrNotExist) {
		return true, true
	}
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return false, false
	}
	return true, false
}
