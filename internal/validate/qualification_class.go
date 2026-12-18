// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The classification rules of the qualification document (ADR-EMG-338).
// The model holds only what it may hold at its own information class (the
// Information class line of the DEC-INFO-CLASS decision): a record or a
// piece of evidence above it is held as an #XRef, existence only, so the
// model can still go where its class may go. A part's export class may not
// be above the product's, and at tier product no export class may still be
// pending. The order of the classes is the organisation's ladder
// (qualification.ladders); without it nothing is compared.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// infoClassDecision is the decision that states the information class of
// the model.
const infoClassDecision = "DEC-INFO-CLASS"

// pendingExportClasses are the export classes that say there is no
// determination yet.
var pendingExportClasses = map[string]bool{"pending": true, "not-set": true}

// modelInfoClass is the information class the DEC-INFO-CLASS decision
// states on its line "Information class: <level> ...", or "".
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func modelInfoClass(b model.Bundle) string {
	for _, d := range b.Architecture.Decisions {
		if strings.TrimSpace(d.ID) != infoClassDecision {
			continue
		}
		for _, line := range strings.Split(d.Decision, "\n") {
			rest, ok := strings.CutPrefix(strings.TrimSpace(line), "Information class:")
			if fields := strings.Fields(rest); ok && len(fields) > 0 {
				return strings.Trim(fields[0], ".,;()")
			}
		}
	}
	return ""
}

// rank is the place of a class on a ladder, from 1, or 0 when the ladder
// does not list it.
// TRLC-LINKS: REQ-EMG-397, REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func rank(ladder []string, class string) int {
	for i, x := range ladder {
		if strings.EqualFold(strings.TrimSpace(x), strings.TrimSpace(class)) {
			return i + 1
		}
	}
	return 0
}

// classed is a record or piece of evidence with its information class and
// whether the model holds more of it than its existence.
type classed struct {
	path, what string
	class      *model.InfoClass
	stored     bool
}

// checkEvidenceClass reports each record of the document, piece of
// evidence and level reference that the model holds above its own
// information class, or with a class the ladder does not list
// (qualification.evidence_class_exceeds_model); an #XRef is existence only
// and never exceeds it.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkEvidenceClass() {
	ceiling := modelInfoClass(c.b)
	if c.q.Ladders == nil || len(c.q.Ladders.InfoClass) == 0 || ceiling == "" {
		return
	}
	ladder, top := c.q.Ladders.InfoClass, rank(c.q.Ladders.InfoClass, ceiling)
	for _, x := range c.classedEntries() {
		if x.class == nil || !x.stored || strings.TrimSpace(x.class.Level) == "" {
			continue
		}
		level := strings.TrimSpace(x.class.Level)
		switch r := rank(ladder, level); {
		case r == 0:
			c.add(codeQualEvidenceClass, SeverityError, x.path, fmt.Sprintf("%s has the information class %s, which the ladder %s does not list, so it cannot be shown to be at or below the class %s of the model (%s)", x.what, level, strings.Join(ladder, " < "), ceiling, infoClassDecision))
		case top > 0 && r > top:
			c.add(codeQualEvidenceClass, SeverityError, x.path, fmt.Sprintf("%s has the information class %s, above the class %s of the model (%s); hold it as an xref {env, id} to the environment that holds it, never its content", x.what, level, ceiling, infoClassDecision))
		}
	}
}

