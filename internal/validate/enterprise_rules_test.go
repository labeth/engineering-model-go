// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// libraryBundle loads the fictional enterprise architecture library of the
// acme enterprise example: every owner named, every fit said, no finding.
func libraryBundle(t *testing.T) model.Bundle {
	t.Helper()
	b, err := model.LoadBundle(filepath.Join("..", "..", "examples", "acme-enterprise", "repos", "library", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// bundleCodes runs validate.Bundle with the tier policy and returns the
// sorted code=severity pairs.
func bundleCodes(b model.Bundle) []string {
	var out []string
	for _, d := range ApplyTierPolicy(b, Bundle(b)) {
		out = append(out, d.Code+"="+string(d.Severity))
	}
	sort.Strings(out)
	return out
}

// The library has no finding at all: its references resolve, its owners
// are named or inherited, its fits are said and its superseded decision
// names its successor.
// TRLC-LINKS: REQ-EMG-345, REQ-EMG-347, REQ-EMG-348, REQ-EMG-352
func TestEnterpriseLibraryIsClean(t *testing.T) {
	if got := bundleCodes(libraryBundle(t)); len(got) != 0 {
		t.Fatalf("diagnostics = %v, want none", got)
	}
}

// enterpriseRuleCases are the rules of the enterprise and governance
// records and of the decisions, each a mutation of the library and the
// code it adds.
var enterpriseRuleCases = []struct {
	name   string
	code   string
	mutate func(b *model.Bundle)
}{
	{"level 1 capability without owner", codeOwnerMissing, func(b *model.Bundle) { b.Enterprise.BusinessCapabilities[0].Owner = "" }},
	{"level 3 capability without parent or owner", codeOwnerMissing, func(b *model.Bundle) { b.Enterprise.BusinessCapabilities[2].Parent = "" }},
	{"value stream without owner", codeOwnerMissing, func(b *model.Bundle) { b.Enterprise.ValueStreams[0].Owner = "" }},
	{"guardrail without owner", codeOwnerMissing, func(b *model.Bundle) { b.Governance.Guardrails[0].Owner = "" }},
	{"standard of the organisation without owner", codeOwnerMissing, func(b *model.Bundle) { b.Process.Process.Standards[0].Owner = "" }},
	{"owner written as text", codeOwnerUnresolved, func(b *model.Bundle) { b.Governance.Obligations[0].Owner = "Head of Quality" }},
	{"owner that names no record", "strategy.reference_unknown", func(b *model.Bundle) { b.Governance.Policies[0].Owner = "ORG-ACME-NOBODY" }},
	{"step that uses a guardrail as capability", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Process.Process.Flows = []model.ProcessFlow{{ID: "PROC-A", Title: "A", Version: "0.1.0", Owner: "roles::ROLE-ACME-CTO",
			Steps: []model.ProcessStep{{ID: "S", Title: "S", Kind: "action", Uses: []string{"GR-ACME-REVIEWED-CHANGE"}}}}}
	}},
	{"goal that depends on an unknown capability", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Strategy.Goals = []model.Goal{{RecordCore: model.RecordCore{ID: "GOAL-A", Statement: "Grow."}, DependsOn: []string{"BCAP-ACME-NONE"}}}
	}},
	{"initiative without owner", codeInitiativeOwnerMissing, func(b *model.Bundle) {
		b.Roadmap.Initiatives = []model.Initiative{{RecordCore: model.RecordCore{ID: "INI-A", Title: "Ship the release flow."}, Outcome: "Released."}}
	}},
	{"standard without edition", codeStandardEditionMissing, func(b *model.Bundle) { b.Process.Process.Standards[0].Edition = "" }},
	{"draft decision", codeDecisionDraft, func(b *model.Bundle) { b.Decisions.Decisions[2].Status = "draft" }},
	{"owner of a kind that owns nothing", "strategy.reference_unknown", func(b *model.Bundle) { b.Governance.Policies[0].Owner = "BCAP-ACME-SOFTWARE-DELIVERY" }},
	{"stage the stream does not define", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Governance.Obligations[0].Bindings[0].Stage = "VS-ACME-DELIVER-CHANGE/SHIP"
	}},
	{"policy clause the policy does not define", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Governance.Guardrails[0].Implements = []string{"POL-ACME-CHANGE/9"}
	}},
	{"parent of another prefix", "strategy.reference_unknown", func(b *model.Bundle) { b.Enterprise.BusinessCapabilities[2].Parent = "VS-ACME-DELIVER-CHANGE" }},
	{"decision level that is no record", "strategy.reference_unknown", func(b *model.Bundle) { b.Decisions.Decisions[1].Authority.Level = "DRL-ACME-BOARD" }},
	{"guardrail enforced by an unknown step", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Governance.Guardrails[0].EnforcedBy = []string{"PROC-ACME-NONE/REVIEW"}
	}},
	{"stage that refines a stage the stream does not define", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Enterprise.ValueStreams[1].Stages[0].Refines = []string{"VS-ACME-DELIVER-CHANGE/SHIP"}
	}},
	{"stage that refines a capability", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Enterprise.ValueStreams[1].Stages[0].Refines = []string{"BCAP-ACME-RELEASE-MANAGEMENT"}
	}},
	{"stage that refines a stage of an undeclared alias", "strategy.dependency_undeclared", func(b *model.Bundle) {
		b.Enterprise.ValueStreams[1].Stages[0].Refines = []string{"other::VS-X/STAGE"}
	}},
	{"data created by an unknown capability", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Enterprise.DataDomains[0].CreatedBy = []string{"BCAP-ACME-NONE"}
	}},
	{"data used by a guardrail", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Enterprise.DataDomains[0].UsedBy = []string{"GR-ACME-REVIEWED-CHANGE"}
	}},
	{"duplicate stage", "strategy.duplicate_id", func(b *model.Bundle) {
		b.Enterprise.ValueStreams[0].Stages[0].ID = b.Enterprise.ValueStreams[0].Stages[1].ID
	}},
	{"undeclared alias", "strategy.dependency_undeclared", func(b *model.Bundle) { b.Governance.Obligations[0].Catalog = "iso::STD-ISO9001" }},
	{"superseded decision without successor", codeSupersededByMissing, func(b *model.Bundle) { b.Decisions.Decisions[1].SupersededBy = "" }},
	{"successor that does not name it back", codeSupersedeUnlinked, func(b *model.Bundle) { b.Decisions.Decisions[2].Supersedes = nil }},
	{"successor that is no decision", codeSupersedeUnlinked, func(b *model.Bundle) { b.Decisions.Decisions[1].SupersededBy = "DEC-ACME-NONE" }},
}

