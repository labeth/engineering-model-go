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
// TRLC-LINKS: REQ-EMG-316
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
// TRLC-LINKS: REQ-EMG-316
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
// TRLC-LINKS: REQ-EMG-316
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

// Through Bundle the extension rules are in rollout at warn: a finding is a
// warning in v0.18, and lifecycle.raise makes it an error.
// Mutation: dropping the ExtensionDiagnostics line of appendPackageDiagnostics fails this test.
// TRLC-LINKS: REQ-EMG-316
func TestExtensionRulesWarnInRollout(t *testing.T) {
	b := libraryBundle(t)
	b.Extensions.Extensions[0].Records["VS-ACME-NONE"] = 1
	b.Extensions.Extensions = append(b.Extensions.Extensions, model.Extension{Namespace: "acme.display"})
	if got := strings.Join(bundleCodes(b), " "); got != "extension.namespace_duplicate=warning extension.target_unknown=warning" {
		t.Fatalf("codes = %q", got)
	}
	b.Manifest.Lifecycle.Raise = []string{codeExtensionTargetUnknown}
	if got := strings.Join(bundleCodes(b), " "); got != "extension.namespace_duplicate=warning extension.target_unknown=error" {
		t.Fatalf("raised codes = %q", got)
	}
}
