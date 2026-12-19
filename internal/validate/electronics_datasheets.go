// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The datasheet rules of the electronics document (ADR-EMG-337): a part
// names the datasheet record its values come from, each value group says
// in its source where it was read and who read it, and only a person
// verifies a value. The rules read the model only; the KiCad comparison of
// a symbol's Datasheet property is in internal/electronics.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the datasheet rules.
const (
	codeDatasheetMissing        = "electronics.datasheet_missing"
	codeValueUnsourced          = "electronics.value_unsourced"
	codeDatasheetMismatch       = "electronics.datasheet_mismatch"
	codeSourceQuoteMissing      = "electronics.source_quote_missing"
	codeSourceVerifiedNotPerson = "electronics.source_verified_not_person"
	datasheetKind               = "datasheet"
)

// datasheetRefs are the references of the parts to datasheet records: the
// datasheet, the docs and the doc of each value source.
// TRLC-LINKS: REQ-EMG-374
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) datasheetRefs() []electronicsRef {
	var refs []electronicsRef
	for i, p := range c.e.Parts {
		at := indexedPath("electronics.parts", i)
		refs = append(refs, optionalRef(at+".datasheet", p.Datasheet, datasheetKind)...)
		refs = append(refs, manyRef(at+".docs", p.Docs, datasheetKind))
		refs = append(refs, sourceDocRefs(at, p)...)
	}
	return refs
}

// sourceDocRefs are the doc references of the value sources of a part.
// TRLC-LINKS: REQ-EMG-374
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func sourceDocRefs(at string, p model.Part) []electronicsRef {
	var refs []electronicsRef
	for _, v := range p.ValueSources() {
		if v.Source != nil {
			refs = append(refs, optionalRef(at+"."+v.Path+".source.doc", v.Source.Doc, datasheetKind)...)
		}
	}
	return refs
}

// checkDatasheets runs the datasheet rules on each part.
// TRLC-LINKS: REQ-EMG-375, REQ-EMG-376, REQ-EMG-377, REQ-EMG-379, REQ-EMG-380
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkDatasheets() {
	people := NewAcceptanceRefs(c.b)
	for i, p := range c.e.Parts {
		at := indexedPath("electronics.parts", i)
		c.checkDatasheetMissing(at, p)
		c.checkDatasheetCovers(at, p)
		for _, v := range p.ValueSources() {
			g := valueGroup{at: at + "." + v.Path, part: p, value: v}
			c.checkValueUnsourced(g)
			c.checkSourceQuote(g)
			c.checkSourceVerifier(g, people)
		}
	}
}

// valueGroup is one value group of a part under check, at its path.
type valueGroup struct {
	at    string
	part  model.Part
	value model.PartValueSource
}

// limitGroups are the groups whose values the power and thermal checks
// read as limits; a part with one of them names its datasheet.
var limitGroups = map[string]bool{model.ValueGroupSupplyPin: true, model.ValueGroupThermal: true, model.ValueGroupRegulator: true}

// checkDatasheetMissing warns at a part without a datasheet whose supply
// pin, thermal or regulator values name no doc in their source.
// TRLC-LINKS: REQ-EMG-375
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkDatasheetMissing(at string, p model.Part) {
	if strings.TrimSpace(p.Datasheet) != "" {
		return
	}
	var groups []string
	for _, v := range p.ValueSources() {
		if limitGroups[v.Group] && v.Doc == "" {
			groups = append(groups, v.Path)
		}
	}
	if len(groups) == 0 {
		return
	}
	c.add(Diagnostic{Code: codeDatasheetMissing, Severity: SeverityWarning, Path: at,
		Message: fmt.Sprintf("part %q has %s values but names no datasheet, so nothing says where they were read", p.ID, strings.Join(groups, ", "))})
}

// checkDatasheetCovers warns at the datasheet of a part whose record
// covers MPNs that the part's mpn matches none of.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkDatasheetCovers(at string, p model.Part) {
	d, ok := c.e.Datasheet(p.Datasheet)
	if !ok || strings.TrimSpace(p.MPN) == "" || d.CoversMPN(p.MPN) {
		return
	}
	c.add(Diagnostic{Code: codeDatasheetMismatch, Severity: SeverityWarning, Path: at + ".datasheet",
		Message: fmt.Sprintf("part %q is %q, but its datasheet %q covers %s", p.ID, p.MPN, d.ID, strings.Join(d.Covers, ", "))})
}

