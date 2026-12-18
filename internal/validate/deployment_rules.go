// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the stack layers, continuum tiers and placements
// (ADR-EMG-335). A product states on a unit its stack layer, the continuum
// tiers it can run on and a default tier; a project places units, or every
// unit of a group, on its hosts, outside a variant or in a named variant.
// Every rule fires only on a field new in this release, so a model without
// them reports none.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the deployment rules.
const (
	codeInvalidContinuum       = "model.invalid_continuum"
	codeInvalidStackLayer      = "model.invalid_stack_layer"
	codeInvalidCarrier         = "model.invalid_interface_carrier"
	codeLayerHardwareUnit      = "architecture.layer_hardware_unit"
	codeHardwareItemAboveHAL   = "architecture.hardware_item_above_hal"
	codePlacementUnknown       = "architecture.placement_unknown"
	codePlacementHostUnknown   = "architecture.placement_host_unknown"
	codePlacementNotDeployable = "architecture.placement_not_deployable"
	codeVariantDuplicate       = "architecture.variant_duplicate"
	codeVariantDefaultMultiple = "architecture.variant_default_multiple"
)

// deploymentWarnings are the deployment codes that are warnings; the others
// are errors.
var deploymentWarnings = map[string]bool{codeLayerHardwareUnit: true, codeHardwareItemAboveHAL: true, codePlacementNotDeployable: true}

// deploymentRemedies are the remedies of the deployment codes.
var deploymentRemedies = map[string]string{
	codeInvalidContinuum:       "write one of the continuum tiers constrained-device, smart-device, on-prem-dc, access-edge, regional-edge or central-dc (a referenced element may also be with-users)",
	codeInvalidStackLayer:      "write one of the stack layers hardware, hal, os, middleware or application (a hardware item takes hardware or hal)",
	codeInvalidCarrier:         "name in carriedBy the hardware interfaces (HWIF-) of the buses or network links that carry the interface, or add the hardware interface",
	codeLayerHardwareUnit:      "model the hardware as a hardware item, and give the functional unit that drives it the layer hal or the layer of the software it is",
	codeHardwareItemAboveHAL:   "give the hardware item the stack layer hardware or hal, and model the software it runs as a functional unit that a placement or its hosts list puts on it",
	codePlacementUnknown:       "name a functional unit or functional group of the model, or alias::FU-/alias::FG- of a composed dependency whose publication lists it, or remove the entry",
	codePlacementHostUnknown:   "name a deployment target or hardware item of the model, or add it",
	codePlacementNotDeployable: "place the unit on a host of a tier in its deployableTo, or ask the owner of the unit to add the tier to its deployableTo",
	codeVariantDuplicate:       "give each deployment variant its own id, or merge the two",
	codeVariantDefaultMultiple: "mark one deployment variant default: true and remove default from the others",
}

// DeploymentRemedy returns the remedy of a deployment code (ADR-EMG-335),
// or "" for any other code.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func DeploymentRemedy(code string) string {
	return deploymentRemedies[code]
}

// deploymentFinding is a finding of a deployment rule with the severity and
// remedy of its code.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func deploymentFinding(code, path, message string) Diagnostic {
	severity := SeverityError
	if deploymentWarnings[code] {
		severity = SeverityWarning
	}
	return Diagnostic{Code: code, Severity: severity, Path: path, Message: message, Remedy: deploymentRemedies[code]}
}

// deploymentDiagnostics reports the layer, tier, carrier and placement
// findings of the authored architecture. An alias:: entity of a composed
// dependency is checked in its own model; a placement may name it.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func deploymentDiagnostics(a model.AuthoredArchitecture) []Diagnostic {
	diags := unitLayerDiagnostics(a.FunctionalUnits)
	diags = append(diags, hostValueDiagnostics(a)...)
	diags = append(diags, carrierDiagnostics(a)...)
	diags = append(diags, variantDiagnostics(a.Deployment)...)
	return append(diags, placementDiagnostics(a)...)
}

