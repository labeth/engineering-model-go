// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// deferMatcher matches POA&M defers entries to diagnostics by code and stable
// location (ADR-EMG-095). It reads the documents once, on the first entry that
// needs a location, and caches the location of each path.
type deferMatcher struct {
	b     model.Bundle
	loc   *locator
	cache map[string]string
}

// newDeferMatcher returns a matcher for the bundle.
// TRLC-LINKS: REQ-EMG-222
func newDeferMatcher(b model.Bundle) *deferMatcher {
	return &deferMatcher{b: b, cache: map[string]string{}}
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
// set lists findings, never a rule (ADR-EMG-095).
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-222
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *deferMatcher) matches(d model.POAMDefer, x Diagnostic) bool {
	if !scoped(d) || strings.TrimSpace(d.Code) != x.Code {
		return false
	}
	return m.pathMatches(strings.TrimSpace(d.Path), x.Path) && m.refMatches(strings.TrimSpace(d.Ref), x.Path)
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
// diagnostic, or "".
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x deferIndex) find(d Diagnostic) string {
	for _, p := range x.items {
		if x.match.anyMatches(p.item.Defers, d) {
			return strings.TrimSpace(p.item.ID)
		}
	}
	return ""
}

// anyMatches reports whether one of the entries names the diagnostic.
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-221
func (m *deferMatcher) anyMatches(defers []model.POAMDefer, d Diagnostic) bool {
	for _, entry := range defers {
		if m.matches(entry, d) {
			return true
		}
	}
	return false
}