// checkValueUnsourced warns at a value group of a part with a datasheet
// that has no source.
// TRLC-LINKS: REQ-EMG-376
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkValueUnsourced(g valueGroup) {
	if g.value.Source != nil || strings.TrimSpace(g.part.Datasheet) == "" {
		return
	}
	c.add(Diagnostic{Code: codeValueUnsourced, Severity: SeverityWarning, Path: g.at,
		Message: fmt.Sprintf("the %s values of part %q state no source: nothing says where in datasheet %q they were read, or who read them", g.value.Path, g.part.ID, g.part.Datasheet)})
}

// checkSourceQuote warns at a source an AI agent read from the text of a
// page, not off a graph, without a quote of the row.
// TRLC-LINKS: REQ-EMG-379
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkSourceQuote(g valueGroup) {
	s := g.value.Source
	if !needsQuote(s) {
		return
	}
	c.add(Diagnostic{Code: codeSourceQuoteMissing, Severity: SeverityWarning, Path: g.at + ".source.quote",
		Message: fmt.Sprintf("an AI agent read the %s values of part %q from page %d of %q without quoting the row, so a reviewer has to find it", g.value.Path, g.part.ID, s.Page, g.value.Doc)})
}

// needsQuote reports whether a source lacks the quote it needs: an AI
// agent read it from the text of a page (not off a graph) and quoted nothing.
// TRLC-LINKS: REQ-EMG-379
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func needsQuote(s *model.ValueSource) bool {
	if s == nil || s.FromGraph {
		return false
	}
	return strings.TrimSpace(s.By) == model.SourceByAI && strings.TrimSpace(s.Quote) == ""
}

// checkSourceVerifier reports a source verified by an agent, a bot or a
// tool: only a person verifies a value.
// TRLC-LINKS: REQ-EMG-380
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkSourceVerifier(g valueGroup, people AcceptanceRefs) {
	s := g.value.Source
	if s == nil || s.Verified == nil {
		return
	}
	if why := people.NotPerson(s.Verified.By); why != "" {
		c.add(Diagnostic{Code: codeSourceVerifiedNotPerson, Severity: SeverityError, Path: g.at + ".source.verified.by",
			Message: fmt.Sprintf("the %s values of part %q are verified by %q, %s: only a person verifies a value", g.value.Path, g.part.ID, s.Verified.By, why)})
	}
}

// datasheetRuleDocs describe the datasheet rules for the reference.
var datasheetRuleDocs = []RuleDoc{
	{Code: codeDatasheetMissing, Severity: electronicsWarning, At: "`electronics.parts[i]`",
		Rule: "a part without `datasheet` that has `supplyPins`, `thermal` or `regulator` values whose `source` names no `doc`: nothing says which document the limits the power and thermal checks read come from; a part with only `i2c` is not asked (ADR-EMG-337). At warn in v0.22 (rollout), enforce-new planned for v0.23"},
	{Code: codeValueUnsourced, Severity: electronicsWarning, At: "`electronics.parts[i].supplyPins[j]`, `.thermal`, `.regulator`, `.i2c`",
		Rule: "a value group of a part with a `datasheet` that has no `source`: nothing says where on which page the values were read, or who read them; a part without a datasheet is not asked (ADR-EMG-337). At warn in v0.22 (rollout), enforce-new planned for v0.23"},
	{Code: codeDatasheetMismatch, Severity: electronicsWarning, At: "`electronics.parts[i].datasheet`, a symbol of the schematic",
		Rule: "a part whose `datasheet` record lists `covers` (MPNs or patterns, `*` and `?` as wildcards, compared without case) that its `mpn` matches none of (model); or a symbol whose `MPN` is the `mpn` of its part (its `EM_PART`, else the part of that `mpn`) and whose `Datasheet` property, not empty or `~`, names neither the `url` nor the `file` of the part's datasheet record: a URL compares as written, a path from the project folder (`${KIPRJMOD}`, the folder of the board's root schematic) with the `file` from the model folder (KiCad, ADR-EMG-337). At warn in v0.22 (rollout), enforce-new planned for v0.23"},
	{Code: codeSourceQuoteMissing, Severity: electronicsWarning, At: "`electronics.parts[i].<group>.source.quote`",
		Rule: "a value source with `by: ai`, not `fromGraph: true`, without a `quote` of the row as printed: a reviewer has to search the page for it. Whether the quote is on the page of the pinned PDF is not checked yet (ADR-EMG-337). At warn in v0.22 (rollout), enforce-new planned for v0.23"},
	{Code: codeSourceVerifiedNotPerson, Severity: electronicsError, At: "`electronics.parts[i].<group>.source.verified.by`",
		Rule: "a value source verified by an AI model id, a provider/model id, a bot account, an engineering-flow agent or an ACT-* actor of kind agent or system (the actor rules of `acceptance.actor_not_person`): only a person checks a value against its page; fires only on the new `verified` field (ADR-EMG-337)"},
}