// Each rule reports its mutation of the library, and only that code; a
// business capability below level 2 inherits the owner of its parent, so the
// release management capability without owner is no finding.
// Mutation: returning "" from inheritanceGap for a chain without owner fails this test.
// TRLC-LINKS: REQ-EMG-345, REQ-EMG-347, REQ-EMG-348, REQ-EMG-352, REQ-EMG-356
func TestEnterpriseRulesReportTheirMutation(t *testing.T) {
	for _, tc := range enterpriseRuleCases {
		t.Run(tc.name, func(t *testing.T) {
			b := libraryBundle(t)
			tc.mutate(&b)
			got := strings.Join(bundleCodes(b), " ")
			if !strings.HasPrefix(got, tc.code+"=") || strings.Contains(got, " ") {
				t.Fatalf("codes = %q, want only %s", got, tc.code)
			}
		})
	}
}

// Each case of an enforced rule, the 14 promoted in v0.22 among them, is
// reported at mvp with no maturity, so no row of the rollout table stages it:
// ownership.owner_unresolved, decision.supersede_unlinked and
// strategy.initiative_owner_missing are held here and not only by the table.
// Mutation: putting the ownership.owner_unresolved,
// decision.supersede_unlinked or strategy.initiative_owner_missing row back
// in engineRollouts, at warn or at enforce-new, fails this test.
// TRLC-LINKS: REQ-EMG-347, REQ-EMG-352, REQ-EMG-354
func TestEnforcedEnterpriseRulesCarryNoMaturity(t *testing.T) {
	enforced := enforcedCodes(t)
	for _, tc := range enterpriseRuleCases {
		if !enforced[tc.code] {
			continue
		}
		b := libraryBundle(t)
		tc.mutate(&b)
		b.Manifest.Lifecycle.Tier = model.TierMVP
		assertFoundWithoutMaturity(t, tc.name, codesOf(ApplyTierPolicy(b, Bundle(b)), tc.code))
	}
}

// assertFoundWithoutMaturity requires a finding, with no maturity.
func assertFoundWithoutMaturity(t *testing.T, name string, found []Diagnostic) {
	t.Helper()
	if len(found) == 0 || found[0].Maturity != "" {
		t.Errorf("%s at mvp: %+v, want a finding with no maturity", name, found)
	}
}