// local reports whether an ID is of this model, not alias::.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func local(id string) bool {
	return !strings.Contains(id, "::")
}

// valueAt is where a value is and what it belongs to, for a finding.
type valueAt struct {
	path  string
	owner string
}

// field is the place of a field of the owner.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (at valueAt) field(name string) valueAt {
	return valueAt{path: at.path + "." + name, owner: at.owner}
}

// tierFinding reports a value that is no continuum tier, or nothing for a
// blank one.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func tierFinding(at valueAt, value string) []Diagnostic {
	return tierFindingOf(at, value, model.IsContinuumTier)
}

// referencedTierFinding reports a value of a referenced element that is no
// continuum tier and not with-users, or nothing for a blank one.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func referencedTierFinding(at valueAt, value string) []Diagnostic {
	return tierFindingOf(at, value, func(v string) bool {
		return model.IsContinuumTier(v) || v == model.ContinuumWithUsers
	})
}

// tierFindingOf reports a value that known does not accept, or nothing for
// a blank one.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func tierFindingOf(at valueAt, value string, known func(string) bool) []Diagnostic {
	v := strings.TrimSpace(value)
	if v == "" || known(v) {
		return nil
	}
	return []Diagnostic{deploymentFinding(codeInvalidContinuum, at.path, fmt.Sprintf("%s names the continuum tier %q, which is none of %s", at.owner, v, strings.Join(model.ContinuumTiers, ", ")))}
}

// layerFinding reports a value that is no stack layer, or nothing for a
// blank one.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func layerFinding(at valueAt, value string) []Diagnostic {
	v := strings.TrimSpace(value)
	if v == "" || model.StackLayerRank(v) >= 0 {
		return nil
	}
	return []Diagnostic{deploymentFinding(codeInvalidStackLayer, at.path, fmt.Sprintf("%s names the stack layer %q, which is none of %s", at.owner, v, strings.Join(model.StackLayers, ", ")))}
}

// unitLayerDiagnostics reports the stack layer and tiers of each local
// functional unit: an unknown value, the layer hardware, and a default tier
// outside its deployableTo.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unitLayerDiagnostics(units []model.FunctionalUnit) []Diagnostic {
	var diags []Diagnostic
	for i, u := range units {
		if local(u.ID) {
			at := valueAt{path: fmt.Sprintf("authoredArchitecture.functionalUnits[%d]", i), owner: fmt.Sprintf("functional unit %q", strings.TrimSpace(u.ID))}
			diags = append(diags, unitValueDiagnostics(at, u)...)
		}
	}
	return diags
}

// unitValueDiagnostics reports the stack layer and tiers of one functional
// unit.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unitValueDiagnostics(at valueAt, u model.FunctionalUnit) []Diagnostic {
	diags := layerFinding(at.field("stackLayer"), u.StackLayer)
	if strings.TrimSpace(u.StackLayer) == model.StackLayerHardware {
		diags = append(diags, deploymentFinding(codeLayerHardwareUnit, at.path+".stackLayer", at.owner+" has the stack layer hardware, which only a hardware item has"))
	}
	for j, t := range u.DeployableTo {
		diags = append(diags, tierFinding(at.field(fmt.Sprintf("deployableTo[%d]", j)), t)...)
	}
	diags = append(diags, tierFinding(at.field("defaultContinuum"), u.DefaultContinuum)...)
	return append(diags, defaultTierDiagnostics(at, u)...)
}

// defaultTierDiagnostics reports a default tier that is not one of the
// tiers the unit can run on.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func defaultTierDiagnostics(at valueAt, u model.FunctionalUnit) []Diagnostic {
	d := strings.TrimSpace(u.DefaultContinuum)
	if d == "" || len(u.DeployableTo) == 0 || deployable(u, d) {
		return nil
	}
	return []Diagnostic{deploymentFinding(codePlacementNotDeployable, at.path+".defaultContinuum",
		fmt.Sprintf("%s runs by default on %q, which is not in its deployableTo (%s)", at.owner, d, quotedList(trimmed(u.DeployableTo))))}
}

