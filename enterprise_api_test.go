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
	b, err := engmodel.LoadBundle(acmeLibrary)
	if err != nil {
		t.Fatal(err)
	}
	if b.Manifest.Module.Kind != engmodel.ModuleKindLibrary || !engmodel.HasRecordDocuments(b) {
		t.Fatalf("kind %q, record documents %v", b.Manifest.Module.Kind, engmodel.HasRecordDocuments(b))
	}
	var capability engmodel.BusinessCapability = b.Enterprise.BusinessCapabilities[1]
	var ext *engmodel.ExtRef = capability.ExtRef
	var stream engmodel.ValueStream = b.Enterprise.ValueStreams[0]
	var guardrail engmodel.Guardrail = b.Governance.Guardrails[0]
	var authority *engmodel.DecisionAuthority = b.Decisions.Decisions[2].Authority
	if ext == nil || ext.Key() != "acme-ea:capability:product-development/software-delivery" || len(stream.Stages) != 2 || guardrail.Implements[0] != "POL-ACME-CHANGE/1" || authority == nil || authority.Level == "" {
		t.Fatalf("records: %+v %+v %+v %+v", ext, stream, guardrail, authority)
	}
	if !slices.Contains(engmodel.OwnerPrefixes(), "ORG-") {
		t.Fatalf("owner prefixes %v", engmodel.OwnerPrefixes())
	}
	if diags := engmodel.EnterpriseDiagnostics(b); len(diags) != 0 {
		t.Fatalf("library diagnostics %+v", diags)
	}
	b.Enterprise.ValueStreams[0].Owner = ""
	diags := engmodel.EnterpriseDiagnostics(b)
	if len(diags) != 1 || diags[0].Code != "ownership.owner_missing" || diags[0].Remedy == "" || engmodel.EnterpriseRemedy(diags[0].Code) != diags[0].Remedy {
		t.Fatalf("diagnostics %+v", diags)
	}
	if engmodel.EnterpriseRemedy("strategy.reference_unknown") != "" {
		t.Fatal("EnterpriseRemedy answers a code that is not an enterprise rule")
	}
}