// The owner, fit and supersede rules are tier keyed and enforced since v0.22
// (warnings in v0.20, at enforce-new in v0.21): at prototype every finding is
// a warning by its tier row with no maturity, and lifecycle.raise makes it an
// error; at mvp the owner and fit rules (WWEEE) are errors and the supersede
// rule (WWWEE) a warning, and a defers entry of an open POA&M item of the
// tier defers an owner finding to a warning, as for every tier-keyed code.
// The owner rule names the capability whose parents have no owner and the
// remedy.
// Mutation: putting the ownership.owner_missing row back in engineRollouts,
// at warn (a warning at mvp) or at enforce-new (a finding with maturity),
// fails this test.
// TRLC-LINKS: REQ-EMG-347, REQ-EMG-348, REQ-EMG-352
func TestEnterpriseRulesAreEnforced(t *testing.T) {
	b := enterpriseFindingsBundle(t)
	for _, d := range ApplyTierPolicy(b, Bundle(b)) {
		assertEnforcedFinding(t, d)
	}
	b.Manifest.Lifecycle.Raise = []string{codeOwnerMissing, codeFitMissing, codeSupersededByMissing}
	if got := strings.Join(bundleCodes(b), " "); got != "capability.fit_missing=error decision.superseded_by_missing=error ownership.owner_missing=error strategy.link_claimed_only=warning" {
		t.Fatalf("raised codes = %q", got)
	}
	b = enterpriseFindingsBundle(t)
	b.Manifest.Lifecycle.Tier = model.TierMVP
	if got := codesWithout(b, "lifecycle.tier_decision_mismatch"); got != "capability.fit_missing=error decision.superseded_by_missing=warning ownership.owner_missing=error strategy.link_claimed_only=warning" {
		t.Fatalf("codes at mvp = %q", got)
	}
	assertDeferredByPath(t, b, codeOwnerMissing)
	assertEnforced(t, codeOwnerMissing, codeOwnerUnresolved, codeFitMissing, codeSupersededByMissing, codeSupersedeUnlinked)
}

// enterpriseFindingsBundle is the library with a business capability whose
// parents have no owner, a link to a business capability without fit and a
// superseded decision without its successor.
func enterpriseFindingsBundle(t *testing.T) model.Bundle {
	t.Helper()
	b := libraryBundle(t)
	b.Enterprise.BusinessCapabilities[2].Parent = ""
	b.TraceLinks.TraceLinks = []model.TraceLink{{ID: "LNK-A", Type: "supports", From: "APP-ACME-CI", To: "BCAP-ACME-SOFTWARE-DELIVERY", Status: "claimed"}}
	b.Decisions.Decisions[1].SupersededBy = ""
	return b
}

// codesWithout is bundleCodes without the findings of one code.
func codesWithout(b model.Bundle, skip string) string {
	var out []string
	for _, c := range bundleCodes(b) {
		if !strings.HasPrefix(c, skip+"=") {
			out = append(out, c)
		}
	}
	return strings.Join(out, " ")
}

// assertEnforcedFinding requires a warning at prototype with no maturity,
// and for the owner rule the message that names the capability whose parents
// have no owner and a remedy.
func assertEnforcedFinding(t *testing.T, d Diagnostic) {
	t.Helper()
	if d.Severity != SeverityWarning {
		t.Errorf("%s is %s at prototype, want warning", d.Code, d.Severity)
	}
	if d.Maturity != "" {
		t.Errorf("%s has maturity %q, want none (enforced)", d.Code, d.Maturity)
	}
	if d.Code == codeOwnerMissing && (!strings.Contains(d.Message, "BCAP-ACME-RELEASE-MANAGEMENT has no parent with an owner") || d.Remedy == "") {
		t.Errorf("owner finding = %+v", d)
	}
}

// assertEnforced requires each code to be enforced: no row of the rollout
// table, and listed in testdata/enforced-codes.txt.
func assertEnforced(t *testing.T, codes ...string) {
	t.Helper()
	enforced := enforcedCodes(t)
	for _, code := range codes {
		if r, ok := rolloutIndex(nil)[code]; ok || !enforced[code] {
			t.Errorf("%s rollout = %+v, listed enforced %v, want enforced (no row, listed)", code, r, enforced[code])
		}
	}
}