// deployable reports whether the unit can run on the tier: it states no
// deployableTo, or the tier is one of them.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func deployable(u model.FunctionalUnit, tier string) bool {
	return len(u.DeployableTo) == 0 || slices.Contains(trimmed(u.DeployableTo), strings.TrimSpace(tier))
}

// quotedList is the values quoted and joined with commas.
// TRLC-LINKS: REQ-EMG-364, REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func quotedList(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, v := range values {
		quoted = append(quoted, strconv.Quote(v))
	}
	return strings.Join(quoted, ", ")
}

// trimmed is the values trimmed.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func trimmed(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strings.TrimSpace(v))
	}
	return out
}

// hostValueDiagnostics reports the tiers of the local deployment targets,
// hardware items and referenced elements and the stack layers of the
// hardware items.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hostValueDiagnostics(a model.AuthoredArchitecture) []Diagnostic {
	diags := targetTierDiagnostics(a.DeploymentTargets)
	for i, h := range a.HardwareItems {
		if local(h.ID) {
			diags = append(diags, hardwareItemValueDiagnostics(fmt.Sprintf("authoredArchitecture.hardwareItems[%d]", i), h)...)
		}
	}
	return append(diags, referencedTierDiagnostics(a.ReferencedElements)...)
}

// targetTierDiagnostics reports the tiers of the local deployment targets.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func targetTierDiagnostics(targets []model.DeploymentTarget) []Diagnostic {
	var diags []Diagnostic
	for i, t := range targets {
		if local(t.ID) {
			at := valueAt{path: fmt.Sprintf("authoredArchitecture.deploymentTargets[%d].continuum", i), owner: fmt.Sprintf("deployment target %q", t.ID)}
			diags = append(diags, tierFinding(at, t.Continuum)...)
		}
	}
	return diags
}

// referencedTierDiagnostics reports the tiers of the local referenced
// elements.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func referencedTierDiagnostics(elements []model.ReferencedElement) []Diagnostic {
	var diags []Diagnostic
	for i, r := range elements {
		if local(r.ID) {
			at := valueAt{path: fmt.Sprintf("authoredArchitecture.referencedElements[%d].continuum", i), owner: fmt.Sprintf("referenced element %q", r.ID)}
			diags = append(diags, referencedTierFinding(at, r.Continuum)...)
		}
	}
	return diags
}

// hardwareItemValueDiagnostics reports the tier and stack layer of a
// hardware item: an unknown value, and a layer above hal.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hardwareItemValueDiagnostics(path string, h model.HardwareItem) []Diagnostic {
	at := valueAt{path: path, owner: fmt.Sprintf("hardware item %q", strings.TrimSpace(h.ID))}
	diags := tierFinding(at.field("continuum"), h.Continuum)
	diags = append(diags, layerFinding(at.field("stackLayer"), h.StackLayer)...)
	if model.StackLayerRank(h.StackLayer) > model.StackLayerRank(model.StackLayerHAL) {
		diags = append(diags, deploymentFinding(codeHardwareItemAboveHAL, path+".stackLayer",
			fmt.Sprintf("%s has the stack layer %q, above hal: a hardware item is hardware or hal", at.owner, strings.TrimSpace(h.StackLayer))))
	}
	return diags
}

// carrierDiagnostics reports each carriedBy entry of a local interface that
// names no hardware interface.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func carrierDiagnostics(a model.AuthoredArchitecture) []Diagnostic {
	carriers := map[string]bool{}
	for _, h := range a.HardwareInterfaces {
		carriers[strings.TrimSpace(h.ID)] = true
	}
	var diags []Diagnostic
	for i, x := range a.Interfaces {
		if local(x.ID) {
			diags = append(diags, interfaceCarrierDiagnostics(i, x, carriers)...)
		}
	}
	return diags
}

