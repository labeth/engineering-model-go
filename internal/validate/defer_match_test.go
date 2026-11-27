// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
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

// An entry names findings, never a rule (ADR-EMG-095): a code pattern or an
// entry without a path or ref defers no finding of a tier-keyed code, even
// one it would cover, and Bundle reports it as lifecycle.poam_defers_unused
// at every tier, once (unusedDefers leaves it to Bundle).
// Mutation: dropping the scoped check of deferMatcher.matches defers the
// findings; dropping the unscoped report of poamDeferEntryDiagnostic leaves
// the entries unreported.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223
func TestUnscopedDefersNameNoFinding(t *testing.T) {
	for _, entry := range []model.POAMDefer{
		{Code: "code.*", Ref: "FU-A"},
		{Code: "code.unit_*", Path: "authoredArchitecture.functionalUnits[FU-A]"},
		{Code: "code.unit_unlinked"},
		{Code: "code.unit_unlinked", Path: " ", Ref: " "},
	} {
		for _, tier := range model.Tiers {
			assertUnscopedAtTier(t, tier, entry)
		}
	}
}

// assertUnscopedAtTier checks that the entry defers no finding at the tier and
// is one lifecycle.poam_defers_unused error at the entry.
// TRLC-LINKS: REQ-EMG-222, REQ-EMG-223
func assertUnscopedAtTier(t *testing.T, tier string, entry model.POAMDefer) {
	t.Helper()
	in := probe("code.unit_unlinked", "authoredArchitecture.functionalUnits[0]", SeverityWarning)
	b := rolloutBundle(tier, "2027-01-31", entry)
	b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{{ID: "FU-A"}}
	if d := one(t, ApplyTierPolicyAt(b, []Diagnostic{in}, rolloutAsOf)); d.PoamRef != "" {
		t.Errorf("%s %+v deferred %+v", tier, entry, d)
	}
	got := codesOf(append(Bundle(b), UnusedDefers(b, []Diagnostic{in})...), "lifecycle.poam_defers_unused")
	if len(got) != 1 || got[0].Severity != SeverityError || got[0].Path != "authoredArchitecture.poamItems[0].defers[0]" {
		t.Errorf("%s %+v: unused = %+v, want one error at the entry", tier, entry, got)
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

// An open item with defers needs an expiry and a reason: without a dueDate it
// is lifecycle.poam_defers_undated (its defers never expire), without a
// reason lifecycle.poam_defers_unreasoned (nothing says why the findings are
// accepted). Both rules are new, so they are in the engine rollout table at
// warn and ApplyTierPolicy makes them warnings at every tier; enforced, they
// are errors at every tier, and no POA&M item defers them.
// Mutation: dropping the undated or the reason check of poamIncompleteDiagnostics, or a row of engineRollouts, fails this test.
// TRLC-LINKS: REQ-EMG-224
func TestIncompleteDefersAreRolledOut(t *testing.T) {
	for _, c := range incompleteCases {
		if !IsNonDeferrable(c.code) || IsCoreCode(c.code) {
			t.Fatalf("%s must be a non-deferrable gate code", c.code)
		}
		for _, tier := range model.Tiers {
			assertIncompleteAtTier(t, tier, c)
		}
	}
}