// A trace link to a business capability, local or of a dependency, says a
// fit; a link to any other kind needs none.
// Mutation: making namesBusinessCapability ignore alias:: fails this test.
// TRLC-LINKS: REQ-EMG-348
func TestFitMissingOnLinksToBusinessCapabilities(t *testing.T) {
	var b model.Bundle
	b.TraceLinks.TraceLinks = []model.TraceLink{
		{ID: "LNK-1", Type: "supports", From: "CAP-A", To: "lib::BCAP-X"},
		{ID: "LNK-2", Type: "supports", From: "CAP-A", To: "lib::BCAP-Y", Fit: "partial"},
		{ID: "LNK-3", Type: "implements", From: "FU-A", To: "lib::APP-X"},
	}
	diags := EnterpriseDiagnostics(b)
	if len(diags) != 1 || diags[0].Code != codeFitMissing || diags[0].Path != "traceLinks.traceLinks[0]" {
		t.Fatalf("diagnostics = %+v, want one fit finding on LNK-1", diags)
	}
}

// In the composed pass a part of a dependency's record (alias::VS-X/STAGE)
// is visible when the record is published, and unpublished when it is not;
// a part the dependency does not define is unknown.
// Mutation: checking the visibility of the part ID instead of its record fails this test.
// TRLC-LINKS: REQ-EMG-349
func TestPartReferencesResolveAgainstImports(t *testing.T) {
	var b model.Bundle
	b.Manifest.Dependencies = []model.ManifestDependency{{Alias: "lib", Version: "v0.1.0"}}
	b.Governance.Obligations = []model.Obligation{{RecordCore: model.RecordCore{ID: "OBL-A"},
		Bindings: []model.ObligationBinding{{Stage: "lib::VS-X/STAGE"}}}}
	defined := map[string]bool{"VS-X": true, "VS-X/STAGE": true}
	for name, tc := range map[string]struct {
		published map[string]bool
		stage     string
		want      string
	}{
		"published record": {map[string]bool{"VS-X": true}, "lib::VS-X/STAGE", ""},
		"unpublished":      {map[string]bool{}, "lib::VS-X/STAGE", "strategy.reference_unpublished"},
		"unknown part":     {map[string]bool{"VS-X": true}, "lib::VS-X/NONE", "strategy.reference_unknown"},
	} {
		b.Governance.Obligations[0].Bindings[0].Stage = tc.stage
		imports := map[string]StrategyImport{"lib": {Known: func(id string) bool { return defined[id] }, Visible: func(id string) bool { return tc.published[id] }}}
		var got []string
		for _, d := range StrategyImportDiagnostics(b, imports) {
			got = append(got, d.Code)
		}
		if strings.Join(got, ",") != tc.want {
			t.Errorf("%s: codes %v, want %q", name, got, tc.want)
		}
	}
}

// A system model without record documents is asked about the fields that
// name a record: a data object whose domain names no data domain is
// strategy.reference_unknown.
// Mutation: gating StrategyDiagnostics on HasRecordDocuments alone fails this test.
// TRLC-LINKS: REQ-EMG-345
func TestRecordFieldsOfSystemModelsAreChecked(t *testing.T) {
	var b model.Bundle
	b.Architecture.AuthoredArchitecture.DataObjects = []model.DataObject{{ID: "DO-A", Domain: "DD-NONE"}}
	diags := StrategyDiagnostics(b)
	if len(diags) != 1 || diags[0].Code != "strategy.reference_unknown" || diags[0].Path != "authoredArchitecture.dataObjects[0].domain" {
		t.Fatalf("diagnostics = %+v", diags)
	}
}

// The accountability fields the schema no longer requires are rules keyed by
// the tier: at prototype a draft decision without text, a flow without
// version or owner, a decision step without a Decide role and a standard
// without edition are warnings, so a converted module loads and checks; at
// mvp they are errors, as the schema errors and core errors they replace
// were, with no maturity (enforced since v0.22; a warning in v0.20 and at
// enforce-new in v0.21), and a defers entry of an open POA&M item of the
// tier defers one to a warning, as for every tier-keyed code. A decision of
// another status without its text stays a core error.
// Mutation: making decision.draft_incomplete a core code, or putting the row
// of an accountability rule the bundle triggers back in engineRollouts (at
// warn a warning at mvp, at enforce-new a finding with maturity), fails this
// test.
// TRLC-LINKS: REQ-EMG-354
func TestAccountabilityRulesFollowTheTier(t *testing.T) {
	b := accountabilityBundle(t)
	want := "decision.draft decision.draft_incomplete process.decider_missing process.flow_owner_missing process.flow_version_missing process.standard_edition_missing"
	for tier, severity := range map[string]Severity{model.TierPrototype: SeverityWarning, model.TierMVP: SeverityError} {
		b.Manifest.Lifecycle.Tier = tier
		if got := accountabilityCodes(t, b, severity); got != want {
			t.Errorf("codes at %s = %q, want %q", tier, got, want)
		}
	}
	b.Manifest.Lifecycle.Tier = model.TierMVP
	assertDeferredByPath(t, b, "process.flow_version_missing")
	assertEnforced(t, "decision.draft", "decision.draft_incomplete", "process.flow_owner_missing", "process.flow_version_missing", "process.standard_edition_missing", "strategy.initiative_owner_missing")
	b = accountabilityBundle(t)
	b.Manifest.Lifecycle.Tier = model.TierPrototype
	b.Decisions.Decisions[2].Status = "accepted"
	if got := strings.Join(bundleCodes(b), " "); !strings.Contains(got, "model.missing_decision_date=error") || strings.Contains(got, "decision.draft") {
		t.Fatalf("an accepted decision without date: %q", got)
	}
}

