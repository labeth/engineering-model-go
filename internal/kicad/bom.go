// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

// The BOM reader (ADR-EMG-323). kicad-cli sch export bom writes one CSV per
// variant (--variant <name>; the default variant without it); the variant
// overrides of KiCad 10 (DNP, excluded from the BOM, a substituted MPN or
// value) appear there and not in the netlist. The reader takes the columns
// by their header labels, case-insensitively: Reference (or Ref, Refs),
// Value, Footprint, MPN, Manufacturer, EM_PART and DNP. A grouped row's
// references ("C3,C4" or the range "C3-C5") become one row each.
//
//	kicad-cli sch export bom --variant lite \
//	  --fields 'Reference,Value,Footprint,MPN,Manufacturer,EM_PART,${DNP}' \
//	  --labels 'Reference,Value,Footprint,MPN,Manufacturer,EM_PART,DNP' \
//	  -o hardware/board/bom/lite.csv hardware/board/board.kicad_sch

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// BOMRow is one reference of a BOM export.
type BOMRow struct {
	Reference    string
	Value        string
	Footprint    string
	MPN          string
	Manufacturer string
	Part         string
	DNP          bool
	Line         int
}

// MaxBOMRows is the most references one BOM export may list.
const MaxBOMRows = 1 << 16

// bomColumns are the header labels of each field.
var bomColumns = map[string]string{
	"reference": "ref", "references": "ref", "ref": "ref", "refs": "ref", "designator": "ref",
	"value": "value", "footprint": "footprint", "mpn": "mpn", "manufacturer": "manufacturer",
	"em_part": "part", "dnp": "dnp", "${dnp}": "dnp",
}

// ReadBOM reads a kicad-cli BOM CSV inside tree within the limits.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadBOM(tree, abs string) ([]BOMRow, error) {
	data, err := ReadBounded(tree, abs)
	if err != nil {
		return nil, err
	}
	rows, err := ParseBOM(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(abs), err)
	}
	return rows, nil
}

// ParseBOM parses a BOM CSV with a header row.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ParseBOM(data []byte) ([]BOMRow, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("no header row")
	}
	cols := headerColumns(records[0])
	if _, ok := cols["ref"]; !ok {
		return nil, fmt.Errorf("no Reference column in the header %q", strings.Join(records[0], ","))
	}
	var out []BOMRow
	for i, rec := range records[1:] {
		out = append(out, rowsOf(rec, cols, i+2)...)
		if len(out) > MaxBOMRows {
			return nil, fmt.Errorf("more than %d references", MaxBOMRows)
		}
	}
	return out, nil
}

// headerColumns maps each known field to its column.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func headerColumns(header []string) map[string]int {
	out := map[string]int{}
	for i, h := range header {
		if field, ok := bomColumns[strings.ToLower(strings.TrimSpace(h))]; ok {
			out[field] = i
		}
	}
	return out
}

// rowsOf are the rows of one record, one per reference.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func rowsOf(rec []string, cols map[string]int, line int) []BOMRow {
	cell := func(field string) string {
		if i, ok := cols[field]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	base := BOMRow{Value: cell("value"), Footprint: cell("footprint"), MPN: cell("mpn"), Manufacturer: cell("manufacturer"),
		Part: cell("part"), DNP: dnpCell(cell("dnp")), Line: line}
	var out []BOMRow
	for _, ref := range ExpandReferences(cell("ref")) {
		row := base
		row.Reference = ref
		out = append(out, row)
	}
	return out
}

// dnpCell reads the DNP column: KiCad writes DNP (or a check mark) for a
// part that is not fitted and nothing for one that is.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func dnpCell(v string) bool {
	switch strings.ToLower(v) {
	case "", "0", "no", "false", "fitted":
		return false
	}
	return true
}

// ExpandReferences splits a reference list (comma, space or semicolon
// separated) and expands the ranges KiCad writes (C3-C5), at most
// MaxBOMRows references.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ExpandReferences(list string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ';' || unicode.IsSpace(r) }) {
		out = append(out, expandRange(part)...)
	}
	return out
}

// expandRange expands one reference or range of one prefix.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func expandRange(part string) []string {
	lo, hi, ok := strings.Cut(part, "-")
	if !ok {
		return []string{part}
	}
	first, last := refOf(lo), refOf(hi)
	if !validRange(first, last) {
		return []string{part}
	}
	var out []string
	for n := first.number; n <= last.number; n++ {
		out = append(out, first.prefix+strconv.Itoa(n))
	}
	return out
}

// splitReference is a reference split into its letters and its number.
type splitReference struct {
	prefix string
	number int
}

// refOf splits a reference.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func refOf(ref string) splitReference {
	prefix, n := splitRef(ref)
	return splitReference{prefix: prefix, number: n}
}

// validRange reports whether two split references bound a range of one
// prefix of at most MaxBOMRows references.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func validRange(first, last splitReference) bool {
	if first.prefix == "" || first.prefix != last.prefix {
		return false
	}
	return first.number >= 0 && last.number >= first.number && last.number-first.number <= MaxBOMRows
}

// splitRef splits a reference into its letters and its number (-1 when
// it has none).
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func splitRef(ref string) (string, int) {
	i := strings.IndexFunc(ref, unicode.IsDigit)
	if i <= 0 {
		return ref, -1
	}
	n, err := strconv.Atoi(ref[i:])
	if err != nil {
		return ref, -1
	}
	return ref[:i], n
}

// RefPrefix is the letters of a reference (R of R12).
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func RefPrefix(ref string) string {
	i := strings.IndexFunc(ref, func(r rune) bool { return !unicode.IsLetter(r) })
	if i < 0 {
		return ref
	}
	return ref[:i]
}

// PositionReferences are the references of a kicad-cli position file
// (CSV, a Ref column first), in file order; a file that is not CSV is an
// error, never an empty list.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func PositionReferences(data []byte) ([]string, error) {
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("position file: %w", err)
	}
	if len(rows) < 2 {
		return nil, nil
	}
	out := make([]string, 0, len(rows)-1)
	for _, r := range rows[1:] {
		out = append(out, strings.TrimSpace(r[0]))
	}
	return out, nil
}
