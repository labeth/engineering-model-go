// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// deploymentCodes are the codes of the deployment rules.
var deploymentCodes = map[string]bool{
	"model.invalid_continuum": true, "model.invalid_stack_layer": true, "model.invalid_interface_carrier": true,
	"architecture.layer_hardware_unit": true, "architecture.hardware_item_above_hal": true,
	"architecture.placement_unknown": true, "architecture.placement_host_unknown": true, "architecture.placement_not_deployable": true,
	"architecture.variant_duplicate": true, "architecture.variant_default_multiple": true,
}

// deploymentFindings are the deployment findings of the bundle as
// "severity code path" lines, sorted, each with a remedy.
func deploymentFindings(t *testing.T, b model.Bundle) []string {
	t.Helper()
	var out []string
	for _, d := range Bundle(b) {
		if !deploymentCodes[d.Code] {
			continue
		}
		if d.Remedy == "" {
			t.Errorf("%s at %s has no remedy", d.Code, d.Path)
		}
		out = append(out, fmt.Sprintf("%s %s %s", d.Severity, d.Code, d.Path))
	}
	sort.Strings(out)
	return out
}

// layerBundle is a bundle of a product unit of group FG-A, a composed unit
// of group robot::FG-FLEET, three hosts and the deployment given.
func layerBundle(deployment *model.DeploymentModel) model.Bundle {
	b := behaviorTestBundle(nil, nil)
	a := &b.Architecture.AuthoredArchitecture
	a.FunctionalUnits = []model.FunctionalUnit{
		{ID: "FU-A", Group: "FG-A", Name: "Unit", StackLayer: "application", DeployableTo: []string{"on-prem-dc", "central-dc"}, DefaultContinuum: "central-dc"},
		{ID: "robot::FU-FLEET", Group: "robot::FG-FLEET", Name: "Fleet", DeployableTo: []string{"central-dc"}},
	}
	a.FunctionalGroups = append(a.FunctionalGroups, model.FunctionalGroup{ID: "robot::FG-FLEET", Name: "Fleet"})
	a.DeploymentTargets = []model.DeploymentTarget{{ID: "DEP-SITE", Name: "Site", Continuum: "on-prem-dc"}, {ID: "DEP-KIOSK", Name: "Kiosk", Continuum: "smart-device"}}
	a.HardwareItems = []model.HardwareItem{{ID: "HW-MCU", Name: "MCU", Continuum: "constrained-device", StackLayer: "hardware"}}
	a.Deployment = deployment
	return b
}

// Valid layers, tiers and placements, a composed unit placed through its
// group in two variants and a referenced element that runs where its users
// run or on a tier report no deployment finding.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
func TestDeploymentOfValidLayersAndPlacementsIsClean(t *testing.T) {
	b := layerBundle(&model.DeploymentModel{
		Placements: []model.Placement{{Place: model.RefList{"FG-A"}, On: model.RefList{"DEP-SITE"}}},
		Variants: []model.DeploymentVariant{
			{ID: "on-prem", Default: true, Placements: []model.Placement{{Place: model.RefList{"robot::FG-FLEET"}, On: model.RefList{"DEP-SITE-CLOUD"}}}},
		},
	})
	b.Architecture.AuthoredArchitecture.DeploymentTargets = append(b.Architecture.AuthoredArchitecture.DeploymentTargets, model.DeploymentTarget{ID: "DEP-SITE-CLOUD", Name: "Cloud", Continuum: "central-dc"})
	b.Architecture.AuthoredArchitecture.ReferencedElements = []model.ReferencedElement{{ID: "REF-SDK", Name: "SDK", Continuum: "with-users"}, {ID: "REF-MAPS", Name: "Map service", Continuum: "central-dc"}}
	if got := deploymentFindings(t, b); len(got) != 0 {
		t.Errorf("want no deployment finding, got %v", got)
	}
	if got := deploymentFindings(t, behaviorTestBundle(nil, nil)); len(got) != 0 {
		t.Errorf("a model without the fields reports %v", got)
	}
}

