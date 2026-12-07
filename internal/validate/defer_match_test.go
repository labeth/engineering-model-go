// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// matchCase is one defers entry and one diagnostic path it should or should not name.
type matchCase struct {
	name, path string
	entry      model.POAMDefer
	want       bool
}

// matchCases are defers entries of the tier-keyed code.unit_unlinked.
var matchCases = []matchCase{
	{"ref of a unit", "authoredArchitecture.functionalUnits[1]", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B"}, true},
	{"ref of another unit", "authoredArchitecture.functionalUnits[1]", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-A"}, false},
	{"ref below the unit", "authoredArchitecture.functionalUnits[1].tags[0]", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B"}, true},
	{"stable path", "authoredArchitecture.functionalUnits[1]", model.POAMDefer{Code: "code.unit_unlinked", Path: "authoredArchitecture.functionalUnits[FU-B]"}, true},
	{"file without line", "internal/a.go:12", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, true},
	{"other file", "internal/a.go:12", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/b.go"}, false},
	{"ref of a requirement", "requirements[1].status", model.POAMDefer{Code: "code.unit_unlinked", Ref: "REQ-B"}, true},
	{"ref of no item", "requirements[1].status", model.POAMDefer{Code: "code.unit_unlinked", Ref: "REQ-GONE"}, false},
}

// A defers entry names a finding by the stable location of its path: a ref
// is the ID of any item on that location (a unit, a requirement), and a path
// is the path as written or its stable location, without a line number. The
// same matching decides whether an entry is unused.
// Mutation: comparing the ref with the raw path in deferMatcher.matches, or the path without its stable location, fails this test.
// TRLC-LINKS: REQ-EMG-222
func TestDefersNameFindingsByStableLocation(t *testing.T) {
	for _, c := range matchCases {
		b := rolloutBundle(model.TierProduct, "2027-01-31", c.entry)
		b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{{ID: "FU-A"}, {ID: "FU-B", Tags: []string{"t"}}}
		in := probe("code.unit_unlinked", c.path, SeverityWarning)
		d := one(t, ApplyTierPolicyAt(b, []Diagnostic{in}, rolloutAsOf))
		if got := d.PoamRef == "POAM-A"; got != c.want {
			t.Errorf("%s: deferred = %v, want %v (%+v)", c.name, got, c.want, d)
		}
		if unused := len(unusedDefers(b, []Diagnostic{in}, deferScope{asOf: rolloutAsOf, inScope: func(string) bool { return true }})) == 1; unused == c.want {
			t.Errorf("%s: unused = %v, want %v", c.name, unused, !c.want)
		}
	}
}

// unscopedEntries are defers entries that name a rule instead of findings:
// a code pattern, or no path or ref.
var unscopedEntries = []model.POAMDefer{
	{Code: "code.*", Ref: "FU-A"},
	{Code: "code.unit_*", Path: "authoredArchitecture.functionalUnits[FU-A]"},
	{Code: "code.unit_unlinked"},
	{Code: "code.unit_unlinked", Path: " ", Ref: " "},
}

// withoutRollout runs the test with the engine rollout table less the row
// of code: the rule as it is once promoted to enforce.
func withoutRollout(t *testing.T, code string) {
	t.Helper()
	saved := engineRollouts
	t.Cleanup(func() { engineRollouts = saved })
	var kept []RuleRollout
	for _, r := range saved {
		if r.Code != code {
			kept = append(kept, r)
		}
	}
	engineRollouts = kept
}

// stagedAtWarn runs the test with the codes at warn in the engine rollout
// table, as they were in v0.14 before their promotion: the warn stage that
// the table still gives a new rule.
func stagedAtWarn(t *testing.T, codes ...string) {
	t.Helper()
	saved := engineRollouts
	t.Cleanup(func() { engineRollouts = saved })
	staged := map[string]bool{}
	for _, code := range codes {
		staged[code] = true
	}
	var rows []RuleRollout
	for _, r := range saved {
		if !staged[r.Code] {
			rows = append(rows, r)
		}
	}
	for _, code := range codes {
		rows = append(rows, RuleRollout{Code: code, Maturity: MaturityWarn, Since: "v0.14"})
	}
	engineRollouts = rows
}

// stagedAtEnforceNew stages the codes at enforce-new for the test, as
// stagedAtWarn does at warn: the deferred set of enforce-new is tested on a
// rule the engine has promoted since.
func stagedAtEnforceNew(t *testing.T, codes ...string) {
	t.Helper()
	stagedAtWarn(t, codes...)
	staged := map[string]bool{}
	for _, code := range codes {
		staged[code] = true
	}
	for i := range engineRollouts {
		if staged[engineRollouts[i].Code] {
			engineRollouts[i].Maturity = MaturityEnforceNew
		}
	}
}

// Once lifecycle.poam_defers_pattern is enforced (v0.15), an entry names
// findings, never a rule (ADR-EMG-095): a code pattern or an entry without a
// path or ref defers no finding of a tier-keyed code, even one it would
// cover, and Bundle reports it as one lifecycle.poam_defers_pattern error at
// every tier; it is not also lifecycle.poam_defers_unused.
// Mutation: dropping the scoped check of deferMatcher.codeMatches defers the
// findings; dropping the unscoped report of poamDeferEntryDiagnostic leaves
// the entries unreported.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223, REQ-EMG-246
func TestUnscopedDefersNameNoFinding(t *testing.T) {
	withoutRollout(t, patternDefersCode)
	for _, entry := range unscopedEntries {
		for _, tier := range model.Tiers {
			assertUnscopedAtTier(t, tier, entry)
		}
	}
}

// assertUnscopedAtTier checks that the entry defers no finding at the tier and
// is one lifecycle.poam_defers_pattern error at the entry.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223, REQ-EMG-246
func assertUnscopedAtTier(t *testing.T, tier string, entry model.POAMDefer) {
	t.Helper()
	in := probe("code.unit_unlinked", "authoredArchitecture.functionalUnits[0]", SeverityWarning)
	b := unscopedBundle(tier, entry)
	if d := one(t, ApplyTierPolicyAt(b, []Diagnostic{in}, rolloutAsOf)); d.PoamRef != "" {
		t.Errorf("%s %+v deferred %+v", tier, entry, d)
	}
	all := ApplyTierPolicyAt(b, append(Bundle(b), UnusedDefers(b, []Diagnostic{in})...), rolloutAsOf)
	if got := codesOf(all, patternDefersCode); !isEntryDiagnostic(got, SeverityError) {
		t.Errorf("%s %+v: %s = %+v, want one error at the entry", tier, entry, patternDefersCode, got)
	}
	if got := codesOf(all, "lifecycle.poam_defers_unused"); len(got) != 0 {
		t.Errorf("%s %+v: also unused: %+v", tier, entry, got)
	}
}

// unscopedBundle is a model at the tier with one unit FU-A and an item whose
// one entry is entry.
func unscopedBundle(tier string, entry model.POAMDefer) model.Bundle {
	b := rolloutBundle(tier, "2027-01-31", entry)
	b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{{ID: "FU-A"}}
	return b
}

// isEntryDiagnostic reports whether diags is one diagnostic of the severity at
// the first entry of the first item.
func isEntryDiagnostic(diags []Diagnostic, severity Severity) bool {
	return len(diags) == 1 && diags[0].Severity == severity && diags[0].Path == "authoredArchitecture.poamItems[0].defers[0]"
}

// The break of the entries that name a rule is staged (ADR-EMG-095, amending
// ADR-EMG-033): while lifecycle.poam_defers_pattern is at warn (v0.13 and v0.14) such an
// entry defers what it deferred before, a tier-keyed finding whose code it
// covers, and is reported as a warning in rollout that says how to rewrite
// it; a project that raises the code gets the enforced behaviour at once.
// Mutation: honouring the entries whatever the maturity in
// honoursPatternDefers, or dropping the row from engineRollouts, fails this test.
// TRLC-LINKS: REQ-EMG-246
func TestPatternDefersAreStagedAtWarn(t *testing.T) {
	stagedAtWarn(t, patternDefersCode)
	for _, entry := range unscopedEntries {
		assertPatternStaged(t, entry)
	}
}

// assertPatternStaged checks one entry that names a rule at warn: it defers
// the covered finding, is one warning in rollout at the entry and, raised,
// defers nothing.
// TRLC-LINKS: REQ-EMG-246
func assertPatternStaged(t *testing.T, entry model.POAMDefer) {
	t.Helper()
	in := probe("code.unit_unlinked", "authoredArchitecture.functionalUnits[0]", SeverityWarning)
	b := unscopedBundle(model.TierProduct, entry)
	if d := one(t, ApplyTierPolicyAt(b, []Diagnostic{in}, rolloutAsOf)); !d.Deferred || d.PoamRef != "POAM-A" {
		t.Errorf("%+v at warn: %+v, want deferred by POAM-A", entry, d)
	}
	got := codesOf(ApplyTierPolicyAt(b, Bundle(b), rolloutAsOf), patternDefersCode)
	if !isEntryDiagnostic(got, SeverityWarning) || got[0].Maturity != "warn" || !strings.Contains(got[0].Message, "one entry per finding") {
		t.Errorf("%+v at warn: %+v, want one warning in rollout at the entry", entry, got)
	}
	b.Manifest.Lifecycle.Raise = []string{patternDefersCode}
	if d := one(t, ApplyTierPolicyAt(b, []Diagnostic{in}, rolloutAsOf)); d.PoamRef != "" {
		t.Errorf("%+v raised: %+v, want nothing deferred", entry, d)
	}
}

// incompleteAt returns the diagnostics of the case's code of a model at the
// tier whose item the case's edit changes, with the engine rollout table or
// without it.
func incompleteAt(tier string, c incompleteCase, rollouts []RuleRollout) []Diagnostic {
	saved := engineRollouts
	defer func() { engineRollouts = saved }()
	engineRollouts = rollouts
	b := rolloutBundle(tier, "2027-01-31", model.POAMDefer{Code: "requirement.orphan", Ref: "REQ-A"})
	c.edit(&b.Architecture.AuthoredArchitecture.POAMItems[0])
	return codesOf(ApplyTierPolicyAt(b, Bundle(b), rolloutAsOf), c.code)
}

// isRolledOutAt reports whether diags is one warning in rollout at the path.
func isRolledOutAt(diags []Diagnostic, path string) bool {
	if len(diags) != 1 {
		return false
	}
	d := diags[0]
	return d.Severity == SeverityWarning && d.Maturity == "warn" && d.Path == path
}

// incompleteCase is a field an item with defers needs, the code that reports
// its absence and the edit that clears it.
type incompleteCase struct {
	code, path string
	edit       func(*model.POAMItem)
}

var incompleteCases = []incompleteCase{
	{"lifecycle.poam_defers_undated", "authoredArchitecture.poamItems[0].dueDate", func(p *model.POAMItem) { p.DueDate = "" }},
	{"lifecycle.poam_defers_unreasoned", "authoredArchitecture.poamItems[0].reason", func(p *model.POAMItem) { p.Reason = " " }},
}

// assertIncompleteAtTier checks the incomplete item at the tier: a warning in
// rollout with the engine table, an error without it, and nothing for a
// complete item or a completed one.
func assertIncompleteAtTier(t *testing.T, tier string, c incompleteCase) {
	t.Helper()
	if got := incompleteAt(tier, c, engineRollouts); !isRolledOutAt(got, c.path) {
		t.Fatalf("%s %s: %+v, want one warning in rollout at %s", tier, c.code, got, c.path)
	}
	if got := incompleteAt(tier, c, nil); len(got) != 1 || got[0].Severity != SeverityError {
		t.Fatalf("%s %s enforced: %+v, want an error", tier, c.code, got)
	}
	complete := incompleteCase{c.code, c.path, func(*model.POAMItem) {}}
	if got := incompleteAt(tier, complete, engineRollouts); len(got) != 0 {
		t.Fatalf("%s %s of a complete item: %+v", tier, c.code, got)
	}
	completed := incompleteCase{c.code, c.path, func(p *model.POAMItem) { c.edit(p); p.Status = "completed" }}
	if got := incompleteAt(tier, completed, engineRollouts); len(got) != 0 {
		t.Fatalf("%s %s of a completed item, which defers nothing: %+v", tier, c.code, got)
	}
}

// assertIncompleteEnforced checks that the case's code is a non-deferrable
// gate code and, with the engine table of v0.15, an enforced error.
func assertIncompleteEnforced(t *testing.T, c incompleteCase) {
	t.Helper()
	if !IsNonDeferrable(c.code) || IsCoreCode(c.code) {
		t.Fatalf("%s must be a non-deferrable gate code", c.code)
	}
	got := incompleteAt(model.TierPoC, c, engineRollouts)
	if len(got) != 1 || got[0].Severity != SeverityError || got[0].Maturity != "" {
		t.Fatalf("%s with the engine table of v0.15: %+v, want an enforced error", c.code, got)
	}
}

// An open item with defers needs an expiry and a reason: without a dueDate it
// is lifecycle.poam_defers_undated (its defers never expire), without a
// reason lifecycle.poam_defers_unreasoned (nothing says why the findings are
// accepted). Both rules were new in v0.13, so they were in the engine rollout
// table at warn and ApplyTierPolicy made them warnings at every tier; enforced
// since v0.15, they are errors at every tier, and no POA&M item defers them.
// Mutation: dropping the undated or the reason check of poamIncompleteDiagnostics, or a row of engineRollouts, fails this test.
// TRLC-LINKS: REQ-EMG-224
func TestIncompleteDefersAreRolledOut(t *testing.T) {
	for _, c := range incompleteCases {
		assertIncompleteEnforced(t, c)
	}
	stagedAtWarn(t, "lifecycle.poam_defers_undated", "lifecycle.poam_defers_unreasoned")
	for _, c := range incompleteCases {
		for _, tier := range model.Tiers {
			assertIncompleteAtTier(t, tier, c)
		}
	}
}

// deferCoverCase is a defers entry of the base (outer), one of the head (inner)
// and whether every finding the inner entry can name, the outer names too.
type deferCoverCase struct {
	name         string
	outer, inner model.POAMDefer
	want         bool
}

// deferCoverCases compare defers entries of code.unit_unlinked.
var deferCoverCases = []deferCoverCase{
	{"same entry", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, true},
	{"file covers a line of it", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go:12"}, true},
	{"line does not cover its file", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go:12"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, false},
	{"other file", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/b.go"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, false},
	{"folder covers no file of it", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, false},
	{"folder without a slash covers no file of it", model.POAMDefer{Code: "code.unit_unlinked", Path: "internal"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go:12"}, false},
	{"other code", model.POAMDefer{Code: "code.unit_orphan", Path: "internal/a.go"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go"}, false},
	{"stable location covers the position", model.POAMDefer{Code: "code.unit_unlinked", Path: "requirements[REQ-B].status"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "requirements[1].status"}, true},
	{"position does not cover another item", model.POAMDefer{Code: "code.unit_unlinked", Path: "requirements[REQ-A].status"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "requirements[1].status"}, false},
	{"ref covers a path below it", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "authoredArchitecture.functionalUnits[FU-B].tags[0]"}, true},
	{"path does not cover the ref above it", model.POAMDefer{Code: "code.unit_unlinked", Path: "authoredArchitecture.functionalUnits[FU-B]"}, model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B"}, false},
	{"same ref", model.POAMDefer{Code: "code.unit_unlinked", Ref: " FU-B"}, model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B "}, true},
	{"ref covers a path and the ref", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-B"}, model.POAMDefer{Code: "code.unit_unlinked", Path: "internal/a.go", Ref: "FU-B"}, true},
	{"pattern is covered by the same pattern", model.POAMDefer{Code: "code.unit_*", Ref: "FU-A"}, model.POAMDefer{Code: "code.unit_*", Ref: "FU-A"}, true},
	{"pattern is not covered by an exact entry", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-A"}, model.POAMDefer{Code: "code.unit_*", Ref: "FU-A"}, false},
	{"entry without a location is not covered by another", model.POAMDefer{Code: "code.unit_unlinked", Ref: "FU-A"}, model.POAMDefer{Code: "code.unit_unlinked"}, false},
}

// A defers entry covers another when it names every finding the other can
// name, by the same matching that defers a finding (the exact code, the path
// as written or its stable location, a ref on the stable location): a file
// covers a line of it, a stable location the position it resolves, a ref the
// paths below it, and never the reverse; a folder covers no file of it (a
// path names a file or a stable location, never a folder prefix). An entry
// that names a rule (a code pattern, no location) is covered only by the same entry.
// Mutation: comparing the entries as written instead of with deferMatcher in
// DeferCovers, skipping the stable location of the inner path, or matching a
// path as a prefix in pathMatches, fails this test.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223
func TestDeferCoversNamesEveryFindingOfTheInnerEntry(t *testing.T) {
	b := rolloutBundle(model.TierProduct, "2027-01-31")
	b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{{ID: "FU-A"}, {ID: "FU-B", Tags: []string{"t"}}}
	covers := DeferCovers(b)
	for _, c := range deferCoverCases {
		if got := covers(c.outer, c.inner); got != c.want {
			t.Errorf("%s: covers(%+v, %+v) = %v, want %v", c.name, c.outer, c.inner, got, c.want)
		}
	}
}
