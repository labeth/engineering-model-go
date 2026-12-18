// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"reflect"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// sensorComposition is the composition, as sensor::, of a product that
// publishes a flow whose step raises a published and an unpublished event.
func sensorComposition(t *testing.T) CompositionResult {
	t.Helper()
	product := model.Bundle{Manifest: model.ManifestDocument{
		Module:       model.ModuleIdentity{Path: "example.com/sensor@v1", Version: "v1.0.0", ModelID: "SENSOR"},
		Publications: []model.ManifestPublication{{ID: "public", Behavior: []string{"FLOW-SAMPLE", "EVT-SAMPLE-TAKEN"}}},
	}}
	product.Behavior.Behavior.Events = []model.Event{{ID: "EVT-SAMPLE-TAKEN", Name: "Sample taken"}, {ID: "EVT-HIDDEN", Name: "Hidden"}}
	product.Behavior.Behavior.Flows = []model.Flow{{ID: "FLOW-SAMPLE", Entry: []string{"sample"}, Steps: []model.FlowStep{
		{ID: "sample", Raises: []string{"EVT-SAMPLE-TAKEN", "EVT-HIDDEN"}},
	}}}
	product.Architecture.AuthoredArchitecture.Events = product.Behavior.Behavior.Events
	product.Architecture.AuthoredArchitecture.Flows = product.Behavior.Behavior.Flows
	visible, facets, diags := validatePublication(product, product.Manifest.Publications[0])
	if len(diags) != 0 {
		t.Fatalf("publication: %+v", diags)
	}
	result := CompositionResult{Root: &ComposedSystem{Children: []*ComposedSystem{
		{Dependency: "sensor", Publication: "public", ModulePath: product.Manifest.Module.Path, Version: product.Manifest.Module.Version, Bundle: product, PublishedIDs: visible, PublishedFacet: facets},
	}}}
	result.Provenance = provenanceOf("sensor", product, result.Root.Children[0])
	return result
}

// A composed flow keeps the events its steps raise, qualified by the alias,
// and drops the one its publication does not show; a project step that
// raises an alias::EVT no publication shows is reported once, by the
// composition as composition.unpublished_reference at the entry, and the
// raises rules leave it to the composition.
// TRLC-LINKS: REQ-EMG-368, REQ-EMG-369
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestComposedRaisesAreQualifiedAndCheckedByTheComposition(t *testing.T) {
	result := sensorComposition(t)
	enriched := BuildCompositionProjection(result).EnrichBundle(model.Bundle{}, "behavior")
	if got := enriched.Behavior.Behavior.Flows; len(got) != 1 || !reflect.DeepEqual(got[0].Steps[0].Raises, []string{"sensor::EVT-SAMPLE-TAKEN"}) {
		t.Fatalf("composed flows = %+v", got)
	}
	project := model.Bundle{}
	flow := model.Flow{ID: "FLOW-READ", Entry: []string{"read"}, Steps: []model.FlowStep{{ID: "read", Raises: []string{"sensor::EVT-SAMPLE-TAKEN", "sensor::EVT-HIDDEN"}}}}
	project.Behavior.Behavior.Flows = []model.Flow{flow}
	project.Architecture.AuthoredArchitecture.Flows = []model.Flow{flow}
	compositionDiags := QualifiedReferenceDiagnostics(project, result)
	var got []string
	for _, d := range append(validate.Bundle(project), compositionDiags...) {
		if strings.Contains(d.Message, "sensor::EVT-") {
			got = append(got, d.Code+" "+d.Path)
		}
	}
	want := []string{"composition.unpublished_reference :behavior.flows[0].steps[0].raises[1]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