// interfaceCarrierDiagnostics reports the carriedBy entries of the i-th
// interface that are not among the carriers.
// TRLC-LINKS: REQ-EMG-364
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func interfaceCarrierDiagnostics(i int, x model.Interface, carriers map[string]bool) []Diagnostic {
	var diags []Diagnostic
	for j, c := range x.CarriedBy {
		if !carriers[strings.TrimSpace(c)] {
			diags = append(diags, deploymentFinding(codeInvalidCarrier, fmt.Sprintf("authoredArchitecture.interfaces[%d].carriedBy[%d]", i, j),
				fmt.Sprintf("interface %q is carried by %q, which is no hardware interface", strings.TrimSpace(x.ID), strings.TrimSpace(c))))
		}
	}
	return diags
}

// variantDiagnostics reports a variant ID given twice and each default
// variant after the first.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func variantDiagnostics(d *model.DeploymentModel) []Diagnostic {
	if d == nil {
		return nil
	}
	var diags []Diagnostic
	seen, defaults := map[string]bool{}, 0
	for i, v := range d.Variants {
		path, id := fmt.Sprintf("authoredArchitecture.deployment.variants[%d]", i), strings.TrimSpace(v.ID)
		if seen[id] {
			diags = append(diags, deploymentFinding(codeVariantDuplicate, path+".id", fmt.Sprintf("deployment variant %q is given twice", id)))
		}
		seen[id] = true
		if v.Default {
			defaults++
		}
		if v.Default && defaults > 1 {
			diags = append(diags, deploymentFinding(codeVariantDefaultMultiple, path+".default", fmt.Sprintf("deployment variant %q is a second default variant", id)))
		}
	}
	return diags
}

// placementIndex holds what a placement may name: the functional units, the
// members of each functional group, and the hosts with their tiers.
type placementIndex struct {
	units   map[string]model.FunctionalUnit
	members map[string][]model.FunctionalUnit
	hosts   map[string]string
}

// newPlacementIndex indexes the units, groups and hosts of the authored
// architecture, composed alias:: entities included.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func newPlacementIndex(a model.AuthoredArchitecture) placementIndex {
	x := placementIndex{units: map[string]model.FunctionalUnit{}, members: map[string][]model.FunctionalUnit{}, hosts: a.HostContinuum()}
	for _, g := range a.FunctionalGroups {
		x.members[strings.TrimSpace(g.ID)] = nil
	}
	for _, u := range a.FunctionalUnits {
		x.units[strings.TrimSpace(u.ID)] = u
		if g := strings.TrimSpace(u.Group); g != "" {
			x.members[g] = append(x.members[g], u)
		}
	}
	return x
}

// covered are the units a placement entry names: the unit, or every unit of
// the group; ok is false when it names neither.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) covered(id string) ([]model.FunctionalUnit, bool) {
	if u, ok := x.units[id]; ok {
		return []model.FunctionalUnit{u}, true
	}
	members, ok := x.members[id]
	return members, ok
}

// placementDiagnostics reports the placements of the deployment that name
// an unknown unit, group or host, and each host whose tier a unit placed on
// it cannot run on; the deployed_to relationships and hosts lists are asked
// for the tier as well.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func placementDiagnostics(a model.AuthoredArchitecture) []Diagnostic {
	x := newPlacementIndex(a)
	var diags []Diagnostic
	for _, line := range a.Deployment.Lines() {
		diags = append(diags, x.lineDiagnostics(line)...)
	}
	diags = append(diags, x.deployedToDiagnostics(a.Mappings)...)
	return append(diags, x.hostsListDiagnostics(a.HardwareItems)...)
}

