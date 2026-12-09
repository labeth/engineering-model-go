// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// strategyRemedies are the remedies of the strategy codes.
var strategyRemedies = map[string]string{
	"strategy.duplicate_id":           "give each record of the strategy documents a unique ID; a record that changes keeps its ID and changes its status",
	"strategy.reference_unknown":      "reference a record of the prefix the field takes (the prefix registry of the authoring contract lists them), defined in this model or published by a dependency as alias::ID",
	"strategy.dependency_undeclared":  "declare the module the alias names in engmod.yml dependencies (alias, path, version, publications), or reference an entity of this module without alias::",
	"strategy.reference_unpublished":  "ask the owner of the dependency to list the entity in a publication and select that publication in dependencies[].publications, or reference an entity it publishes",
	"strategy.link_type_mismatch":     "delivers links an initiative or bet (INI-, BET-) to a capability (CAP-); providedBy links a need (SN-) to a capability; change the type or the ends",
	"strategy.link_version_mismatch":  "pin the link to the version engmod.yml pins for the dependency (pinned: {version}) after reviewing it at that version",
	"strategy.link_claimed_only":      "have a person review the link and set status accepted with reviewedBy and reviewedOn",
	"strategy.link_review_unrecorded": "record who accepted the link and when (reviewedBy: an actor of this model, reviewedOn: YYYY-MM-DD), or set status claimed",
	"statement.verb_first":            "start the statement (the title of an initiative, bet, work package or hand-off) with the verb of what is done, read as \"child in order to parent\"",
	"coherence.means_end":             "let each goal or objective drive a broader record (objective to goal, goal to mission or vision) that says something else; swap a reversed pair and merge a tautology",
	"model.prefix_reserved":           "rename the ID with a prefix of its own kind; the prefix registry (engmod authoring contract, stableIdentifiers.registry) lists the prefixes the strategy documents own",
}

// StrategyRemedy returns the remedy of a strategy rule code (ADR-EMG-293),
// or "" for any other code: the remedy the generated reference shows.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-296
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func StrategyRemedy(code string) string {
	return strategyRemedies[code]
}

// checkTraceLinks checks the type, pin and review of every trace link.
// TRLC-LINKS: REQ-EMG-297
func (c *strategyChecker) checkTraceLinks() {
	for i, l := range c.b.TraceLinks.TraceLinks {
		path := indexedPath("traceLinks.traceLinks", i)
		c.checkLinkType(path, l)
		c.checkLinkPin(path, l)
		c.checkLinkReview(path, l)
	}
}

// linkEnds are the prefixes of the ends of the trace link types the rules
// judge: from, to.
var linkEnds = map[string][2][]string{
	model.TraceLinkDelivers:   {{"INI-", "BET-"}, {"CAP-"}},
	model.TraceLinkProvidedBy: {{"SN-"}, {"CAP-"}},
}

// checkLinkType reports a delivers or providedBy link whose ends are not of
// the kinds the type joins.
// TRLC-LINKS: REQ-EMG-297
func (c *strategyChecker) checkLinkType(path string, l model.TraceLink) {
	ends, ok := linkEnds[strings.TrimSpace(l.Type)]
	if !ok {
		return
	}
	_, from := splitStrategyRef(l.From)
	_, to := splitStrategyRef(l.To)
	if !hasAnyPrefix(from, ends[0]) || !hasAnyPrefix(to, ends[1]) {
		c.report("strategy.link_type_mismatch", path+".type", fmt.Sprintf("link %s %s must join %s to %s, not %s to %s", l.ID, l.Type, strings.Join(ends[0], " or "), strings.Join(ends[1], " or "), l.From, l.To))
	}
}

// checkLinkPin requires a link to a dependency to be pinned to the version
// engmod.yml pins.
// TRLC-LINKS: REQ-EMG-297
func (c *strategyChecker) checkLinkPin(path string, l model.TraceLink) {
	alias, _ := splitStrategyRef(l.To)
	pin, declared := c.versions[alias]
	if alias == "" || !declared {
		return
	}
	switch {
	case l.Pinned == nil || strings.TrimSpace(l.Pinned.Version) == "":
		c.report("strategy.link_version_mismatch", path+".pinned", fmt.Sprintf("link %s to %s names no pinned version; pin it to %s %s", l.ID, l.To, alias, pin))
	case strings.TrimSpace(l.Pinned.Version) != pin:
		c.report("strategy.link_version_mismatch", path+".pinned.version", fmt.Sprintf("link %s is pinned to %s %s but engmod.yml pins %s; review the link at the new version", l.ID, alias, l.Pinned.Version, pin))
	}
}

