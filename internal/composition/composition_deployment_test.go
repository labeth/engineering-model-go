// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"reflect"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// fleetProduct is a product that publishes a functional group of two units
// with their stack layers, the tiers they can run on and a default tier,
// and states no deployment.
func fleetProduct() model.Bundle {
	b := model.Bundle{Manifest: model.ManifestDocument{
		Module:       model.ModuleIdentity{Path: "example.com/fleet@v1", Version: "v1.0.0", ModelID: "FLEET"},
		Publications: []model.ManifestPublication{{ID: "public", Architecture: []string{"FG-FLEET", "FU-FLEET-API", "FU-FLEET-UI"}}},
	}}
	b.Architecture.AuthoredArchitecture.FunctionalGroups = []model.FunctionalGroup{{ID: "FG-FLEET", Name: "Fleet"}}
	b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{
		{ID: "FU-FLEET-API", Name: "Fleet API", Group: "FG-FLEET", StackLayer: "application", DeployableTo: []string{"on-prem-dc", "central-dc"}, DefaultContinuum: "central-dc"},
		{ID: "FU-FLEET-UI", Name: "Fleet UI", Group: "FG-FLEET", StackLayer: "application", DeployableTo: []string{"smart-device", "on-prem-dc", "central-dc"}},
	}
	return b
}

// composedProject composes the fleet product as fleet:: into a project with
// three hosts of its own and the deployment given.
func composedProject(t *testing.T, deployment *model.DeploymentModel) model.AuthoredArchitecture {
	t.Helper()
	result := fleetComposition(t)
	project := model.Bundle{}
	project.Architecture.AuthoredArchitecture.DeploymentTargets = []model.DeploymentTarget{
		{ID: "DEP-SITE-SERVER", Continuum: "on-prem-dc"}, {ID: "DEP-CLOUD-EU", Continuum: "central-dc"}, {ID: "DEP-KIOSK", Continuum: "smart-device"},
	}
	project.Architecture.AuthoredArchitecture.Deployment = deployment
	return BuildCompositionProjection(result).EnrichBundle(project, "architecture").Architecture.AuthoredArchitecture
}

// fleetComposition is the composition of the fleet product as fleet::.
func fleetComposition(t *testing.T) CompositionResult {
	t.Helper()
	product := fleetProduct()
	visible, facets, diags := validatePublication(product, product.Manifest.Publications[0])
	if len(diags) != 0 {
		t.Fatalf("publication: %+v", diags)
	}
	result := CompositionResult{Root: &ComposedSystem{Children: []*ComposedSystem{
		{Dependency: "fleet", Publication: "public", ModulePath: product.Manifest.Module.Path, Version: product.Manifest.Module.Version, Bundle: product, PublishedIDs: visible, PublishedFacet: facets},
	}}}
	result.Provenance = provenanceOf("fleet", product, result.Root.Children[0])
	return result
}