// assertDeferredByPath requires one finding of the code with a path, and
// that a defers entry of an open POA&M item of the tier that names the path
// defers it to a warning.
func assertDeferredByPath(t *testing.T, b model.Bundle, code string) {
	t.Helper()
	found := codesOf(ApplyTierPolicy(b, Bundle(b)), code)
	if len(found) != 1 || found[0].Path == "" {
		t.Fatalf("%s at %s = %+v, want one finding with a path", code, b.Manifest.Lifecycle.Tier, found)
	}
	deferWith(&b, code, found[0].Path)
	if deferred := codesOf(ApplyTierPolicy(b, Bundle(b)), code); !deferredBy(deferred, "POAM-A") {
		t.Errorf("deferred %s at %s: %+v, want a warning deferred by POAM-A", code, b.Manifest.Lifecycle.Tier, deferred)
	}
}

// accountabilityBundle is the library with a draft decision without its
// text, a standard without edition and a flow without version and owner
// whose decision step names no Decide role.
func accountabilityBundle(t *testing.T) model.Bundle {
	t.Helper()
	b := libraryBundle(t)
	d := &b.Decisions.Decisions[2]
	d.Status, d.Date, d.Decision, d.Consequences = "draft", "", "", nil
	b.Process.Process.Standards[0].Edition = ""
	b.Process.Process.Flows = []model.ProcessFlow{{ID: "PROC-A", Title: "A",
		Steps: []model.ProcessStep{{ID: "D", Title: "Decide the release", Kind: model.StepKindDecision}}}}
	return b
}

// accountabilityCodes returns the sorted codes of the bundle, the tier
// decision aside, and checks each has the severity of its row at the tier
// and no maturity (enforced).
func accountabilityCodes(t *testing.T, b model.Bundle, severity Severity) string {
	t.Helper()
	var codes []string
	for _, d := range ApplyTierPolicy(b, Bundle(b)) {
		if d.Code == "lifecycle.tier_decision_mismatch" {
			continue
		}
		codes = append(codes, d.Code)
		if d.Severity != severity {
			t.Errorf("%s at %s is %s, want %s", d.Code, b.Manifest.Lifecycle.Tier, d.Severity, severity)
		}
		if d.Maturity != "" {
			t.Errorf("%s has maturity %q, want none (enforced)", d.Code, d.Maturity)
		}
	}
	sort.Strings(codes)
	return strings.Join(codes, " ")
}

// A stage that refines a stage of another stream of the module, or of a
// declared dependency, and a data domain created and used by a business or
// system capability, local or of a declared dependency, are no finding in
// the local pass; the dependency's own records are judged in the composed
// pass.
// Mutation: giving refines the want BCAP- in valueStream fails this test.
// TRLC-LINKS: REQ-EMG-356
func TestEnterpriseFieldReferencesResolve(t *testing.T) {
	b := libraryBundle(t)
	b.Enterprise.ValueStreams[1].Stages[0].Refines = []string{"VS-ACME-DELIVER-CHANGE/PLAN", "roles::VS-X/STAGE"}
	b.Enterprise.DataDomains[0].CreatedBy = []string{"BCAP-ACME-PRODUCT-DEVELOPMENT", "roles::CAP-X"}
	b.Enterprise.DataDomains[0].UsedBy = []string{"roles::BCAP-X"}
	if got := bundleCodes(b); len(got) != 0 {
		t.Fatalf("diagnostics = %v, want none", got)
	}
}
