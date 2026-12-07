// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// addKindFields copies the kind fields a requirement authors to its row
// (ADR-EMG-275), trimmed; a field the requirement does not write stays empty
// and is omitted from the JSON, so the rows of a model without kind fields do
// not change.
// TRLC-LINKS: REQ-EMG-278
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func (row *Row) addKindFields(r model.Requirement) {
	row.Kind = strings.TrimSpace(r.Kind)
	row.ForEach = strings.TrimSpace(r.ForEach)
	row.Until = strings.TrimSpace(r.Until)
	row.After = strings.TrimSpace(r.After)
	if r.Deadline != nil {
		d := *r.Deadline
		d.Unit, d.Clock = strings.TrimSpace(d.Unit), strings.TrimSpace(d.Clock)
		row.Deadline = &d
	}
	for _, e := range r.Evidence {
		if e = strings.TrimSpace(e); e != "" {
			row.Evidence = append(row.Evidence, e)
		}
	}
}
