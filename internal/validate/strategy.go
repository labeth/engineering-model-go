// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the record documents: the strategy documents (ADR-EMG-293)
// and the enterprise and governance documents (ADR-EMG-294), whose
// references share these rules and codes (strategy.*). Like
// the process rules they run in two passes: the local pass
// (StrategyDiagnostics, part of Bundle) judges the references to the
// module's own records and entities, that every alias:: names a declared
// dependency, the trace links and the statements; the composed pass
// (StrategyImportDiagnostics, run by the composition with the resolved
// dependencies) judges the references to dependencies only.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// StrategyImport is a resolved dependency as the strategy references of a
// module see it: the IDs it defines and whether its selected publications
// make an ID visible.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
type StrategyImport struct {
	Known   func(id string) bool
	Visible func(id string) bool
}

// strategyChecker runs the strategy rules of one bundle in one pass.
type strategyChecker struct {
	b        model.Bundle
	index    model.StrategyIndex
	known    map[string]bool
	buckets  map[string]bool
	versions map[string]string
	imports  map[string]StrategyImport
	composed bool
	diags    []Diagnostic
}

// StrategyDiagnostics reports the findings of the strategy documents of b
// that the module itself decides: duplicate IDs, references to its own
// records and entities, undeclared aliases, the trace links and the
// statement and coherence warnings.
// The references of the fields of other documents that name a record (a
// decision's authority, a standard's owner, a data object's domain) are
// checked too, with or without a record document.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-297, REQ-EMG-298, REQ-EMG-302
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func StrategyDiagnostics(b model.Bundle) []Diagnostic {
	c := newStrategyChecker(b, nil)
	if !c.applies() {
		return nil
	}
	c.checkDuplicates()
	c.checkReferences()
	c.checkTraceLinks()
	c.checkStatements()
	c.checkMeansEnd()
	return c.diags
}

// StrategyImportDiagnostics reports the findings of the strategy references
// of b to its resolved dependencies: an ID the dependency does not define
// (strategy.reference_unknown) or that no selected publication exposes
// (strategy.reference_unpublished).
// TRLC-LINKS: REQ-EMG-295, REQ-EMG-302
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
func StrategyImportDiagnostics(b model.Bundle, imports map[string]StrategyImport) []Diagnostic {
	c := newStrategyChecker(b, imports)
	if !c.applies() {
		return nil
	}
	c.checkReferences()
	return c.diags
}

// applies reports whether the pass has anything to judge: a record document,
// or a field of another document that names a record.
// TRLC-LINKS: REQ-EMG-302
func (c *strategyChecker) applies() bool {
	return model.HasRecordDocuments(c.b) || len(c.index.Refs) > 0
}

// newStrategyChecker prepares a pass; imports nil is the local pass.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-295
func newStrategyChecker(b model.Bundle, imports map[string]StrategyImport) *strategyChecker {
	c := &strategyChecker{b: b, index: model.NewStrategyIndex(b), versions: map[string]string{}, buckets: map[string]bool{},
		imports: imports, composed: imports != nil}
	for _, d := range b.Manifest.Dependencies {
		c.versions[strings.TrimSpace(d.Alias)] = strings.TrimSpace(d.Version)
	}
	for _, k := range b.Roadmap.Buckets {
		c.buckets[strings.TrimSpace(k.ID)] = true
	}
	if !c.composed {
		c.known = localStrategyIDs(b, c.index)
	}
	return c
}

// localStrategyIDs are the IDs a local reference may name: the records of
// the record documents with their parts, every entity of the other
// documents (a capability of the contract, an actor, a requirement), the
// decisions and the definitions of the process document with the steps of
// its flows (FLOW/STEP).
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-302
func localStrategyIDs(b model.Bundle, index model.StrategyIndex) map[string]bool {
	known := model.ProcessRecordIDs(b)
	for _, r := range index.Records {
		known[r.ID] = true
	}
	if entities, err := model.BuildEntityIndex(b); err == nil {
		for _, e := range entities.Entities {
			known[e.ID] = true
		}
	}
	return known
}

// report adds a finding with its severity and remedy.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) report(code, path, message string) {
	c.diags = append(c.diags, Diagnostic{Code: code, Severity: strategySeverity(code), Path: path, Message: message, Remedy: strategyRemedies[code]})
}

// strategyWarnings are the strategy codes that are warnings: a claimed
// trace link and the statement heuristics.
var strategyWarnings = map[string]bool{
	"strategy.link_claimed_only": true, "statement.verb_first": true, "coherence.means_end": true,
}

// strategySeverity is the severity of a strategy code.
// TRLC-LINKS: REQ-EMG-297, REQ-EMG-298
func strategySeverity(code string) Severity {
	if strategyWarnings[code] {
		return SeverityWarning
	}
	return SeverityError
}

// checkDuplicates reports a record whose ID an earlier record defined.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) checkDuplicates() {
	for _, r := range c.index.Duplicates {
		first, _ := c.index.Record(r.ID)
		c.report("strategy.duplicate_id", r.Document+"."+r.Path, fmt.Sprintf("%s is defined twice: %s.%s and %s.%s", r.ID, first.Document, first.Path, r.Document, r.Path))
	}
}

