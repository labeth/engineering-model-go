// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The normalized BOM (ADR-EMG-325): the stable hand-off format of one
// variant of a board for the steps after design (purchasing, stock,
// assembly). It is built from the kicad-cli BOM export of the variant and
// the parts of the model, one line per distinct fitted or unfitted MPN,
// sorted, with no time stamp, so the same design gives the same bytes.
// The JSON form is engkicad-bom/1; the CSV form has the same columns.

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// BOMFormat is the format of the normalized BOM.
const BOMFormat = "engkicad-bom/1"

// NormalBOM is the normalized BOM of one variant of a board.
type NormalBOM struct {
	Format   string    `json:"format"`
	Board    string    `json:"board"`
	Revision string    `json:"revision"`
	Variant  string    `json:"variant"`
	Lines    []BOMLine `json:"lines"`
}

// BOMLine is one line of the normalized BOM: the references of one MPN
// (or of one value and footprint without an MPN) that are fitted, or not.
type BOMLine struct {
	Part         string                `json:"part,omitempty"`
	MPN          string                `json:"mpn"`
	Manufacturer string                `json:"manufacturer"`
	Value        string                `json:"value"`
	Footprint    string                `json:"footprint"`
	Quantity     int                   `json:"quantity"`
	References   []string              `json:"references"`
	Fitted       bool                  `json:"fitted"`
	Lifecycle    string                `json:"lifecycle,omitempty"`
	ExportClass  string                `json:"exportClass,omitempty"`
	Alternates   []model.PartAlternate `json:"alternates,omitempty"`
}

// BOMInput is what a normalized BOM is built from: the variant, its BOM
// export rows and the parts of the model.
type BOMInput struct {
	Variant string
	Rows    []kicad.BOMRow
	Parts   []model.Part
}

// NormalizeBOM builds the normalized BOM of a variant from its export
// rows and the parts of the model.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func NormalizeBOM(board model.Board, in BOMInput) NormalBOM {
	byID := map[string]model.Part{}
	for _, p := range in.Parts {
		byID[p.ID] = p
	}
	lines := map[string]*BOMLine{}
	for _, r := range in.Rows {
		key := fmt.Sprintf("%t|%s|%s|%s|%s", !r.DNP, strings.ToUpper(r.MPN), r.Value, r.Footprint, r.Part)
		if lines[key] == nil {
			lines[key] = newLine(r, byID[r.Part])
		}
		lines[key].References = append(lines[key].References, r.Reference)
		lines[key].Quantity++
	}
	out := NormalBOM{Format: BOMFormat, Board: board.ID, Revision: board.Revision, Variant: in.Variant}
	for _, l := range lines {
		sort.Slice(l.References, func(i, j int) bool { return refLess(l.References[i], l.References[j]) })
		out.Lines = append(out.Lines, *l)
	}
	sort.Slice(out.Lines, func(i, j int) bool { return lineLess(out.Lines[i], out.Lines[j]) })
	return out
}

// newLine is the line of a row with the data of its part.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func newLine(r kicad.BOMRow, p model.Part) *BOMLine {
	return &BOMLine{Part: r.Part, MPN: r.MPN, Manufacturer: orElse(r.Manufacturer, p.Manufacturer), Value: r.Value, Footprint: r.Footprint,
		Fitted: !r.DNP, Lifecycle: strings.TrimSpace(p.Lifecycle), ExportClass: strings.TrimSpace(p.ExportClass), Alternates: p.Alternates}
}

// lineLess orders the fitted lines first, then by first reference.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func lineLess(a, b BOMLine) bool {
	if a.Fitted != b.Fitted {
		return a.Fitted
	}
	return refLess(a.References[0], b.References[0])
}

// refLess orders references by prefix, then number (R2 before R10).
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func refLess(a, b string) bool {
	pa, pb := kicad.RefPrefix(a), kicad.RefPrefix(b)
	if pa != pb {
		return pa < pb
	}
	na, ea := strconv.Atoi(strings.TrimPrefix(a, pa))
	nb, eb := strconv.Atoi(strings.TrimPrefix(b, pb))
	if ea != nil || eb != nil || na == nb {
		return a < b
	}
	return na < nb
}

// JSON is the normalized BOM as indented JSON with a final newline.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n NormalBOM) JSON() []byte {
	data, _ := json.MarshalIndent(n, "", "  ")
	return append(data, '\n')
}

// bomCSVHeader are the columns of the CSV form.
var bomCSVHeader = []string{"Board", "Revision", "Variant", "Part", "MPN", "Manufacturer", "Value", "Footprint", "Quantity", "References", "Fitted", "Lifecycle", "ExportClass", "Alternates"}

// CSV is the normalized BOM as CSV with a header row.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n NormalBOM) CSV() []byte {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write(bomCSVHeader)
	for _, l := range n.Lines {
		_ = w.Write([]string{n.Board, n.Revision, n.Variant, l.Part, l.MPN, l.Manufacturer, l.Value, l.Footprint, strconv.Itoa(l.Quantity),
			strings.Join(l.References, " "), strconv.FormatBool(l.Fitted), l.Lifecycle, l.ExportClass, alternatesText(l.Alternates)})
	}
	w.Flush()
	return buf.Bytes()
}

// alternatesText is the alternates as "maker MPN" joined by "; ".
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func alternatesText(alts []model.PartAlternate) string {
	out := make([]string, len(alts))
	for i, a := range alts {
		out[i] = strings.TrimSpace(a.Manufacturer + " " + a.MPN)
	}
	return strings.Join(out, "; ")
}
