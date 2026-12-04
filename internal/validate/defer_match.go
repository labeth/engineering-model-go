// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// deferMatcher matches POA&M defers entries to diagnostics by code and stable
// location (ADR-EMG-095). It reads the documents once, on the first entry that
// needs a location, and caches the location of each path. With patterns set
// it also honours an entry that names a rule (a code pattern or no location)
// as ADR-EMG-033 did, while lifecycle.poam_defers_pattern is in rollout.
type deferMatcher struct {
	b        model.Bundle
	loc      *locator
	cache    map[string]string
	patterns bool
}

// patternDefersCode is the rule of a defers entry that names a rule instead
// of findings: a code pattern or an entry without a path or ref.
const patternDefersCode = "lifecycle.poam_defers_pattern"

// newDeferMatcher returns a matcher for the bundle under the rollout rules.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-246
func newDeferMatcher(b model.Bundle, rules map[string]RuleRollout) *deferMatcher {
	return &deferMatcher{b: b, cache: map[string]string{}, patterns: honoursPatternDefers(b, rules)}
}

// honoursPatternDefers reports whether the entries that name a rule are still
// honoured: lifecycle.poam_defers_pattern is off or at warn and the project
// has not raised it (ADR-EMG-095 staged; from its promotion to enforce such
// an entry defers nothing).
// TRLC-LINKS: REQ-EMG-246
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func honoursPatternDefers(b model.Bundle, rules map[string]RuleRollout) bool {
	maturity := rules[patternDefersCode].Maturity
	staged := maturity == MaturityWarn || maturity == MaturityOff
	return staged && !raised(b, patternDefersCode)
}

// stable is the stable location of a diagnostic path.
// TRLC-LINKS: REQ-EMG-221, REQ-EMG-222
func (m *deferMatcher) stable(path string) string {
	if s, ok := m.cache[path]; ok {
		return s
	}
	if m.loc == nil {
		m.loc = newLocator(m.b)
	}
	s := m.loc.stable(path)
	m.cache[path] = s
	return s
}

// matches reports whether a defers entry names a diagnostic: the exact code,
// and a path that is the diagnostic's path or its stable location, or a ref
// that is the ID of an item on the stable location (a requirement, a unit, an
// interface or any other entity the finding is at or below). An entry without
// a location, or with a code pattern, names no finding (scoped): the deferred
// set lists findings, never a rule (ADR-EMG-095), except while the matcher
// honours such entries (codeMatches).
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-222, REQ-EMG-246
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *deferMatcher) matches(d model.POAMDefer, x Diagnostic) bool {
	if !m.codeMatches(d, x.Code) {
		return false
	}
	return m.pathMatches(strings.TrimSpace(d.Path), x.Path) && m.refMatches(strings.TrimSpace(d.Ref), x.Path)
}

// codeMatches reports whether the code of an entry names the code: exactly
// for an entry that names findings; for one that names a rule, as a pattern
// (family.* is a prefix) only while the matcher honours such entries.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-246
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *deferMatcher) codeMatches(d model.POAMDefer, code string) bool {
	if scoped(d) {
		return strings.TrimSpace(d.Code) == code
	}
	return m.patterns && matchCodePattern(d.Code, code)
}

// pathMatches reports whether an entry path, when set, is the diagnostic path
// or its stable location.
// TRLC-LINKS: REQ-EMG-222
func (m *deferMatcher) pathMatches(entry, path string) bool {
	return entry == "" || entry == path || entry == m.stable(path)
}

// refMatches reports whether an entry ref, when set, is the ID of an item on
// the stable location of the diagnostic path.
// TRLC-LINKS: REQ-EMG-222
func (m *deferMatcher) refMatches(ref, path string) bool {
	return ref == "" || strings.Contains(m.stable(path), "["+ref+"]")
}

// scoped reports whether a defers entry can name findings: an exact code (no
// *) and a path or ref.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func scoped(d model.POAMDefer) bool {
	located := strings.TrimSpace(d.Path) != "" || strings.TrimSpace(d.Ref) != ""
	return located && !strings.Contains(d.Code, "*")
}

// deferIndex is the honoured POA&M items of the project tier with the matcher
// that binds their defers entries to diagnostics.
type deferIndex struct {
	items []activePoamItem
	match *deferMatcher
}

// find returns the ID of the first honoured item with an entry that names the
// diagnostic, or "". With exact set only an entry that names findings counts:
// the deferred set of a rule at enforce-new is its exact entries, never a
// pattern of the old form.
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-221, REQ-EMG-246
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x deferIndex) find(d Diagnostic, exact bool) string {
	for _, p := range x.items {
		if x.match.anyMatches(p.item.Defers, d, exact) {
			return strings.TrimSpace(p.item.ID)
		}
	}
	return ""
}

// anyMatches reports whether one of the entries names the diagnostic; with
// exact set an entry that names a rule is skipped.
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-221, REQ-EMG-246
func (m *deferMatcher) anyMatches(defers []model.POAMDefer, d Diagnostic, exact bool) bool {
	for _, entry := range defers {
		if (!exact || scoped(entry)) && m.matches(entry, d) {
			return true
		}
	}
	return false
}

// DeferCovers returns, for the documents of a bundle, whether a defers entry
// (outer) names every finding another entry (inner) can name, by the matching
// that defers a finding (ADR-EMG-095): the inner path as a finding path, so a
// file covers a line of it, a stable location the position it resolves and a
// ref the paths below it. An inner entry with only a ref is covered by an
// entry of the same code and ref; one that names a rule (a code pattern or no
// location) only by the same entry. enghealth check compares the POA&M defers
// of the head with those of the base with it, so that rewriting an entry to
// name fewer findings is no weakening (REQ-EMG-223).
// TRLC-LINKS: REQ-EMG-223
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func DeferCovers(b model.Bundle) func(outer, inner model.POAMDefer) bool {
	m := newDeferMatcher(b, rolloutIndex(nil))
	return m.covers
}

// covers is DeferCovers with the matcher of the bundle.
// TRLC-LINKS: REQ-EMG-223
func (m *deferMatcher) covers(outer, inner model.POAMDefer) bool {
	if trimDefer(outer) == trimDefer(inner) {
		return true
	}
	if !scoped(inner) {
		return false
	}
	if sameRefEntry(outer, inner) {
		return true
	}
	path := strings.TrimSpace(inner.Path)
	return path != "" && m.matches(outer, Diagnostic{Code: strings.TrimSpace(inner.Code), Path: path})
}

// sameRefEntry reports whether outer names findings by the code and the ref
// of inner alone, without a path: it names every finding inner can name.
// TRLC-LINKS: REQ-EMG-223
func sameRefEntry(outer, inner model.POAMDefer) bool {
	o, i := trimDefer(outer), trimDefer(inner)
	return o.Ref != "" && o == model.POAMDefer{Code: i.Code, Ref: i.Ref}
}

// trimDefer is a defers entry without the spaces around its fields.
// TRLC-LINKS: REQ-EMG-223
func trimDefer(d model.POAMDefer) model.POAMDefer {
	return model.POAMDefer{Code: strings.TrimSpace(d.Code), Path: strings.TrimSpace(d.Path), Ref: strings.TrimSpace(d.Ref)}
}