// checkReferences checks every reference of the strategy documents that
// this pass decides.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-295
func (c *strategyChecker) checkReferences() {
	for _, ref := range c.index.Refs {
		c.checkReference(c.refPath(ref), ref)
	}
}

// refPath is the diagnostic path of a reference: its document and YAML path.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) refPath(ref model.StrategyRef) string {
	if r, ok := c.index.Record(ref.From); ok {
		return r.Document + "." + ref.Path
	}
	return ref.Path
}

// checkReference judges one reference: its prefix, then its target in this
// module or in the dependency it names.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-295
func (c *strategyChecker) checkReference(path string, ref model.StrategyRef) {
	alias, id := splitStrategyRef(ref.Target)
	switch {
	case alias == "" && !c.composed:
		c.checkLocal(path, ref, id)
	case alias == "":
	case !c.declared(alias):
		c.reportUndeclared(path, ref, alias)
	case !c.composed:
		c.checkWant(path, ref, id)
	default:
		c.checkImported(path, ref)
	}
}

// declared reports whether alias is a declared dependency.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) declared(alias string) bool {
	_, ok := c.versions[alias]
	return ok
}

// reportUndeclared reports an alias no dependency declares, in the local pass.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) reportUndeclared(path string, ref model.StrategyRef, alias string) {
	if !c.composed {
		c.report("strategy.dependency_undeclared", path, fmt.Sprintf("%s %s names alias %q, which engmod.yml does not declare as a dependency", ref.From, ref.Field, alias))
	}
}

// splitStrategyRef splits alias::ID; a local reference has no alias.
// TRLC-LINKS: REQ-EMG-294
func splitStrategyRef(target string) (string, string) {
	if alias, id, err := model.ParseQualifiedReference(target); err == nil && strings.Contains(target, "::") {
		return alias, id
	}
	return "", strings.TrimSpace(target)
}

// checkLocal judges a reference to this module: a horizon names a bucket,
// a decision a decision, anything else a record of its prefix that a
// document of the model defines.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) checkLocal(path string, ref model.StrategyRef, id string) {
	if problem := c.localProblem(ref, id); problem != "" {
		c.report("strategy.reference_unknown", path, fmt.Sprintf("%s %s %q %s", ref.From, ref.Field, id, problem))
		return
	}
	if !namesNoRecord(ref) && c.checkWant(path, ref, id) && !c.known[id] {
		c.report("strategy.reference_unknown", path, fmt.Sprintf("%s %s %q is defined by no document of this model", ref.From, ref.Field, id))
	}
}

// namesNoRecord reports a reference to a bucket or a decision, which name
// no strategy record.
// TRLC-LINKS: REQ-EMG-294
func namesNoRecord(ref model.StrategyRef) bool {
	return containsString(ref.Want, model.WantBucket) || containsString(ref.Want, model.WantDecision)
}

// localProblem says why a horizon or decision reference is unknown, or "".
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) localProblem(ref model.StrategyRef, id string) string {
	switch {
	case containsString(ref.Want, model.WantBucket) && len(c.buckets) > 0 && !c.buckets[id]:
		return "is not a bucket of the roadmap (roadmap.buckets)"
	case containsString(ref.Want, model.WantDecision) && !c.isDecision(id):
		return "is not a decision of this model"
	}
	return ""
}

// isDecision reports whether id is a decision of the decisions document.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) isDecision(id string) bool {
	for _, d := range c.b.Decisions.Decisions {
		if strings.TrimSpace(d.ID) == id {
			return true
		}
	}
	return false
}

// checkWant reports a reference whose ID has none of the prefixes the field
// takes; it returns whether the prefix fits.
// TRLC-LINKS: REQ-EMG-294
func (c *strategyChecker) checkWant(path string, ref model.StrategyRef, id string) bool {
	if len(ref.Want) == 0 || hasAnyPrefix(id, ref.Want) {
		return true
	}
	c.report("strategy.reference_unknown", path, fmt.Sprintf("%s %s %q must name a %s record", ref.From, ref.Field, ref.Target, strings.Join(ref.Want, ", ")))
	return false
}

// hasAnyPrefix reports whether id starts with one of the prefixes.
// TRLC-LINKS: REQ-EMG-294
func hasAnyPrefix(id string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(id, p) {
			return true
		}
	}
	return false
}

// checkImported judges a reference to a resolved dependency. A part
// (alias::VS-X/STAGE) is visible when its record is: a record a publication
// exposes exposes its parts.
// TRLC-LINKS: REQ-EMG-295, REQ-EMG-306
func (c *strategyChecker) checkImported(path string, ref model.StrategyRef) {
	alias, id := splitStrategyRef(ref.Target)
	imp, ok := c.imports[alias]
	record, _ := model.SplitPart(id)
	switch {
	case !ok:
	case imp.Known != nil && !imp.Known(id):
		c.report("strategy.reference_unknown", path, fmt.Sprintf("%s %s %q: dependency %q defines no %s", ref.From, ref.Field, ref.Target, alias, id))
	case imp.Visible != nil && !imp.Visible(record):
		c.report("strategy.reference_unpublished", path, fmt.Sprintf("%s %s %q exists in dependency %q but no publication the dependency selects exposes %s", ref.From, ref.Field, ref.Target, alias, id))
	}
}
