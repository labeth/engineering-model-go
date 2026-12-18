// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The precedence of the placements of a unit: in a variant, a placement of
// the variant that names the unit, then one that names its group, wins over
// everything outside the variant; outside it, a placement, a deployed_to
// relationship or a hosts list that names the unit wins over a placement of
// its group. The hosts of one level are joined in order, each once.
// TRLC-LINKS: REQ-EMG-365
func TestPlacementPrecedence(t *testing.T) {
	a := AuthoredArchitecture{
		FunctionalUnits: []FunctionalUnit{{ID: "FU-A", Group: "FG-X"}, {ID: "FU-B", Group: "FG-X"}, {ID: "FU-C", Group: "FG-X"}},
		DeploymentTargets: []DeploymentTarget{
			{ID: "DEP-DEV", Continuum: "smart-device"}, {ID: "DEP-CI", Continuum: "central-dc"}, {ID: "DEP-LAB"},
		},
		HardwareItems: []HardwareItem{{ID: "HW-BOARD", Continuum: "constrained-device", Hosts: []string{"FU-B"}}},
		Mappings:      []Mapping{{Type: "deployed_to", From: "FU-A", To: "DEP-DEV"}, {Type: "deployed_to", From: "FU-A", To: "DEP-CI"}},
		Deployment: &DeploymentModel{
			Placements: []Placement{{Place: RefList{"FG-X"}, On: RefList{"DEP-LAB"}}},
			Variants: []DeploymentVariant{
				{ID: "ci", Placements: []Placement{{Place: RefList{"FG-X"}, On: RefList{"DEP-CI"}}, {Place: RefList{"FU-C", "FU-C"}, On: RefList{"DEP-CI", "DEP-DEV", "DEP-CI"}}}},
			},
		},
	}
	base, err := a.Placements("")
	if err != nil {
		t.Fatal(err)
	}
	want := []UnitPlacement{
		{Unit: "FU-A", Hosts: []PlacedHost{{ID: "DEP-DEV", Continuum: "smart-device"}, {ID: "DEP-CI", Continuum: "central-dc"}}, Continuum: []string{"smart-device", "central-dc"}, Source: PlacementSourcePlacement, At: []string{"authoredArchitecture.mappings[0]", "authoredArchitecture.mappings[1]"}},
		{Unit: "FU-B", Hosts: []PlacedHost{{ID: "HW-BOARD", Continuum: "constrained-device"}}, Continuum: []string{"constrained-device"}, Source: PlacementSourcePlacement, At: []string{"authoredArchitecture.hardwareItems[0].hosts"}},
		{Unit: "FU-C", Hosts: []PlacedHost{{ID: "DEP-LAB"}}, Source: PlacementSourcePlacement, At: []string{"authoredArchitecture.deployment.placements[0]"}},
	}
	if !reflect.DeepEqual(base, want) {
		t.Errorf("without a variant:\n got %+v\nwant %+v", base, want)
	}
	ci, err := a.Placements("ci")
	if err != nil {
		t.Fatal(err)
	}
	want = []UnitPlacement{
		{Unit: "FU-A", Hosts: []PlacedHost{{ID: "DEP-CI", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: PlacementSourcePlacement, Variant: "ci", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}},
		{Unit: "FU-B", Hosts: []PlacedHost{{ID: "DEP-CI", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: PlacementSourcePlacement, Variant: "ci", At: []string{"authoredArchitecture.deployment.variants[0].placements[0]"}},
		{Unit: "FU-C", Hosts: []PlacedHost{{ID: "DEP-CI", Continuum: "central-dc"}, {ID: "DEP-DEV", Continuum: "smart-device"}}, Continuum: []string{"central-dc", "smart-device"}, Source: PlacementSourcePlacement, Variant: "ci", At: []string{"authoredArchitecture.deployment.variants[0].placements[1]"}},
	}
	if !reflect.DeepEqual(ci, want) {
		t.Errorf("variant ci:\n got %+v\nwant %+v", ci, want)
	}
}

// Placements of no variant, or of the default variant by its ID with
// spaces around it, are those of the default variant; a variant without a
// placement of the unit gives the placement outside a variant; a variant
// the deployment does not have is an error that names it.
// TRLC-LINKS: REQ-EMG-365
func TestPlacementsOfTheDefaultAndAnUnknownVariant(t *testing.T) {
	a := AuthoredArchitecture{
		FunctionalUnits:   []FunctionalUnit{{ID: "FU-A"}},
		DeploymentTargets: []DeploymentTarget{{ID: "DEP-LAB", Continuum: "on-prem-dc"}, {ID: "DEP-CLOUD", Continuum: "central-dc"}},
		Deployment: &DeploymentModel{
			Placements: []Placement{{Place: RefList{"FU-A"}, On: RefList{"DEP-LAB"}}},
			Variants: []DeploymentVariant{
				{ID: "lab"},
				{ID: "cloud", Default: true, Placements: []Placement{{Place: RefList{"FU-A"}, On: RefList{"DEP-CLOUD"}}}},
			},
		},
	}
	cloud := []UnitPlacement{{Unit: "FU-A", Hosts: []PlacedHost{{ID: "DEP-CLOUD", Continuum: "central-dc"}}, Continuum: []string{"central-dc"}, Source: "placement", Variant: "cloud", At: []string{"authoredArchitecture.deployment.variants[1].placements[0]"}}}
	lab := []UnitPlacement{{Unit: "FU-A", Hosts: []PlacedHost{{ID: "DEP-LAB", Continuum: "on-prem-dc"}}, Continuum: []string{"on-prem-dc"}, Source: "placement", At: []string{"authoredArchitecture.deployment.placements[0]"}}}
	for variant, want := range map[string][]UnitPlacement{"": cloud, " cloud ": cloud, "lab": lab} {
		got, err := a.Placements(variant)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Placements(%q) = %+v, %v; want %+v", variant, got, err, want)
		}
	}
	if _, err := a.Placements("missing"); err == nil || !strings.Contains(err.Error(), `"missing"`) {
		t.Errorf("Placements(missing) error = %v, want one that names the variant", err)
	}
}

// The default variant is the first marked default; without one a reader
// that names no variant gets the placements outside a variant.
// TRLC-LINKS: REQ-EMG-365
func TestDefaultVariant(t *testing.T) {
	var none *DeploymentModel
	if none.DefaultVariant() != "" || len(none.Lines()) != 0 {
		t.Error("a model without a deployment has a default variant or lines")
	}
	d := &DeploymentModel{Variants: []DeploymentVariant{{ID: "lab"}, {ID: " cloud ", Default: true}, {ID: "edge", Default: true}}}
	if got := d.DefaultVariant(); got != "cloud" {
		t.Errorf("DefaultVariant() = %q", got)
	}
	if (&DeploymentModel{Variants: []DeploymentVariant{{ID: "lab"}}}).DefaultVariant() != "" {
		t.Error("a deployment without a default variant has one")
	}
}

// The continuum tiers are the LF Edge tiers, device to data center;
// anything else, with-users of a referenced element included, is none.
// TRLC-LINKS: REQ-EMG-364
func TestContinuumTiers(t *testing.T) {
	for tier, want := range map[string]bool{
		"constrained-device": true, "smart-device": true, "on-prem-dc": true, "access-edge": true, "regional-edge": true, " central-dc ": true,
		"cloud": false, "with-users": false, "Central-DC": false, "": false,
	} {
		if got := IsContinuumTier(tier); got != want {
			t.Errorf("IsContinuumTier(%q) = %v, want %v", tier, got, want)
		}
	}
}

// The stack layers rank bottom to top; anything else ranks -1.
// TRLC-LINKS: REQ-EMG-364
func TestStackLayerRanks(t *testing.T) {
	for layer, rank := range map[string]int{"hardware": 0, "hal": 1, "os": 2, "middleware": 3, " application ": 4, "saas": -1, "": -1} {
		if got := StackLayerRank(layer); got != rank {
			t.Errorf("StackLayerRank(%q) = %d, want %d", layer, got, rank)
		}
	}
}

// layeredArchitecture is an architecture document of a product's units and
// a project's deployment with every layer field.
const layeredArchitecture = `schemaVersion: 3
architecture:
  functionalUnits:
  - {id: FU-GPIO, name: GPIO driver, stackLayer: hal, deployableTo: [constrained-device, smart-device], defaultContinuum: constrained-device}
  referencedElements:
  - {id: REF-SDK, name: Vendor SDK, continuum: with-users}
  interfaces:
  - {id: IF-TELEMETRY, name: Telemetry, carriedBy: [HWIF-UPLINK]}
  deploymentTargets:
  - {id: DEP-CLOUD, name: Cloud, continuum: central-dc}
  hardwareItems:
  - {id: HW-MCU, name: MCU, continuum: constrained-device, stackLayer: hardware}
  deployment:
    placements:
    - {place: FU-GPIO, on: HW-MCU}
    variants:
    - id: cloud
      default: true
      placements:
      - {place: [FU-GPIO], on: [HW-MCU, DEP-CLOUD]}
`

// The architecture document takes the layer fields of a product's units and
// a project's deployment: a placement names one ID or a list.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-365
func TestArchitectureDocumentTakesLayersAndDeployment(t *testing.T) {
	doc, err := decodeArchitecture(t, layeredArchitecture)
	if err != nil {
		t.Fatal(err)
	}
	a := doc.Architecture
	got := []any{a.FunctionalUnits[0], a.ReferencedElements[0], a.Interfaces[0], a.DeploymentTargets[0], a.HardwareItems[0], a.Deployment}
	want := []any{
		FunctionalUnit{ID: "FU-GPIO", Name: "GPIO driver", StackLayer: "hal", DeployableTo: []string{"constrained-device", "smart-device"}, DefaultContinuum: "constrained-device"},
		ReferencedElement{ID: "REF-SDK", Name: "Vendor SDK", Continuum: "with-users"},
		Interface{ID: "IF-TELEMETRY", Name: "Telemetry", CarriedBy: []string{"HWIF-UPLINK"}},
		DeploymentTarget{ID: "DEP-CLOUD", Name: "Cloud", Continuum: "central-dc"},
		HardwareItem{ID: "HW-MCU", Name: "MCU", Continuum: "constrained-device", StackLayer: "hardware"},
		&DeploymentModel{
			Placements: []Placement{{Place: RefList{"FU-GPIO"}, On: RefList{"HW-MCU"}}},
			Variants:   []DeploymentVariant{{ID: "cloud", Default: true, Placements: []Placement{{Place: RefList{"FU-GPIO"}, On: RefList{"HW-MCU", "DEP-CLOUD"}}}}},
		},
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("decoded %+v, want %+v", got[i], want[i])
		}
	}
}

// The architecture document refuses a placement without on or with an
// empty place list, and a variant ID in capitals.
// TRLC-LINKS: REQ-EMG-365
func TestArchitectureDocumentRefusesAnIncompleteDeployment(t *testing.T) {
	for name, deployment := range map[string]string{
		"no on":              "    placements:\n    - {place: FU-GPIO}\n",
		"capital variant ID": "    variants:\n    - {id: Cloud}\n",
		"empty place list":   "    placements:\n    - {place: [], on: HW-MCU}\n",
	} {
		if _, err := decodeArchitecture(t, "schemaVersion: 3\narchitecture:\n  deployment:\n"+deployment); err == nil {
			t.Errorf("%s: the schema accepts the deployment", name)
		}
	}
}

// decodeArchitecture decodes an architecture document through the CUE
// schema and strict decoding, as the loader does.
func decodeArchitecture(t *testing.T, source string) (ArchitectureInputDocument, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "architecture.yml")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var doc ArchitectureInputDocument
	err := decodeYAMLFile(path, &doc)
	return doc, err
}