// checkLinkReview warns on a claimed link and requires an accepted one to
// record its reviewer and review date.
// TRLC-LINKS: REQ-EMG-297
func (c *strategyChecker) checkLinkReview(path string, l model.TraceLink) {
	if strings.TrimSpace(l.Status) != model.ReqLinkAccepted {
		c.report("strategy.link_claimed_only", path+".status", fmt.Sprintf("link %s is claimed, not yet reviewed; review it and set status accepted", l.ID))
		return
	}
	if by := strings.TrimSpace(l.ReviewedBy); by == "" {
		c.report("strategy.link_review_unrecorded", path+".reviewedBy", fmt.Sprintf("link %s is accepted but names no reviewedBy", l.ID))
	} else if !c.known[by] {
		c.report("strategy.link_review_unrecorded", path+".reviewedBy", fmt.Sprintf("link %s reviewedBy %q is no actor or stakeholder of this model", l.ID, by))
	}
	if on := strings.TrimSpace(l.ReviewedOn); on == "" {
		c.report("strategy.link_review_unrecorded", path+".reviewedOn", fmt.Sprintf("link %s is accepted but names no reviewedOn", l.ID))
	} else if _, err := time.Parse(time.DateOnly, on); err != nil {
		c.report("strategy.link_review_unrecorded", path+".reviewedOn", fmt.Sprintf("link %s reviewedOn %q is not a YYYY-MM-DD calendar date", l.ID, on))
	}
}

// verbFirstKinds are the records whose statement reads as an action, and
// verbFirstTitle those whose title does (an action record names what is done).
var (
	verbFirstStatement = map[string]bool{"vision": true, "mission": true, "goal": true, "objective": true}
	verbFirstTitle     = map[string]bool{"initiative": true, "bet": true, "work_package": true, "handoff": true}
)

// checkStatements warns on an action record that does not start with a verb.
// TRLC-LINKS: REQ-EMG-298
func (c *strategyChecker) checkStatements() {
	for _, r := range c.index.Records {
		text, field := r.Statement, "statement"
		if verbFirstTitle[r.Kind] {
			text, field = r.Title, "title"
		} else if !verbFirstStatement[r.Kind] || strings.TrimSpace(text) == "" {
			continue
		}
		if !VerbFirst(text) {
			c.report("statement.verb_first", r.Document+"."+r.Path+"."+field, fmt.Sprintf("%s %s %q does not start with a verb; an action reads as \"child in order to parent\"", r.ID, field, firstWords(text)))
		}
	}
}

// firstWords is the start of a text, for a message.
// TRLC-LINKS: REQ-EMG-298
func firstWords(text string) string {
	words := strings.Fields(text)
	if len(words) > 6 {
		return strings.Join(words[:6], " ") + " ..."
	}
	return strings.Join(words, " ")
}

// notVerbs are the first words that show a statement is not an imperative:
// articles, determiners and pronouns.
var notVerbs = map[string]bool{"the": true, "a": true, "an": true, "our": true, "we": true, "all": true, "every": true,
	"any": true, "each": true, "no": true, "this": true, "that": true, "more": true, "less": true, "it": true, "they": true}

// VerbFirst reports whether a statement starts like an imperative verb
// phrase: its first word is a word, not a determiner, a number, a gerund, a
// past form or a plural noun. It is the heuristic of statement.verb_first, a
// warning only.
// TRLC-LINKS: REQ-EMG-298
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func VerbFirst(statement string) bool {
	fields := strings.Fields(statement)
	if len(fields) == 0 {
		return false
	}
	w := strings.ToLower(strings.Trim(fields[0], ",.;:\"'"))
	if w == "" || notVerbs[w] || strings.ContainsAny(w[:1], "0123456789") {
		return false
	}
	return !inflected(w)
}

// inflected reports a word that reads as a gerund, a past form, a noun or a
// plural rather than an imperative ("focus" and "access" are verbs).
// TRLC-LINKS: REQ-EMG-298
func inflected(w string) bool {
	if strings.HasSuffix(w, "ed") && !strings.HasSuffix(w, "eed") {
		return true
	}
	return hasAnySuffix(w, "ing", "tion", "ment", "ness") || plural(w)
}

