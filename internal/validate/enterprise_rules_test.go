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
// TRLC-LINKS: REQ-EMG-302, REQ-EMG-304, REQ-EMG-305, REQ-EMG-309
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
	{"application support without fit", codeFitMissing, func(b *model.Bundle) { b.Enterprise.Applications[0].Supports[0].Fit = "" }},
	{"owner that names no record", "strategy.reference_unknown", func(b *model.Bundle) { b.Governance.Policies[0].Owner = "ROLE-ACME-NOBODY" }},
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
// TRLC-LINKS: REQ-EMG-302, REQ-EMG-304, REQ-EMG-305, REQ-EMG-309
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

// The owner, fit and supersede rules are tier keyed and in rollout at warn:
// at prototype every finding is a warning, and lifecycle.raise makes it an
// error before the release that promotes it; the owner rule names the
// capability whose parents have no owner and the remedy.
// Mutation: dropping the ownership.owner_missing row of engineRollouts fails this test.
// TRLC-LINKS: REQ-EMG-304, REQ-EMG-305, REQ-EMG-309
func TestEnterpriseRulesWarnInRollout(t *testing.T) {
	b := libraryBundle(t)
	b.Enterprise.BusinessCapabilities[2].Parent = ""
	b.Enterprise.Applications[0].Supports[0].Fit = ""
	b.Decisions.Decisions[1].SupersededBy = ""
	for _, d := range ApplyTierPolicy(b, Bundle(b)) {
		if d.Severity != SeverityWarning {
			t.Errorf("%s is %s at prototype in rollout, want warning", d.Code, d.Severity)
		}
		if d.Code == codeOwnerMissing && (!strings.Contains(d.Message, "BCAP-ACME-RELEASE-MANAGEMENT has no parent with an owner") || d.Remedy == "") {
			t.Errorf("owner finding = %+v", d)
		}
	}
	b.Manifest.Lifecycle.Raise = []string{codeOwnerMissing, codeFitMissing, codeSupersededByMissing}
	if got := strings.Join(bundleCodes(b), " "); got != "capability.fit_missing=error decision.superseded_by_missing=error ownership.owner_missing=error" {
		t.Fatalf("raised codes = %q", got)
	}
	for _, code := range []string{codeOwnerMissing, codeOwnerUnresolved, codeFitMissing, codeSupersededByMissing, codeSupersedeUnlinked} {
		if r, ok := rolloutIndex(nil)[code]; !ok || r.Maturity != MaturityWarn || r.Since != "v0.18" {
			t.Errorf("%s rollout = %+v, want warn since v0.18", code, r)
		}
	}
}

// A trace link to a business capability, local or of a dependency, says a
// fit; a link to any other kind needs none.
// Mutation: making namesBusinessCapability ignore alias:: fails this test.
// TRLC-LINKS: REQ-EMG-305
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
// TRLC-LINKS: REQ-EMG-306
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
// TRLC-LINKS: REQ-EMG-302
func TestRecordFieldsOfSystemModelsAreChecked(t *testing.T) {
	var b model.Bundle
	b.Architecture.AuthoredArchitecture.DataObjects = []model.DataObject{{ID: "DO-A", Domain: "DD-NONE"}}
	diags := StrategyDiagnostics(b)
	if len(diags) != 1 || diags[0].Code != "strategy.reference_unknown" || diags[0].Path != "authoredArchitecture.dataObjects[0].domain" {
		t.Fatalf("diagnostics = %+v", diags)
	}
}
