// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package integration

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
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
	return placementsOf(t, loadSystem(t, manifest), variant)
}

// loadSystem loads the bundle of the manifest.
func loadSystem(t *testing.T, manifest string) engmodel.Bundle {
	t.Helper()
	bundle, err := engmodel.LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

// placementsOf runs the facade UnitPlacements on the bundle for the variant
// and keys the answer by unit; a unit answered twice is an error.
func placementsOf(t *testing.T, bundle engmodel.Bundle, variant string) map[string]engmodel.UnitPlacement {
	t.Helper()
	placements, err := engmodel.UnitPlacements(bundle, variant)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]engmodel.UnitPlacement{}
	for _, p := range placements {
		if _, twice := out[p.Unit]; twice {
			t.Errorf("unit %s is answered twice", p.Unit)
		}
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
	if got := placementsByUnit(t, manifest, "cloud"); !reflect.DeepEqual(got, cloudPlacements) {
		t.Errorf("variant cloud:\n got %+v\nwant %+v", got, cloudPlacements)
	}
}

// cloudPlacements are the placements of the variant cloud of the composed
// deployment.
var cloudPlacements = map[string]engmodel.UnitPlacement{
	"FU-LAB-NETWORK":      {Unit: "FU-LAB-NETWORK", Source: "none"},
	"encoder::FU-ENCODER": {Unit: "encoder::FU-ENCODER", Hosts: []engmodel.PlacedHost{{ID: "DEP-PANEL", Continuum: "smart-device"}, {ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"smart-device", "central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[1]"}},
	"bridge::FU-BRIDGE":   {Unit: "bridge::FU-BRIDGE", Hosts: []engmodel.PlacedHost{{ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[0]"}},
}

// UnitPlacements is a read: on the composing project, with the committed
// lock of the system in place and workspace replacements active, it leaves
// engmod.lock.yml as it was and writes no engmod.lock.local.yml, where a
// resolution in the default lock mode writes the local lock.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestUnitPlacementsWritesNoLock(t *testing.T) {
	manifest := composedDeployment(t)
	dir := filepath.Dir(manifest)
	committed, err := os.ReadFile(filepath.Join(requirementLinksExample, "repos", "system", "engmod.lock.yml"))
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(dir, "engmod.lock.yml")
	testutil.WriteFile(t, lock, string(committed))
	placementsByUnit(t, manifest, "cloud")
	if after, err := os.ReadFile(lock); err != nil || string(after) != string(committed) {
		t.Errorf("engmod.lock.yml changed (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "engmod.lock.local.yml")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("engmod.lock.local.yml was written (%v)", err)
	}
}

// A bundle the caller already enriched with its composition is answered
// as the loaded one: each unit once, with the same placements.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestUnitPlacementsOfAnEnrichedBundle(t *testing.T) {
	enriched, err := composition.EnrichBundleFromComposition(loadSystem(t, composedDeployment(t)), "architecture")
	if err != nil {
		t.Fatal(err)
	}
	if got := placementsOf(t, enriched, "cloud"); !reflect.DeepEqual(got, cloudPlacements) {
		t.Errorf("enriched, variant cloud:\n got %+v\nwant %+v", got, cloudPlacements)
	}
}

// A composition with an error finding gives no placement: a placement of
// encoder::FU-HIDDEN, which the encoder publication does not show, makes
// UnitPlacements an error that names composition.unpublished_reference and
// the reference.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestUnitPlacementsOfAFailingComposition(t *testing.T) {
	manifest := composedDeployment(t)
	editFile(t, filepath.Join(filepath.Dir(manifest), "model", "architecture.yml"), textEdit{
		from: "      - {place: encoder::FG-ENCODER, on: DEP-SIM-PC}\n",
		to:   "      - {place: [encoder::FG-ENCODER, encoder::FU-HIDDEN], on: DEP-SIM-PC}\n",
	})
	placements, err := engmodel.UnitPlacements(loadSystem(t, manifest), "")
	if err == nil || placements != nil {
		t.Fatalf("want an error and no placement, got %+v, %v", placements, err)
	}
	for _, want := range []string{"composition.unpublished_reference", `"encoder::FU-HIDDEN"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %s: %v", want, err)
		}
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
