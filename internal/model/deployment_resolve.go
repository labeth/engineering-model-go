// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"strings"
)

// The sources of a unit's placement (ADR-EMG-335): a placement of the
// project puts it on hosts, else the product's defaultContinuum gives its
// tier, else nothing does.
const (
	PlacementSourcePlacement = "placement"
	PlacementSourceDefault   = "default"
	PlacementSourceNone      = "none"
)

// deploymentPath is the path of the deployment in diagnostics.
const deploymentPath = "authoredArchitecture.deployment"

// UnitPlacement is where one functional unit runs in a variant: its hosts
// with their continuum tiers, the distinct tiers, the source and the paths
// of the placements that gave them. Variant is the variant whose placement
// applies, "" for a placement outside a variant.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type UnitPlacement struct {
	Unit      string       `json:"unit"`
	Hosts     []PlacedHost `json:"hosts,omitempty"`
	Continuum []string     `json:"continuum,omitempty"`
	Source    string       `json:"source"`
	Variant   string       `json:"variant,omitempty"`
	At        []string     `json:"at,omitempty"`
}

// PlacedHost is a host of a unit, a deployment target or hardware item, and
// its continuum tier ("" when the host states none).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type PlacedHost struct {
	ID        string `json:"id"`
	Continuum string `json:"continuum,omitempty"`
}

// PlacementLine is one placement of a deployment with its path and the
// variant it belongs to ("" outside a variant).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type PlacementLine struct {
	Path      string
	Variant   string
	Placement Placement
}

// Lines are the placements of the deployment, outside a variant first, then
// those of each variant in order.
// TRLC-LINKS: REQ-EMG-365
func (d *DeploymentModel) Lines() []PlacementLine {
	if d == nil {
		return nil
	}
	var out []PlacementLine
	for i, p := range d.Placements {
		out = append(out, PlacementLine{Path: fmt.Sprintf("%s.placements[%d]", deploymentPath, i), Placement: p})
	}
	for i, v := range d.Variants {
		for j, p := range v.Placements {
			out = append(out, PlacementLine{Path: fmt.Sprintf("%s.variants[%d].placements[%d]", deploymentPath, i, j), Variant: strings.TrimSpace(v.ID), Placement: p})
		}
	}
	return out
}

// DefaultVariant is the ID of the variant marked default, the first one if
// several are, or "".
// TRLC-LINKS: REQ-EMG-365
func (d *DeploymentModel) DefaultVariant() string {
	if d == nil {
		return ""
	}
	for _, v := range d.Variants {
		if v.Default {
			return strings.TrimSpace(v.ID)
		}
	}
	return ""
}

// hasVariant reports whether the deployment names the variant.
// TRLC-LINKS: REQ-EMG-365
func (d *DeploymentModel) hasVariant(id string) bool {
	if d == nil {
		return false
	}
	for _, v := range d.Variants {
		if strings.TrimSpace(v.ID) == id {
			return true
		}
	}
	return false
}

// HostContinuum maps each deployment target and hardware item to its
// trimmed continuum tier ("" when it states none).
// TRLC-LINKS: REQ-EMG-365
func (a AuthoredArchitecture) HostContinuum() map[string]string {
	out := map[string]string{}
	for _, t := range a.DeploymentTargets {
		out[strings.TrimSpace(t.ID)] = strings.TrimSpace(t.Continuum)
	}
	for _, h := range a.HardwareItems {
		out[strings.TrimSpace(h.ID)] = strings.TrimSpace(h.Continuum)
	}
	return out
}

// Placements answers, for the variant ("" for the default variant, or the
// placements outside a variant when none is default), where each functional
// unit runs (ADR-EMG-335), in the order of the units. For a unit the first
// of these that puts it on a host wins: a placement of the variant that
// names the unit, one of the variant that names its group, a placement
// outside a variant, a deployed_to relationship or a hosts list that names
// the unit, a placement outside a variant that names its group. Without
// one, its defaultContinuum is the source default, else none. A variant the
// deployment does not have is an error.
// TRLC-LINKS: REQ-EMG-365
func (a AuthoredArchitecture) Placements(variant string) ([]UnitPlacement, error) {
	variant = strings.TrimSpace(variant)
	if variant == "" {
		variant = a.Deployment.DefaultVariant()
	} else if !a.Deployment.hasVariant(variant) {
		return nil, fmt.Errorf("the deployment has no variant %q", variant)
	}
	r := newPlacementResolver(a, variant)
	out := make([]UnitPlacement, 0, len(a.FunctionalUnits))
	for _, u := range a.FunctionalUnits {
		out = append(out, r.place(u))
	}
	return out, nil
}

// placementResolver resolves the placement of units in one variant. It
// indexes the placements, deployed_to relationships and hosts lists once,
// so resolving every unit reads each of them once.
type placementResolver struct {
	variant string
	hosts   map[string]string
	// named holds the placements by variant ("" outside a variant) and the
	// ID a place entry names.
	named map[string][]PlacementLine
	// base holds, by unit, the hosts its deployed_to relationships and the
	// hosts lists of hardware items put it on.
	base map[string][]placedBy
}

// placedBy is a host a relationship or hosts list puts a unit on, and the
// path of that relationship or list.
type placedBy struct {
	at   string
	host string
}

