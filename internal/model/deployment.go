// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// Where a unit sits and runs (ADR-EMG-335). What is intrinsic to a product
// is on its functional unit: the stack layer (a driver is hal wherever it
// runs), the continuum tiers it can run on (deployableTo) and an optional
// default tier (defaultContinuum). Where a unit is deployed is deployment
// data of the project that deploys it: the tier is on the host (a deployment
// target or hardware item, continuum), and a placement maps units, or every
// unit of a functional group, to hosts. The placements outside a variant
// hold in every variant; a variant (on-prem, cloud) adds its own, which win.
// The deployed_to relationships and the hosts lists of hardware items are
// placements outside a variant as well. A composing project places the
// composed units (alias::FU-*, alias::FG-*) on its own hosts without the
// product changing.

import "strings"

// The continuum tiers of the LF Edge taxonomy (2020), from the device to the
// centralized data center: Constrained Device Edge, Smart Device Edge and
// On-Prem Data Center Edge on the user side of the last mile, Access Edge
// and Regional Edge on the service provider side, then past the internet
// edge the Centralized Data Centers.
const (
	ContinuumConstrainedDevice = "constrained-device"
	ContinuumSmartDevice       = "smart-device"
	ContinuumOnPremDC          = "on-prem-dc"
	ContinuumAccessEdge        = "access-edge"
	ContinuumRegionalEdge      = "regional-edge"
	ContinuumCentralDC         = "central-dc"
	// ContinuumWithUsers is where a referenced element runs that runs where
	// its users run, such as a library or SDK; only a referenced element
	// takes it.
	ContinuumWithUsers = "with-users"
)

// ContinuumTiers are the continuum tiers in order, device to data center.
var ContinuumTiers = []string{
	ContinuumConstrainedDevice, ContinuumSmartDevice, ContinuumOnPremDC,
	ContinuumAccessEdge, ContinuumRegionalEdge, ContinuumCentralDC,
}

// The stack layers, bottom to top. The cloud side reads them as hardware,
// infrastructure (IaaS), platform (PaaS), services and applications (SaaS).
const (
	StackLayerHardware    = "hardware"
	StackLayerHAL         = "hal"
	StackLayerOS          = "os"
	StackLayerMiddleware  = "middleware"
	StackLayerApplication = "application"
)

// StackLayers are the stack layers in order, bottom to top.
var StackLayers = []string{StackLayerHardware, StackLayerHAL, StackLayerOS, StackLayerMiddleware, StackLayerApplication}

// IsContinuumTier reports whether the trimmed value is a continuum tier.
// TRLC-LINKS: REQ-EMG-364
func IsContinuumTier(v string) bool {
	return indexOf(ContinuumTiers, strings.TrimSpace(v)) >= 0
}

// StackLayerRank is the place of a stack layer from the bottom (0 hardware)
// or -1 for a value that is no stack layer.
// TRLC-LINKS: REQ-EMG-364
func StackLayerRank(v string) int {
	return indexOf(StackLayers, strings.TrimSpace(v))
}

// indexOf is the index of v in list, or -1.
// TRLC-LINKS: REQ-EMG-364
func indexOf(list []string, v string) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return -1
}

// DeploymentModel is the deployment of a project: the placements that hold
// in every variant and the named variants with their own.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type DeploymentModel struct {
	Placements []Placement         `yaml:"placements,omitempty" json:"placements,omitempty"`
	Variants   []DeploymentVariant `yaml:"variants,omitempty" json:"variants,omitempty"`
}

// DeploymentVariant is a named deployment of a project, such as on-prem or
// cloud, with its placements; Default marks the variant a reader gets when
// it names none.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type DeploymentVariant struct {
	ID          string      `yaml:"id" json:"id"`
	Title       string      `yaml:"title,omitempty" json:"title,omitempty"`
	Description string      `yaml:"description,omitempty" json:"description,omitempty"`
	Default     bool        `yaml:"default,omitempty" json:"default,omitempty"`
	Placements  []Placement `yaml:"placements,omitempty" json:"placements,omitempty"`
}

// Placement puts the units it names on the hosts of On: Place names
// functional units or functional groups (every unit of the group), local or
// alias::, and On deployment targets or hardware items. Each takes one ID or
// a list.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-365
type Placement struct {
	Place RefList `yaml:"place" json:"place"`
	On    RefList `yaml:"on" json:"on"`
}
