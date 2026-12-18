// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// extensionCodes runs the extension rules and returns code@path of each
// finding.
func extensionCodes(b model.Bundle) []string {
	var out []string
	for _, d := range ExtensionDiagnostics(b) {
		out = append(out, d.Code+"@"+d.Path)
	}
	return out
}

// The records of the library's extension name a value stream, a stage, a
// data domain and an obligation of the library: no finding. Records keyed by
// a business capability, a policy clause, a decision and an org unit are no
// finding either, and a bundle without an extension document has none.
// TRLC-LINKS: REQ-EMG-359
func TestExtensionTargetsOfTheModuleAreKnown(t *testing.T) {
	b := libraryBundle(t)
	if got := extensionCodes(b); len(got) != 0 {
		t.Fatalf("library extension findings = %v", got)
	}
	for _, id := range []string{"BCAP-ACME-RELEASE-MANAGEMENT", "POL-ACME-CHANGE/1", "DEC-ACME-CAPABILITY-IDS", "ORG-ACME", "STD-ACME-ENGINEERING"} {
		b.Extensions.Extensions[0].Records[id] = map[string]any{"colour": "red"}
	}
	if got := extensionCodes(b); len(got) != 0 {
		t.Fatalf("findings for entities of the module = %v", got)
	}
	if got := ExtensionDiagnostics(model.Bundle{}); got != nil {
		t.Fatalf("bundle without extensions: %v", got)
	}
}

// A records key that names no entity of the module, or a stage the stream
// does not define, or an entity of a dependency (alias::), is
// extension.target_unknown at the key, with its remedy; the value is never
// read.
// Mutation: dropping the unknownTargets call of ExtensionDiagnostics fails this test.
// TRLC-LINKS: REQ-EMG-359
func TestExtensionTargetUnknown(t *testing.T) {
	b := libraryBundle(t)
	records := b.Extensions.Extensions[0].Records
	records["VS-ACME-NONE"] = 1
	records["VS-ACME-DELIVER-CHANGE/SHIP"] = map[string]any{"colour": "red"}
	records["roles::ROLE-ACME-CTO"] = nil
	got := strings.Join(extensionCodes(b), " ")
	want := "extension.target_unknown@extensions.extensions[0].records.VS-ACME-DELIVER-CHANGE/SHIP " +
		"extension.target_unknown@extensions.extensions[0].records.VS-ACME-NONE " +
		"extension.target_unknown@extensions.extensions[0].records.roles::ROLE-ACME-CTO"
	if got != want {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	if d := ExtensionDiagnostics(b)[0]; d.Remedy == "" || d.Severity != SeverityError {
		t.Fatalf("finding %+v has no remedy or is no error", d)
	}
}

// A namespace given by two extensions is extension.namespace_duplicate at
// the second, naming the first; two namespaces are no finding.
// Mutation: dropping the namespace_duplicate report of ExtensionDiagnostics fails this test.
// TRLC-LINKS: REQ-EMG-359
func TestExtensionNamespaceDuplicate(t *testing.T) {
	b := libraryBundle(t)
	b.Extensions.Extensions = append(b.Extensions.Extensions, model.Extension{Namespace: "tool.layout"})
	if got := extensionCodes(b); len(got) != 0 {
		t.Fatalf("two namespaces: %v", got)
	}
	b.Extensions.Extensions = append(b.Extensions.Extensions, model.Extension{Namespace: "acme.display"})
	diags := ExtensionDiagnostics(b)
	if got := strings.Join(extensionCodes(b), " "); got != "extension.namespace_duplicate@extensions.extensions[2].namespace" {
		t.Fatalf("findings = %q", got)
	}
	if !strings.Contains(diags[0].Message, "extensions.extensions[0]") {
		t.Fatalf("message %q does not name the first", diags[0].Message)
	}
}

// Through Bundle the extension rules are at enforce-new since v0.21
// (warnings in v0.20): a finding is an error at every tier with maturity
// enforce-new, and a located defers entry of an open POA&M item of the
// project tier defers it to a warning.
// Mutation: dropping the ExtensionDiagnostics line of appendPackageDiagnostics,
// or keeping a rule at warn, fails this test.
// TRLC-LINKS: REQ-EMG-359
func TestExtensionRulesAreEnforcedForNewFindings(t *testing.T) {
	b := libraryBundle(t)
	b.Extensions.Extensions[0].Records["VS-ACME-NONE"] = 1
	b.Extensions.Extensions = append(b.Extensions.Extensions, model.Extension{Namespace: "acme.display"})
	if got := strings.Join(bundleCodes(b), " "); got != "extension.namespace_duplicate=error extension.target_unknown=error" {
		t.Fatalf("codes = %q", got)
	}
	target := codesOf(ApplyTierPolicy(b, Bundle(b)), codeExtensionTargetUnknown)
	if len(target) != 1 || target[0].Maturity != string(MaturityEnforceNew) || target[0].Location == "" {
		t.Fatalf("target finding = %+v, want one at enforce-new with a location", target)
	}
	deferWith(&b, codeExtensionTargetUnknown, target[0].Location)
	if deferred := codesOf(ApplyTierPolicy(b, Bundle(b)), codeExtensionTargetUnknown); !deferredBy(deferred, "POAM-A") {
		t.Errorf("deferred target finding: %+v, want a warning deferred by POAM-A", deferred)
	}
	assertEnforceNewSince(t, "v0.21", codeExtensionTargetUnknown, codeExtensionNamespaceDuplicate)
}

// deferWith gives the bundle one open POA&M item of its tier, due in 2999,
// that defers the finding of the code at the location.
func deferWith(b *model.Bundle, code, location string) {
	b.Architecture.AuthoredArchitecture.Risks = []model.Risk{{ID: "RISK-A", Title: "existing findings"}}
	b.Architecture.AuthoredArchitecture.POAMItems = []model.POAMItem{{ID: "POAM-A", RiskRef: "RISK-A",
		Milestone: "tier:" + b.Manifest.Lifecycle.Tier, DueDate: "2999-01-01", Status: "planned", Reason: "existing findings",
		Defers: []model.POAMDefer{{Code: code, Path: location}}}}
}