// deployedToDiagnostics reports each deployed_to relationship that puts a
// unit on a host of a tier the unit cannot run on.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) deployedToDiagnostics(mappings []model.Mapping) []Diagnostic {
	var diags []Diagnostic
	for i, m := range mappings {
		if strings.TrimSpace(m.Type) == "deployed_to" {
			diags = append(diags, x.tierDiagnostics(fmt.Sprintf("authoredArchitecture.mappings[%d].to", i), x.unitList(m.From), m.To)...)
		}
	}
	return diags
}

// hostsListDiagnostics reports each hosts list entry that puts a unit on a
// hardware item of a tier the unit cannot run on.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) hostsListDiagnostics(items []model.HardwareItem) []Diagnostic {
	var diags []Diagnostic
	for i, h := range items {
		for j, unit := range h.Hosts {
			diags = append(diags, x.tierDiagnostics(fmt.Sprintf("authoredArchitecture.hardwareItems[%d].hosts[%d]", i, j), x.unitList(unit), h.ID)...)
		}
	}
	return diags
}

// unitList is the unit of the ID as a list, or none.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) unitList(id string) []model.FunctionalUnit {
	if u, ok := x.units[strings.TrimSpace(id)]; ok {
		return []model.FunctionalUnit{u}
	}
	return nil
}

// lineDiagnostics reports the entries of one placement that name no unit,
// group or host, and the hosts whose tier a covered unit cannot run on.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) lineDiagnostics(line model.PlacementLine) []Diagnostic {
	diags, units := x.placeDiagnostics(line)
	for k, host := range line.Placement.On {
		diags = append(diags, x.hostDiagnostics(fmt.Sprintf("%s.on[%d]", line.Path, k), units, host)...)
	}
	return diags
}

// placeDiagnostics reports the place entries of one placement that name no
// unit or group, and returns the units the others cover. An alias::ID the
// bundle does not have is left to the composition: the composed bundle has
// every unit and group a dependency publishes, and composition reports one
// no publication shows (composition.unpublished_reference), so a bundle
// validated without its composition reports no placement_unknown for it.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) placeDiagnostics(line model.PlacementLine) ([]Diagnostic, []model.FunctionalUnit) {
	var diags []Diagnostic
	var units []model.FunctionalUnit
	for j, id := range line.Placement.Place {
		covered, ok := x.covered(strings.TrimSpace(id))
		if !ok && local(id) {
			diags = append(diags, deploymentFinding(codePlacementUnknown, fmt.Sprintf("%s.place[%d]", line.Path, j),
				fmt.Sprintf("the placement names %q, which is no functional unit or functional group of the model or its composition", strings.TrimSpace(id))))
		}
		units = append(units, covered...)
	}
	return diags, units
}

// hostDiagnostics reports, at path, a host that is no deployment target or
// hardware item, or the units that cannot run on its tier; an alias::ID
// host the bundle does not have is left to the composition, as in
// placeDiagnostics.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) hostDiagnostics(at string, units []model.FunctionalUnit, host string) []Diagnostic {
	if _, ok := x.hosts[strings.TrimSpace(host)]; !ok {
		if !local(host) {
			return nil
		}
		return []Diagnostic{deploymentFinding(codePlacementHostUnknown, at,
			fmt.Sprintf("the placement puts units on %q, which is no deployment target or hardware item of the model or its composition", strings.TrimSpace(host)))}
	}
	return x.tierDiagnostics(at, units, host)
}

// tierDiagnostics reports, at path, the units that cannot run on the tier
// of the host; a host without a tier or a unit without deployableTo is not
// asked.
// TRLC-LINKS: REQ-EMG-366
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (x placementIndex) tierDiagnostics(path string, units []model.FunctionalUnit, host string) []Diagnostic {
	tier := x.hosts[strings.TrimSpace(host)]
	if tier == "" {
		return nil
	}
	var outside []string
	for _, u := range units {
		if !deployable(u, tier) {
			outside = append(outside, strings.TrimSpace(u.ID))
		}
	}
	if len(outside) == 0 {
		return nil
	}
	return []Diagnostic{deploymentFinding(codePlacementNotDeployable, path,
		fmt.Sprintf("%q is on the continuum tier %q, which is not in the deployableTo of %s", strings.TrimSpace(host), tier, quotedList(outside)))}
}

