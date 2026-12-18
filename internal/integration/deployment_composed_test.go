// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package integration

import (
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
)

// The deployment of the requirement links system (ADR-EMG-335): the
// encoder product states the layer and tiers of its unit and the bridge
// product a default tier, and the system places the encoder group on its
// simulator PC in the default variant lab and, in the variant cloud, both
// groups in the cloud with the encoder unit also on the cockpit panel.
var composedDeploymentEdits = map[string]textEdit{
	"child-a": {from: "    group: FG-ENCODER\n", to: "    group: FG-ENCODER\n    stackLayer: application\n    deployableTo: [smart-device, central-dc]\n    defaultContinuum: smart-device\n"},
	"child-b": {from: "    group: FG-BRIDGE\n", to: "    group: FG-BRIDGE\n    defaultContinuum: on-prem-dc\n"},
	"system": {from: "  actors:\n", to: `  deploymentTargets:
  - {id: DEP-SIM-PC, name: Simulator PC, continuum: on-prem-dc}
  - {id: DEP-CLOUD, name: Cloud, continuum: central-dc}
  - {id: DEP-PANEL, name: Cockpit panel, continuum: smart-device}
  deployment:
    variants:
    - id: lab
      default: true
      placements:
      - {place: encoder::FG-ENCODER, on: DEP-SIM-PC}
    - id: cloud
      placements:
      - {place: [encoder::FG-ENCODER, bridge::FG-BRIDGE], on: DEP-CLOUD}
      - {place: encoder::FU-ENCODER, on: [DEP-PANEL, DEP-CLOUD]}
  actors:
`},
}

// composedDeployment copies the requirement links example with the
// deployment edits and returns the manifest of the system.
func composedDeployment(t *testing.T) string {
	t.Helper()
	root := copyRequirementLinksExample(t)
	for repo, edit := range composedDeploymentEdits {
		editFile(t, filepath.Join(root, "repos", repo, "model", "architecture.yml"), edit)
	}
	return filepath.Join(root, "repos", "system", "engmod.yml")
}

// placementsByUnit runs the facade UnitPlacements on the loaded system for
// the variant and keys the answer by unit.
func placementsByUnit(t *testing.T, manifest, variant string) map[string]engmodel.UnitPlacement {
	t.Helper()
	bundle, err := engmodel.LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	placements, err := engmodel.UnitPlacements(bundle, variant)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]engmodel.UnitPlacement{}
	for _, p := range placements {
		out[p.Unit] = p
	}
	return out
}

// On a loaded composing project, the facade UnitPlacements composes the
// bundle and places the units the dependencies publish: in the default
// variant the encoder through its group, in the variant cloud the bridge
// through its group and the encoder unit by its own placement, which wins
// over its group; the bridge keeps its product's default tier where no
// placement names it, and the system's own unit has none.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestUnitPlacementsOfAComposingProject(t *testing.T) {
	manifest := composedDeployment(t)
	lab := map[string]engmodel.UnitPlacement{
		"FU-LAB-NETWORK":      {Unit: "FU-LAB-NETWORK", Source: "none"},
		"encoder::FU-ENCODER": {Unit: "encoder::FU-ENCODER", Hosts: []engmodel.PlacedHost{{ID: "DEP-SIM-PC", Continuum: "on-prem-dc"}}, Continuum: []string{"on-prem-dc"}, Source: "placement", Variant: "lab", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}},
		"bridge::FU-BRIDGE":   {Unit: "bridge::FU-BRIDGE", Continuum: []string{"on-prem-dc"}, Source: "default"},
	}
	if got := placementsByUnit(t, manifest, ""); !reflect.DeepEqual(got, lab) {
		t.Errorf("default variant:\n got %+v\nwant %+v", got, lab)
	}
	cloud := map[string]engmodel.UnitPlacement{
		"FU-LAB-NETWORK":      {Unit: "FU-LAB-NETWORK", Source: "none"},
		"encoder::FU-ENCODER": {Unit: "encoder::FU-ENCODER", Hosts: []engmodel.PlacedHost{{ID: "DEP-PANEL", Continuum: "smart-device"}, {ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"smart-device", "central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[1]"}},
		"bridge::FU-BRIDGE":   {Unit: "bridge::FU-BRIDGE", Hosts: []engmodel.PlacedHost{{ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[0]"}},
	}
	if got := placementsByUnit(t, manifest, "cloud"); !reflect.DeepEqual(got, cloud) {
		t.Errorf("variant cloud:\n got %+v\nwant %+v", got, cloud)
	}
}

// Checking the composing project as engdoc does (ValidateComposed) reports
// no unknown placement for the alias:: units, groups and hosts the
// dependencies publish, and a placement of the encoder group on a tier its
// unit cannot run on as placement_not_deployable at the host; checking the
// bundle without its composition reports none of them, since it does not
// have the units.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func TestPlacementChecksOfAComposingProject(t *testing.T) {
	bundle, err := model.LoadBundle(composedDeployment(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"warning architecture.placement_not_deployable authoredArchitecture.deployment.variants[0].placements[0].on[0]"}
	if got := placementFindings(composition.ValidateComposed(bundle)); !reflect.DeepEqual(got, want) {
		t.Errorf("composed:\n got %v\nwant %v", got, want)
	}
	if got := placementFindings(engmodel.ValidateBundle(bundle)); len(got) != 0 {
		t.Errorf("without the composition: %v", got)
	}
}

// placementFindings are the placement and unpublished reference findings
// as "severity code path" lines, sorted.
func placementFindings(diags []engmodel.Diagnostic) []string {
	codes := map[string]bool{
		"architecture.placement_unknown": true, "architecture.placement_host_unknown": true,
		"architecture.placement_not_deployable": true, "composition.unpublished_reference": true,
	}
	var out []string
	for _, d := range diags {
		if codes[d.Code] {
			out = append(out, string(d.Severity)+" "+d.Code+" "+d.Path)
		}
	}
	sort.Strings(out)
	return out
}