// plural reports a word ending in s that is no -ss, -us or -is word.
// TRLC-LINKS: REQ-EMG-298
func plural(w string) bool {
	return strings.HasSuffix(w, "s") && !hasAnySuffix(w, "ss", "us", "is")
}

// hasAnySuffix reports whether w ends in one of the suffixes.
// TRLC-LINKS: REQ-EMG-298
func hasAnySuffix(w string, suffixes ...string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(w, suffix) {
			return true
		}
	}
	return false
}

// ladderLevel is the level of a record on the means-end ladder: the vision
// and the missions are the ends (1), goals serve them (2) and objectives
// serve goals (3).
var ladderLevel = map[string]int{"vision": 1, "mission": 1, "goal": 2, "objective": 3}

// checkMeansEnd warns on a goal or objective that drives a record that is
// not broader than it (a reversed pair) or says the same (a tautology).
// TRLC-LINKS: REQ-EMG-298
func (c *strategyChecker) checkMeansEnd() {
	for _, ref := range c.index.Refs {
		if ref.Field != "to" || !strings.Contains(ref.Path, ".drives[") {
			continue
		}
		child, okChild := c.index.Record(ref.From)
		parent, okParent := c.index.Record(ref.Target)
		if okChild && okParent && ladderLevel[parent.Kind] > 0 {
			c.meansEnd(c.refPath(ref), child, parent)
		}
	}
}

// meansEnd judges one drives pair.
// TRLC-LINKS: REQ-EMG-298
func (c *strategyChecker) meansEnd(path string, child, parent model.StrategyRecord) {
	switch {
	case ladderLevel[parent.Kind] >= ladderLevel[child.Kind]:
		c.report("coherence.means_end", path, fmt.Sprintf("%s (%s) drives %s (%s), which is not broader: a reversed pair", child.ID, child.Kind, parent.ID, parent.Kind))
	case sameText(child.Statement, parent.Statement) || sameText(child.Title, parent.Title):
		c.report("coherence.means_end", path, fmt.Sprintf("%s repeats its parent %s: a tautology", child.ID, parent.ID))
	}
}

// sameText reports two non-empty texts equal but for case and spaces.
// TRLC-LINKS: REQ-EMG-298
func sameText(a, b string) bool {
	a, b = strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " ")
	return a != "" && strings.EqualFold(a, b)
}

// prefixDiagnostics reports every ID a document defines with a prefix the
// registry gives to another document or reserves.
// TRLC-LINKS: REQ-EMG-296
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func prefixDiagnostics(b model.Bundle) []Diagnostic {
	var out []Diagnostic
	for _, kind := range model.DocumentKinds {
		out = append(out, documentPrefixDiagnostics(kind, b.Sources[kind].IDs)...)
	}
	return out
}

// documentPrefixDiagnostics are the findings of the IDs of one document.
// TRLC-LINKS: REQ-EMG-296
func documentPrefixDiagnostics(document string, ids map[string]model.Position) []Diagnostic {
	var out []Diagnostic
	for _, id := range sortedSetKeys(ids) {
		if d, ok := prefixFinding(document, id); ok {
			out = append(out, d)
		}
	}
	return out
}

// prefixFinding is the finding of one ID of a document, if any.
// TRLC-LINKS: REQ-EMG-296
func prefixFinding(document, id string) (Diagnostic, bool) {
	rule, ok := model.PrefixRuleOf(id)
	if !ok || rule.AllowedIn(document) {
		return Diagnostic{}, false
	}
	where := "is reserved for a planned " + rule.Kind + " record"
	if !rule.Reserved {
		where = fmt.Sprintf("belongs to the %s records of documents.%s", rule.Kind, strings.Join(rule.Documents, ", documents."))
	}
	return Diagnostic{Code: "model.prefix_reserved", Severity: SeverityError, Path: document + "[" + id + "]",
		Message: fmt.Sprintf("%s in documents.%s: the prefix %s %s", id, document, rule.Prefix, where),
		Remedy:  strategyRemedies["model.prefix_reserved"]}, true
}

// sortedSetKeys are the keys of a map, sorted.
// TRLC-LINKS: REQ-EMG-296
func sortedSetKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
