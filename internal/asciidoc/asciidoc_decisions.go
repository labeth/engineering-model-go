// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package asciidoc

import (
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-014, REQ-EMG-236
func buildDecisionSections(in []model.Decision) []asciidocDecisionSection {
	out := make([]asciidocDecisionSection, 0, len(in))
	for _, d := range in {
		out = append(out, asciidocDecisionSection{
			ID:           strings.TrimSpace(d.ID),
			Title:        strings.TrimSpace(d.Title),
			Status:       strings.TrimSpace(d.Status),
			Date:         strings.TrimSpace(d.Date),
			Context:      strings.TrimSpace(d.Context),
			Decision:     strings.TrimSpace(d.Decision),
			Consequences: trimmedNonBlank(d.Consequences),
			AcceptedBy:   acceptanceSummary(d.AcceptedBy),
		})
		if d.AcceptedBy != nil {
			out[len(out)-1].AcceptanceStatement = strings.TrimSpace(d.AcceptedBy.Statement)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}

// trimmedNonBlank is the trimmed items that are not blank, never nil.
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-014
func trimmedNonBlank(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if t := strings.TrimSpace(item); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-014, REQ-EMG-236
func renderDecisionsDocument(decisions []asciidocDecisionSection) string {
	if len(decisions) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("= Architecture Decision Records\n")
	b.WriteString(":toc:\n")
	b.WriteString(":toclevels: 2\n")
	b.WriteString(":sectnums:\n\n")
	for i, d := range decisions {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("[[")
		b.WriteString(d.ID)
		b.WriteString("]]\n")
		b.WriteString("== ")
		b.WriteString(d.ID)
		b.WriteString(": ")
		b.WriteString(d.Title)
		b.WriteString("\n\n")
		b.WriteString("Status:: ")
		b.WriteString(d.Status)
		b.WriteString("\n")
		b.WriteString("Date:: ")
		b.WriteString(d.Date)
		b.WriteString("\n")
		writeDecisionAcceptance(&b, d)
		b.WriteString("\n")
		b.WriteString("=== Context\n\n")
		b.WriteString(d.Context)
		b.WriteString("\n\n")
		b.WriteString("=== Decision\n\n")
		b.WriteString(d.Decision)
		b.WriteString("\n\n")
		b.WriteString("=== Consequences\n\n")
		for _, c := range d.Consequences {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// writeDecisionAcceptance writes the Accepted by and Acceptance statement
// entries of a decision that has an acceptance record.
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-236
func writeDecisionAcceptance(b *strings.Builder, d asciidocDecisionSection) {
	if d.AcceptedBy != "" {
		b.WriteString("Accepted by:: " + d.AcceptedBy + "\n")
	}
	if d.AcceptanceStatement != "" {
		b.WriteString("Acceptance statement:: " + d.AcceptanceStatement + "\n")
	}
}

// acceptanceSummary is an acceptance record on one line: the actor, then the
// date, role, independence, revision and decision that are set; "" without a
// record.
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-236
func acceptanceSummary(rec *model.AcceptanceRecord) string {
	if rec == nil {
		return ""
	}
	parts := []string{textOr(rec.Actor, "actor not set")}
	for _, f := range []struct{ label, value string }{
		{"on", rec.Date}, {"role", rec.Role}, {"independence", rec.Independence}, {"revision", rec.Revision}, {"decision", rec.DecisionRef},
	} {
		if v := strings.TrimSpace(f.value); v != "" {
			parts = append(parts, f.label+" "+v)
		}
	}
	return strings.Join(parts, ", ")
}

// textOr is the trimmed text, or fallback when it is blank.
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
// TRLC-LINKS: REQ-EMG-236
func textOr(text, fallback string) string {
	if t := strings.TrimSpace(text); t != "" {
		return t
	}
	return fallback
}