// deploymentRuleDocs describe the deployment codes for the generated
// reference.
var deploymentRuleDocs = []RuleDoc{
	{Code: codeInvalidContinuum, Severity: "error, every tier", At: "`…functionalUnits[i].deployableTo[j]`, `.defaultContinuum`, `…deploymentTargets[i].continuum`, `…hardwareItems[i].continuum`, `…referencedElements[i].continuum`",
		Rule: "a continuum tier that is none of constrained-device, smart-device, on-prem-dc, access-edge, regional-edge and central-dc (the LF Edge continuum, device to data center); a referenced element may also be with-users, for one that runs where its users run (ADR-EMG-335)"},
	{Code: codeInvalidStackLayer, Severity: "error, every tier", At: "`…functionalUnits[i].stackLayer`, `…hardwareItems[i].stackLayer`",
		Rule: "a stack layer that is none of hardware, hal, os, middleware and application (bottom to top; the cloud side reads them as hardware, IaaS, PaaS, services and SaaS) (ADR-EMG-335)"},
	{Code: codeLayerHardwareUnit, Severity: "warning, every tier", At: "`…functionalUnits[i].stackLayer`",
		Rule: "a functional unit with the stack layer hardware: hardware is a hardware item, and the unit that drives it is hal or above (ADR-EMG-335)"},
	{Code: codeHardwareItemAboveHAL, Severity: "warning, every tier", At: "`…hardwareItems[i].stackLayer`",
		Rule: "a hardware item with a stack layer above hal (os, middleware or application): the software it runs is a functional unit placed on it (ADR-EMG-335)"},
	{Code: codeInvalidCarrier, Severity: "error, every tier", At: "`…interfaces[i].carriedBy[j]`",
		Rule: "a carriedBy entry of a software interface that names no hardware interface; a bus or a network link that carries the interface is a hardware interface, a network one with a busType such as ethernet or cellular (ADR-EMG-335)"},
	{Code: codePlacementUnknown, Severity: "error, every tier", At: "`authoredArchitecture.deployment.placements[i].place[j]`, `…variants[i].placements[j].place[k]`",
		Rule: "a placement that names no functional unit or functional group of the model or of its composition (alias::FU-*, alias::FG-* of a composed publication); an alias::ID that no publication of the dependency shows is composition.unpublished_reference instead (ADR-EMG-335)"},
	{Code: codePlacementHostUnknown, Severity: "error, every tier", At: "`authoredArchitecture.deployment.placements[i].on[j]`, `…variants[i].placements[j].on[k]`",
		Rule: "a placement that puts units on an ID that is no deployment target or hardware item of the model or of its composition; an alias::ID that no publication of the dependency shows is composition.unpublished_reference instead (ADR-EMG-335)"},
	{Code: codePlacementNotDeployable, Severity: "warning, every tier", At: "`…placements[i].on[j]`, `…mappings[i].to`, `…hardwareItems[i].hosts[j]`, `…functionalUnits[i].defaultContinuum`",
		Rule: "a unit placed, by a placement, a deployed_to relationship or a hosts list, on a host whose continuum tier is not in the unit's deployableTo, or whose defaultContinuum is not; a unit without deployableTo or a host without a tier is not asked (ADR-EMG-335)"},
	{Code: codeVariantDuplicate, Severity: "error, every tier", At: "`authoredArchitecture.deployment.variants[i].id`",
		Rule: "a deployment variant whose id an earlier variant has (ADR-EMG-335)"},
	{Code: codeVariantDefaultMultiple, Severity: "error, every tier", At: "`authoredArchitecture.deployment.variants[i].default`",
		Rule: "a second deployment variant with default: true; a reader that names no variant gets the one default variant (ADR-EMG-335)"},
}
