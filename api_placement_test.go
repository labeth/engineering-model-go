// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"reflect"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// The facade answers where each unit runs in a variant and reads the ways
// out of a flow step with their conditions, through the root aliases.
// TRLC-LINKS: REQ-EMG-362, REQ-EMG-365
func TestUnitPlacementsAndFlowWaysOfTheFacade(t *testing.T) {
	var b engmodel.Bundle
	a := &b.Architecture.AuthoredArchitecture
	a.FunctionalUnits = []engmodel.FunctionalUnit{{ID: "FU-A", Group: "FG-A", DeployableTo: []string{engmodel.ContinuumCentralDC}}}
	a.DeploymentTargets = []engmodel.DeploymentTarget{{ID: "DEP-CLOUD", Continuum: engmodel.ContinuumCentralDC}}
	a.Deployment = &engmodel.DeploymentModel{Variants: []engmodel.DeploymentVariant{
		{ID: "cloud", Default: true, Placements: []engmodel.Placement{{Place: []string{"FG-A"}, On: []string{"DEP-CLOUD"}}}},
	}}
	got, err := engmodel.UnitPlacements(b, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []engmodel.UnitPlacement{{Unit: "FU-A", Hosts: []engmodel.PlacedHost{{ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"central-dc"},
		Source: engmodel.PlacementSourcePlacement, Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UnitPlacements = %+v, want %+v", got, want)
	}
	if _, err := engmodel.UnitPlacements(b, "lab"); err == nil {
		t.Error("an unknown variant is answered")
	}
	ways := engmodel.FlowNext{{To: "led", When: "led on"}, {To: "end", Otherwise: true}}
	if !reflect.DeepEqual(ways.Steps(), []string{"led", "end"}) || !reflect.DeepEqual(engmodel.NextSteps("led", "end").Steps(), ways.Steps()) || ways[0].Condition() != "led on" {
		t.Errorf("ways = %+v", ways)
	}
}
