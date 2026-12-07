// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package asciidoc

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// requirementKindFields lists the kind fields a requirement authors
// (ADR-EMG-275) as labeled values for its section of the architecture
// document: kind, for each, deadline, until, after and evidence. A field the
// requirement does not write is left out, so a requirement without kind
// fields renders as before.
// TRLC-LINKS: REQ-EMG-278
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR, DO-ARCHITECTURE-DOCUMENT
func requirementKindFields(r model.Requirement) []asciidocLabeledValue {
	var out []asciidocLabeledValue
	add := func(label, value string) {
		if value = oneLineText(value); value != "" {
			out = append(out, asciidocLabeledValue{Label: label, Value: value})
		}
	}
	add("Kind", r.Kind)
	add("For each", r.ForEach)
	if r.Deadline != nil {
		add("Deadline", r.Deadline.String())
	}
	add("Until", r.Until)
	add("After", r.After)
	add("Evidence", strings.Join(r.Evidence, ", "))
	return out
}