// classedEntries are the records of the document, the evidence of its
// items and the level references of its conditions.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) classedEntries() []classed {
	var out []classed
	for i, x := range c.q.Bases {
		out = append(out, classed{indexedPath("qualification.bases", i) + ".infoClass", "certification basis " + x.ID, &c.q.Bases[i].InfoClass, true})
	}
	for i, x := range c.q.Profiles {
		at := indexedPath("qualification.profiles", i)
		out = append(out, classed{at + ".infoClass", "profile " + x.ID, &c.q.Profiles[i].InfoClass, true})
		for j, cond := range x.Conditions {
			if cond.LevelRef != nil {
				out = append(out, classed{fmt.Sprintf("%s.conditions[%d].levelRef", at, j), "the level reference of " + x.ID + "/" + cond.ID, cond.LevelRef.InfoClass, cond.LevelRef.Stored()})
			}
		}
	}
	for i, x := range c.q.Items {
		at := indexedPath("qualification.items", i)
		out = append(out, classed{at + ".infoClass", "qualification item " + x.ID, &c.q.Items[i].InfoClass, true})
		for k, run := range x.Runs {
			for j, e := range run.Evidence {
				out = append(out, classed{fmt.Sprintf("%s.runs[%d].evidence[%d]", at, k, j), "evidence of " + x.ID, e.InfoClass, e.Stored()})
			}
		}
	}
	for i, x := range c.q.Deltas {
		out = append(out, classed{indexedPath("qualification.deltas", i) + ".infoClass", "delta " + x.ID, &c.q.Deltas[i].InfoClass, true})
	}
	for i, x := range c.q.Sensitivity {
		out = append(out, classed{indexedPath("qualification.sensitivity", i) + ".infoClass", "sensitivity row " + x.ID, &c.q.Sensitivity[i].InfoClass, true})
	}
	return out
}

// checkExport reports, for each basis, a part whose export class is above
// the product's on the export ladder
// (qualification.export_class_exceeds_product) and, at tier product or
// operational, a product or part whose export class is still pending or
// not set (qualification.export_pending, a warning: trade compliance
// determines it, never the engine or an agent).
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkExport() {
	_, tier, ok := EffectiveTier(c.b)
	atProduct := ok && tier >= model.TierRank(model.TierProduct)
	for i, basis := range c.q.Bases {
		product := exportClassOf(basis.Export)
		if atProduct && (product == "" || pendingExportClasses[product]) {
			c.add(codeQualExportPending, SeverityWarning, indexedPath("qualification.bases", i)+".export",
				fmt.Sprintf("the export class of product %s is %s at tier product; trade compliance determines it and the basis records the determination with its ref", strings.TrimSpace(basis.Product), orText(product, "not given")))
		}
		c.checkPartExport(basis, product, atProduct)
	}
}

// checkPartExport checks the export class of each part against the
// product's.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkPartExport(basis model.CertificationBasis, product string, atProduct bool) {
	var ladder []string
	if c.q.Ladders != nil {
		ladder = c.q.Ladders.ExportClass
	}
	for i, p := range c.b.Electronics.Electronics.Parts {
		class, at := partExportClass(p), indexedPath("electronics.parts", i)
		switch {
		case class == "":
		case pendingExportClasses[class]:
			if atProduct {
				c.add(codeQualExportPending, SeverityWarning, at, fmt.Sprintf("the export class of part %s is %s at tier product (%s)", strings.TrimSpace(p.ID), class, strings.TrimSpace(basis.ID)))
			}
		case rank(ladder, class) > 0 && rank(ladder, product) > 0 && rank(ladder, class) > rank(ladder, product):
			c.add(codeQualExportExceeds, SeverityError, at, fmt.Sprintf("part %s has the export class %s, above the class %s of product %s (%s); a part with a higher control can raise the product's: ask trade compliance", strings.TrimSpace(p.ID), class, product, strings.TrimSpace(basis.Product), strings.TrimSpace(basis.ID)))
		}
	}
}

// exportClassOf is the class of a determination, or "".
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func exportClassOf(e *model.ExportDetermination) string {
	if e == nil {
		return ""
	}
	return strings.TrimSpace(e.Class)
}

// partExportClass is the class of a part's structured export
// determination, else its exportClass text.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func partExportClass(p model.Part) string {
	if class := exportClassOf(p.Export); class != "" {
		return class
	}
	return strings.TrimSpace(p.ExportClass)
}

// orText is the value, or the text when it is empty.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func orText(value, text string) string {
	if value == "" {
		return text
	}
	return value
}