// An unknown tier or layer is an error at its field (with-users only on a
// referenced element); a functional unit of layer hardware and a hardware
// item above hal are warnings; a carriedBy entry that is no hardware
// interface is an error; an imported alias:: unit is not asked.
// TRLC-LINKS: REQ-EMG-364
func TestDeploymentValuesAndLayers(t *testing.T) {
	b := layerBundle(nil)
	a := &b.Architecture.AuthoredArchitecture
	a.FunctionalUnits[0].StackLayer = "saas"
	a.FunctionalUnits[0].DeployableTo = []string{"cloud", "central-dc"}
	a.FunctionalUnits[0].DefaultContinuum = "with-users"
	a.FunctionalUnits = append(a.FunctionalUnits, model.FunctionalUnit{ID: "FU-PCB", Name: "Board", StackLayer: "hardware"}, model.FunctionalUnit{ID: "dep::FU-X", StackLayer: "nonsense"})
	a.DeploymentTargets[0].Continuum = "edge"
	a.HardwareItems = append(a.HardwareItems, model.HardwareItem{ID: "HW-GW", Name: "Gateway", StackLayer: "os", Continuum: "with-users"})
	a.ReferencedElements = []model.ReferencedElement{{ID: "REF-SDK", Name: "SDK", Continuum: "users"}}
	a.HardwareInterfaces = []model.HardwareInterface{{ID: "HWIF-UPLINK", Name: "Uplink", BusType: "ethernet", From: "HW-MCU", To: "HW-GW"}}
	a.Interfaces = []model.Interface{{ID: "IF-T", Name: "Telemetry", Owner: "FU-A", CarriedBy: []string{"HWIF-UPLINK", "IF-OTHER"}}}
	want := []string{
		"warning architecture.placement_not_deployable authoredArchitecture.functionalUnits[0].defaultContinuum",
		"error model.invalid_continuum authoredArchitecture.deploymentTargets[0].continuum",
		"error model.invalid_continuum authoredArchitecture.functionalUnits[0].defaultContinuum",
		"error model.invalid_continuum authoredArchitecture.functionalUnits[0].deployableTo[0]",
		"error model.invalid_continuum authoredArchitecture.hardwareItems[1].continuum",
		"error model.invalid_continuum authoredArchitecture.referencedElements[0].continuum",
		"error model.invalid_interface_carrier authoredArchitecture.interfaces[0].carriedBy[1]",
		"error model.invalid_stack_layer authoredArchitecture.functionalUnits[0].stackLayer",
		"warning architecture.hardware_item_above_hal authoredArchitecture.hardwareItems[1].stackLayer",
		"warning architecture.layer_hardware_unit authoredArchitecture.functionalUnits[2].stackLayer",
	}
	got := deploymentFindings(t, b)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A placement that names no unit or group, or puts units on no host, is an
// error at the entry, outside a variant and in one; an alias::ID the bundle
// does not have is left to the composition (a bundle validated without its
// composition does not have the units of its dependencies); a host whose tier a covered unit cannot run on is a
// warning at the host, for a placement, a deployed_to relationship and a
// hosts list; a variant ID given twice and a second default variant are
// errors.
// TRLC-LINKS: REQ-EMG-366
func TestDeploymentPlacementFindings(t *testing.T) {
	b := layerBundle(&model.DeploymentModel{
		Placements: []model.Placement{{Place: model.RefList{"FG-A", "FG-GONE", "robot::FG-GONE"}, On: model.RefList{"DEP-KIOSK", "DEP-NOWHERE", "robot::DEP-GONE"}}},
		Variants: []model.DeploymentVariant{
			{ID: "cloud", Default: true, Placements: []model.Placement{{Place: model.RefList{"robot::FU-FLEET"}, On: model.RefList{"DEP-SITE"}}}},
			{ID: "cloud", Default: true, Placements: []model.Placement{{Place: model.RefList{"FU-GONE"}, On: model.RefList{"HW-GONE"}}}},
		},
	})
	a := &b.Architecture.AuthoredArchitecture
	a.Mappings = []model.Mapping{{Type: "deployed_to", From: "FU-A", To: "DEP-KIOSK"}}
	a.HardwareItems[0].Hosts = []string{"FU-A"}
	want := []string{
		"error architecture.placement_host_unknown authoredArchitecture.deployment.placements[0].on[1]",
		"error architecture.placement_host_unknown authoredArchitecture.deployment.variants[1].placements[0].on[0]",
		"error architecture.placement_unknown authoredArchitecture.deployment.placements[0].place[1]",
		"error architecture.placement_unknown authoredArchitecture.deployment.variants[1].placements[0].place[0]",
		"error architecture.variant_default_multiple authoredArchitecture.deployment.variants[1].default",
		"error architecture.variant_duplicate authoredArchitecture.deployment.variants[1].id",
		"warning architecture.placement_not_deployable authoredArchitecture.deployment.placements[0].on[0]",
		"warning architecture.placement_not_deployable authoredArchitecture.deployment.variants[0].placements[0].on[0]",
		"warning architecture.placement_not_deployable authoredArchitecture.hardwareItems[0].hosts[0]",
		"warning architecture.placement_not_deployable authoredArchitecture.mappings[0].to",
	}
	if got := deploymentFindings(t, b); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
