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
		if strings.TrimSpace(d.ID) == infoClassDecision {
			return infoClassLine(d.Decision)
		}
	}
	return ""
}

// infoClassLine is the first word of the "Information class:" line of a
// decision text, or "".
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func infoClassLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "Information class:")
		if fields := strings.Fields(rest); ok && len(fields) > 0 {
			return strings.Trim(fields[0], ".,;()")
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

// classLadder is the information class ladder of the organisation and
// the class of the model on it.
type classLadder struct {
	levels  []string
	ceiling string
}

// checkEvidenceClass reports each record of the document, piece of
// evidence and level reference that the model holds above its own
// information class, or with a class the ladder does not list
// (qualification.evidence_class_exceeds_model); an #XRef is existence only
// and never exceeds it.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkEvidenceClass() {
	l := classLadder{ceiling: modelInfoClass(c.b)}
	if c.q.Ladders != nil {
		l.levels = c.q.Ladders.InfoClass
	}
	if len(l.levels) == 0 || l.ceiling == "" {
		return
	}
	for _, x := range c.classedEntries() {
		if problem := l.problem(x); problem != "" {
			c.fail(codeQualEvidenceClass, x.path, problem)
		}
	}
}

// problem says why the model may not hold an entry at its class, or "".
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (l classLadder) problem(x classed) string {
	if x.class == nil || !x.stored {
		return ""
	}
	level := strings.TrimSpace(x.class.Level)
	switch r := rank(l.levels, level); {
	case level == "":
		return ""
	case r == 0:
		return fmt.Sprintf("%s has the information class %s, which the ladder %s does not list, so it cannot be shown to be at or below the class %s of the model (%s)", x.what, level, strings.Join(l.levels, " < "), l.ceiling, infoClassDecision)
	case r > rank(l.levels, l.ceiling) && rank(l.levels, l.ceiling) > 0:
		return fmt.Sprintf("%s has the information class %s, above the class %s of the model (%s); hold it as an xref {env, id} to the environment that holds it, never its content", x.what, level, l.ceiling, infoClassDecision)
	}
	return ""
}

// classedEntries are the records of the document, the evidence of the runs
// of its items and the level references of its conditions.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) classedEntries() []classed {
	out := c.recordEntries()
	for i, x := range c.q.Profiles {
		out = append(out, levelRefEntries(indexedPath("qualification.profiles", i), x)...)
	}
	for i, x := range c.q.Items {
		out = append(out, runEvidenceEntries(indexedPath("qualification.items", i), x)...)
	}
	return out
}

// recordEntries are the records of the document with their classes.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) recordEntries() []classed {
	var out []classed
	record := func(at, what string, class *model.InfoClass) {
		out = append(out, classed{at + ".infoClass", what, class, true})
	}
	for i := range c.q.Bases {
		record(indexedPath("qualification.bases", i), "certification basis "+c.q.Bases[i].ID, &c.q.Bases[i].InfoClass)
	}
	for i := range c.q.Profiles {
		record(indexedPath("qualification.profiles", i), "profile "+c.q.Profiles[i].ID, &c.q.Profiles[i].InfoClass)
	}
	for i := range c.q.Items {
		record(indexedPath("qualification.items", i), "qualification item "+c.q.Items[i].ID, &c.q.Items[i].InfoClass)
	}
	for i := range c.q.Deltas {
		record(indexedPath("qualification.deltas", i), "delta "+c.q.Deltas[i].ID, &c.q.Deltas[i].InfoClass)
	}
	for i := range c.q.Sensitivity {
		record(indexedPath("qualification.sensitivity", i), "sensitivity row "+c.q.Sensitivity[i].ID, &c.q.Sensitivity[i].InfoClass)
	}
	return out
}

// levelRefEntries are the level references of the conditions of a profile.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func levelRefEntries(at string, p model.EnvironmentProfile) []classed {
	var out []classed
	for j, cond := range p.Conditions {
		if ref := cond.LevelRef; ref != nil {
			out = append(out, classed{fmt.Sprintf("%s.conditions[%d].levelRef", at, j), "the level reference of " + p.ID + "/" + cond.ID, ref.InfoClass, ref.Stored()})
		}
	}
	return out
}

// runEvidenceEntries are the evidence of the runs of an item.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func runEvidenceEntries(at string, it model.QualificationItem) []classed {
	var out []classed
	for k, run := range it.Runs {
		for j, e := range run.Evidence {
			out = append(out, classed{fmt.Sprintf("%s.runs[%d].evidence[%d]", at, k, j), "evidence of " + it.ID, e.InfoClass, e.Stored()})
		}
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
			c.warn(codeQualExportPending, indexedPath("qualification.bases", i)+".export",
				fmt.Sprintf("the export class of product %s is %s at tier product; trade compliance determines it and the basis records the determination with its ref", strings.TrimSpace(basis.Product), orText(product, "not given")))
		}
		c.checkPartExport(basis, product, atProduct)
	}
}

// exportCheck is the export ladder, a basis with the class of its product
// and whether the tier is product or above.
type exportCheck struct {
	ladder    []string
	basis     model.CertificationBasis
	product   string
	atProduct bool
}

// checkPartExport checks the export class of each part against the
// product's.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkPartExport(basis model.CertificationBasis, product string, atProduct bool) {
	x := exportCheck{basis: basis, product: product, atProduct: atProduct}
	if c.q.Ladders != nil {
		x.ladder = c.q.Ladders.ExportClass
	}
	for i, p := range c.b.Electronics.Electronics.Parts {
		c.checkOnePartExport(x, indexedPath("electronics.parts", i), p)
	}
}

// checkOnePartExport reports a part whose class is above the product's or
// pending at tier product.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkOnePartExport(x exportCheck, at string, p model.Part) {
	class, id, basis := partExportClass(p), strings.TrimSpace(p.ID), strings.TrimSpace(x.basis.ID)
	switch {
	case class == "":
	case pendingExportClasses[class]:
		if x.atProduct {
			c.warn(codeQualExportPending, at, fmt.Sprintf("the export class of part %s is %s at tier product (%s)", id, class, basis))
		}
	case x.above(class):
		c.fail(codeQualExportExceeds, at, fmt.Sprintf("part %s has the export class %s, above the class %s of product %s (%s); a part with a higher control can raise the product's: ask trade compliance", id, class, x.product, strings.TrimSpace(x.basis.Product), basis))
	}
}

// above reports whether a class is above the product's, both on the
// ladder.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x exportCheck) above(class string) bool {
	product := rank(x.ladder, x.product)
	return product > 0 && rank(x.ladder, class) > product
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
