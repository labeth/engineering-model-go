// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"path/filepath"
	"slices"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// acmeLibrary is the enterprise architecture library of the acme enterprise
// example.
var acmeLibrary = filepath.Join("examples", "acme-enterprise", "repos", "library", "engmod.yml")

// An external caller reads the enterprise and governance records and the
// decision authority through the root aliases, and runs the owner and fit
// checks on them: the library has no finding, and one without the owner of
// its value stream has ownership.owner_missing with its remedy.
// Mutation: making EnterpriseDiagnostics return nil fails this test.
// TRLC-LINKS: REQ-EMG-308
func TestEnterpriseAPIReadsRecordsAndChecksOwners(t *testing.T) {
	b := loadAcmeLibrary(t)
	assertAcmeRecords(t, b)
	if diags := engmodel.EnterpriseDiagnostics(b); len(diags) != 0 {
		t.Fatalf("library diagnostics %+v", diags)
	}
	b.Enterprise.ValueStreams[0].Owner = ""
	assertOwnerFinding(t, engmodel.EnterpriseDiagnostics(b))
	if engmodel.EnterpriseRemedy("strategy.reference_unknown") != "" {
		t.Fatal("EnterpriseRemedy answers a code that is not an enterprise rule")
	}
}

// loadAcmeLibrary loads the library through the facade and checks its kind.
func loadAcmeLibrary(t *testing.T) engmodel.Bundle {
	t.Helper()
	b, err := engmodel.LoadBundle(acmeLibrary)
	if err != nil {
		t.Fatal(err)
	}
	if b.Manifest.Module.Kind != engmodel.ModuleKindLibrary || !engmodel.HasRecordDocuments(b) || !slices.Contains(engmodel.OwnerPrefixes(), "ORG-") {
		t.Fatalf("kind %q, record documents %v, owner prefixes %v", b.Manifest.Module.Kind, engmodel.HasRecordDocuments(b), engmodel.OwnerPrefixes())
	}
	return b
}

// assertAcmeRecords reads a capability's source reference, a value stream, a
// guardrail and a decision authority through the aliases.
func assertAcmeRecords(t *testing.T, b engmodel.Bundle) {
	t.Helper()
	var capability engmodel.BusinessCapability = b.Enterprise.BusinessCapabilities[1]
	if ext := capability.ExtRef; ext == nil || ext.Key() != "acme-ea:capability:product-development/software-delivery" {
		t.Errorf("extRef %+v", ext)
	}
	var stream engmodel.ValueStream = b.Enterprise.ValueStreams[0]
	var guardrail engmodel.Guardrail = b.Governance.Guardrails[0]
	if len(stream.Stages) != 2 || guardrail.Implements[0] != "POL-ACME-CHANGE/1" {
		t.Errorf("stream %+v, guardrail %+v", stream, guardrail)
	}
	if authority := b.Decisions.Decisions[2].Authority; authority == nil || authority.Level == "" {
		t.Errorf("authority %+v", authority)
	}
}

// assertOwnerFinding requires exactly one ownership.owner_missing with the
// remedy EnterpriseRemedy gives.
func assertOwnerFinding(t *testing.T, diags []engmodel.Diagnostic) {
	t.Helper()
	if len(diags) != 1 || diags[0].Code != "ownership.owner_missing" {
		t.Fatalf("diagnostics %+v", diags)
	}
	if diags[0].Remedy == "" || engmodel.EnterpriseRemedy(diags[0].Code) != diags[0].Remedy {
		t.Fatalf("remedy %q", diags[0].Remedy)
	}
}
