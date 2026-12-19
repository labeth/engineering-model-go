// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The KiCad check of the datasheets (ADR-EMG-337): the Datasheet property
// of a symbol names the datasheet record of its part. The model rules of
// the datasheets are in validate (electronics_datasheets.go).

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// projectVariable is the KiCad variable of the project folder.
const projectVariable = "${KIPRJMOD}"

// checkSymbolDatasheet warns at a symbol whose Datasheet property, not
// empty or ~, names neither the url nor the file of the datasheet record of
// the part with its MPN.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolDatasheet(s kicad.Symbol) {
	value := strings.TrimSpace(s.Properties[PropDatasheet])
	if value == "" || value == "~" {
		return
	}
	p, ok := c.symbolPart(s)
	if !ok {
		return
	}
	d, ok := c.x.b.Electronics.Electronics.Datasheet(p.Datasheet)
	if !ok || c.namesDatasheet(value, d) {
		return
	}
	c.report(CodeDatasheetMismatch, s.Source, fmt.Sprintf("symbol %s (MPN %q) has the Datasheet %q, but the datasheet %q of its part %q is %s",
		s.Reference, p.MPN, value, d.ID, p.ID, datasheetPlaces(d)))
}

// symbolPart is the part of a symbol's MPN: the part its EM_PART names when
// that part has the MPN, else the part with the MPN, compared without case.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) symbolPart(s kicad.Symbol) (model.Part, bool) {
	mpn := strings.TrimSpace(s.Properties[PropMPN])
	if mpn == "" {
		return model.Part{}, false
	}
	if id := strings.TrimSpace(s.Properties[PropPart]); id != "" {
		p, ok := c.x.parts[id]
		return p, ok && strings.EqualFold(strings.TrimSpace(p.MPN), mpn)
	}
	for _, p := range c.x.b.Electronics.Electronics.Parts {
		if strings.EqualFold(strings.TrimSpace(p.MPN), mpn) {
			return p, true
		}
	}
	return model.Part{}, false
}

// namesDatasheet reports whether a Datasheet value names the record: a URL
// as written, a path as the record's file.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) namesDatasheet(value string, d model.Datasheet) bool {
	if strings.Contains(value, "://") {
		return value == strings.TrimSpace(d.URL)
	}
	file := strings.TrimSpace(d.File)
	return file != "" && c.kicadPath(value) == filepath.Clean(c.abs(file))
}

// kicadPath is a Datasheet path as KiCad opens it: from the project folder,
// the folder of the board's root schematic, also for ${KIPRJMOD}.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) kicadPath(value string) string {
	project := filepath.Dir(c.abs(c.scan.Board.Schematic))
	value = filepath.FromSlash(strings.Replace(value, projectVariable, project, 1))
	if !filepath.IsAbs(value) {
		value = filepath.Join(project, value)
	}
	return filepath.Clean(value)
}

// datasheetPlaces says where a record is: its url and its file.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func datasheetPlaces(d model.Datasheet) string {
	var places []string
	for _, p := range []string{d.URL, d.File} {
		if p = strings.TrimSpace(p); p != "" {
			places = append(places, fmt.Sprintf("%q", p))
		}
	}
	return strings.Join(places, " and ")
}