// newPlacementResolver indexes the architecture for resolving the variant.
// TRLC-LINKS: REQ-EMG-365
func newPlacementResolver(a AuthoredArchitecture, variant string) placementResolver {
	r := placementResolver{variant: variant, hosts: a.HostContinuum(), named: map[string][]PlacementLine{}, base: map[string][]placedBy{}}
	for _, line := range a.Deployment.Lines() {
		for _, id := range trimmedAll(line.Placement.Place) {
			key := namedKey(line.Variant, id)
			r.named[key] = append(r.named[key], line)
		}
	}
	r.indexDeployedTo(a.Mappings)
	r.indexHostsLists(a.HardwareItems)
	return r
}

// namedKey is the key of the placements of a variant that name an ID.
// TRLC-LINKS: REQ-EMG-365
func namedKey(variant, id string) string {
	return variant + "\x00" + id
}

// indexDeployedTo indexes the targets of the deployed_to relationships by
// the unit they deploy.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) indexDeployedTo(mappings []Mapping) {
	for i, m := range mappings {
		if strings.TrimSpace(m.Type) == "deployed_to" {
			unit := strings.TrimSpace(m.From)
			r.base[unit] = append(r.base[unit], placedBy{at: fmt.Sprintf("authoredArchitecture.mappings[%d]", i), host: m.To})
		}
	}
}

// indexHostsLists indexes the hardware items by the units their hosts list
// names.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) indexHostsLists(items []HardwareItem) {
	for i, h := range items {
		for _, unit := range trimmedAll(h.Hosts) {
			r.base[unit] = append(r.base[unit], placedBy{at: fmt.Sprintf("authoredArchitecture.hardwareItems[%d].hosts", i), host: h.ID})
		}
	}
}

// placementLevel is what one level of precedence puts a unit on.
type placementLevel struct {
	hosts []string
	at    []string
}

// add records the hosts of a placement and its path, once each.
// TRLC-LINKS: REQ-EMG-365
func (l *placementLevel) add(at string, hosts ...string) {
	for _, h := range hosts {
		if h = strings.TrimSpace(h); h != "" && indexOf(l.hosts, h) < 0 {
			l.hosts = append(l.hosts, h)
		}
	}
	if indexOf(l.at, at) < 0 {
		l.at = append(l.at, at)
	}
}

// place resolves the placement of one unit.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) place(u FunctionalUnit) UnitPlacement {
	unit := strings.TrimSpace(u.ID)
	if p, ok := r.firstPlaced(unit, r.levels(unit, strings.TrimSpace(u.Group))); ok {
		return p
	}
	if d := strings.TrimSpace(u.DefaultContinuum); d != "" {
		return UnitPlacement{Unit: unit, Continuum: []string{d}, Source: PlacementSourceDefault}
	}
	return UnitPlacement{Unit: unit, Source: PlacementSourceNone}
}

// variantLevel is one level of precedence and the variant it belongs to.
type variantLevel struct {
	level   placementLevel
	variant string
}

// levels is the precedence of placement levels for a unit, highest first:
// the variant's unit and group placements when a variant is resolved, then
// what puts the unit on a host outside a variant and the group placements.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) levels(unit, group string) []variantLevel {
	var out []variantLevel
	if r.variant != "" {
		out = append(out,
			variantLevel{r.lines(r.variant, unit), r.variant},
			variantLevel{r.lines(r.variant, group), r.variant})
	}
	return append(out, variantLevel{r.baseUnit(unit), ""}, variantLevel{r.lines("", group), ""})
}

// firstPlaced is the placement of the first level that has a host.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) firstPlaced(unit string, levels []variantLevel) (UnitPlacement, bool) {
	for _, l := range levels {
		if len(l.level.hosts) > 0 {
			return r.placed(unit, l.level, l.variant), true
		}
	}
	return UnitPlacement{}, false
}

// placed is the placement of a unit on the hosts of a level.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) placed(unit string, l placementLevel, variant string) UnitPlacement {
	p := UnitPlacement{Unit: unit, Source: PlacementSourcePlacement, Variant: variant, At: l.at}
	for _, h := range l.hosts {
		c := r.hosts[h]
		p.Hosts = append(p.Hosts, PlacedHost{ID: h, Continuum: c})
		if c != "" && indexOf(p.Continuum, c) < 0 {
			p.Continuum = append(p.Continuum, c)
		}
	}
	return p
}

// lines collects the placements of a variant ("" outside a variant) that
// name the ID; a blank ID collects nothing.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) lines(variant, id string) placementLevel {
	var l placementLevel
	if id == "" {
		return l
	}
	for _, line := range r.named[namedKey(variant, id)] {
		l.add(line.Path, line.Placement.On...)
	}
	return l
}

// baseUnit collects what puts the unit on a host outside a variant: the
// placements that name it, its deployed_to relationships and the hosts
// lists of hardware items.
// TRLC-LINKS: REQ-EMG-365
func (r placementResolver) baseUnit(unit string) placementLevel {
	l := r.lines("", unit)
	for _, b := range r.base[unit] {
		l.add(b.at, b.host)
	}
	return l
}

// Names reports whether the placement names the ID in place.
// TRLC-LINKS: REQ-EMG-365
func (p Placement) Names(id string) bool {
	return indexOf(trimmedAll(p.Place), strings.TrimSpace(id)) >= 0
}

// trimmedAll is the values trimmed.
// TRLC-LINKS: REQ-EMG-365
func trimmedAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strings.TrimSpace(v))
	}
	return out
}