// A composing project places the units of a product it composes on its own
// hosts without the product changing: one placement covers every unit of
// the product's group, a placement that names a unit wins over its group,
// and each variant has its own; with no variant named the default variant
// applies. The unit keeps the stack layer and tiers the product gives it.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestAProjectPlacesComposedUnitsPerVariant(t *testing.T) {
	a := composedProject(t, &model.DeploymentModel{Variants: []model.DeploymentVariant{
		{ID: "on-prem", Default: true, Placements: []model.Placement{{Place: model.RefList{"fleet::FG-FLEET"}, On: model.RefList{"DEP-SITE-SERVER"}}}},
		{ID: "cloud", Placements: []model.Placement{
			{Place: model.RefList{"fleet::FG-FLEET"}, On: model.RefList{"DEP-CLOUD-EU"}},
			{Place: model.RefList{"fleet::FU-FLEET-UI"}, On: model.RefList{"DEP-KIOSK", "DEP-CLOUD-EU"}},
		}},
	}})
	u := a.FunctionalUnits[0]
	kept := model.FunctionalUnit{ID: u.ID, Group: u.Group, StackLayer: u.StackLayer, DeployableTo: u.DeployableTo}
	if want := (model.FunctionalUnit{ID: "fleet::FU-FLEET-API", Group: "fleet::FG-FLEET", StackLayer: "application", DeployableTo: []string{"on-prem-dc", "central-dc"}}); !reflect.DeepEqual(kept, want) {
		t.Fatalf("composed unit = %+v", u)
	}
	checkPlacements(t, a.Placements, variantWant{"", []model.UnitPlacement{
		{Unit: "fleet::FU-FLEET-API", Hosts: []model.PlacedHost{{ID: "DEP-SITE-SERVER", Continuum: "on-prem-dc"}}, Continuum: []string{"on-prem-dc"}, Source: "placement", Variant: "on-prem", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}},
		{Unit: "fleet::FU-FLEET-UI", Hosts: []model.PlacedHost{{ID: "DEP-SITE-SERVER", Continuum: "on-prem-dc"}}, Continuum: []string{"on-prem-dc"}, Source: "placement", Variant: "on-prem", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}},
	}})
	checkPlacements(t, a.Placements, variantWant{"cloud", []model.UnitPlacement{
		{Unit: "fleet::FU-FLEET-API", Hosts: []model.PlacedHost{{ID: "DEP-CLOUD-EU", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[0]"}},
		{Unit: "fleet::FU-FLEET-UI", Hosts: []model.PlacedHost{{ID: "DEP-KIOSK", Continuum: "smart-device"}, {ID: "DEP-CLOUD-EU", Continuum: "central-dc"}}, Continuum: []string{"smart-device", "central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[1]"}},
	}})
	if _, err := a.Placements("lab"); err == nil {
		t.Error("an unknown variant is answered")
	}
}

// variantWant is the placements a variant wants.
type variantWant struct {
	variant    string
	placements []model.UnitPlacement
}

// checkPlacements reports placements of the variant other than wanted.
func checkPlacements(t *testing.T, placements func(string) ([]model.UnitPlacement, error), want variantWant) {
	t.Helper()
	got, err := placements(want.variant)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want.placements) {
		t.Errorf("variant %q:\n got %+v\nwant %+v", want.variant, got, want.placements)
	}
}

// Without a placement a composed unit takes the default tier its product
// gives, as the source default, and a unit without one has the source none.
// TRLC-LINKS: REQ-EMG-365
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestAnUnplacedUnitTakesTheProductDefault(t *testing.T) {
	got, err := composedProject(t, nil).Placements("")
	if err != nil {
		t.Fatal(err)
	}
	want := []model.UnitPlacement{
		{Unit: "fleet::FU-FLEET-API", Continuum: []string{"central-dc"}, Source: "default"},
		{Unit: "fleet::FU-FLEET-UI", Source: "none"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// A placement that names an alias::ID the dependency does not publish, as a
// unit or group or as a host, is a composition.unpublished_reference at the
// entry, in a variant and outside one; a published one is not.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestAnUnpublishedPlacementIsAnUnpublishedReference(t *testing.T) {
	project := model.Bundle{}
	project.Architecture.AuthoredArchitecture.Deployment = &model.DeploymentModel{
		Placements: []model.Placement{{Place: model.RefList{"fleet::FU-FLEET-API"}, On: model.RefList{"fleet::DEP-HIDDEN"}}},
		Variants: []model.DeploymentVariant{{ID: "cloud", Placements: []model.Placement{
			{Place: model.RefList{"fleet::FG-FLEET", "fleet::FU-HIDDEN"}, On: model.RefList{"DEP-CLOUD-EU"}},
		}}},
	}
	var got []string
	for _, d := range QualifiedReferenceDiagnostics(project, fleetComposition(t)) {
		got = append(got, d.Code+" "+d.Path)
	}
	want := []string{
		"composition.unpublished_reference :architecture.deployment.placements[0].on[0]",
		"composition.unpublished_reference :architecture.deployment.variants[0].placements[0].place[1]",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// The place and on reference fields belong to the deployment: a machine
// transition whose on names an alias::EVT the dependency does not publish
// is reported once, by the machine check as behavior.transition_unknown_event,
// when the project is checked with its composition, and the composition
// does not report the transition as an unpublished reference.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestATransitionOnAnUnpublishedEventIsReportedOnce(t *testing.T) {
	machine := model.Machine{ID: "SM-A", Initial: "STATE-A", States: []model.MachineState{{ID: "STATE-A"}, {ID: "STATE-B"}},
		Transitions: []model.MachineTransition{{ID: "TR-A", From: "STATE-A", To: "STATE-B", On: "fleet::EVT-HIDDEN"}}}
	project := model.Bundle{}
	project.Behavior.Behavior.Machines = []model.Machine{machine}
	project.Architecture.AuthoredArchitecture.Machines = []model.Machine{machine}
	compositionDiags := QualifiedReferenceDiagnostics(project, fleetComposition(t))
	diags := append(ExcludeUnpublishedReferenceEchoes(validate.Bundle(project), compositionDiags), compositionDiags...)
	var got []string
	for _, d := range diags {
		if strings.Contains(d.Message, `"fleet::EVT-HIDDEN"`) {
			got = append(got, d.Code+" "+d.Path)
		}
	}
	want := []string{"behavior.transition_unknown_event authoredArchitecture.machines[0].transitions[0].on"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
