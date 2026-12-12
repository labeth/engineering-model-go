// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"strings"
)

// Requirement kinds (ADR-EMG-275): what property a requirement states beyond
// the shape of its EARS sentence. The EARS text stays the human-readable
// source; Requirement.Kind says how the engine checks it. An empty kind is
// RequirementKindReaction.
const (
	// RequirementKindReaction is one reaction (While, When, If, Where and a
	// response): a machine transition or an appliesTo element models it.
	RequirementKindReaction = "reaction"
	// RequirementKindInvariant holds in every state (always, never): a
	// machine invariant that lists the requirement models it.
	RequirementKindInvariant = "invariant"
	// RequirementKindBoundedResponse is a response within a bound
	// (Requirement.Deadline) counted on a machine variable.
	RequirementKindBoundedResponse = "bounded-response"
	// RequirementKindLiveness is a response that eventually happens; a
	// temporal property, checked in verify mode only.
	RequirementKindLiveness = "liveness"
	// RequirementKindRelational relates two runs (same inputs, same output):
	// no single machine models it, so it is verified by the evidence of
	// Requirement.Evidence.
	RequirementKindRelational = "relational"
	// RequirementKindParametric bounds a quantity (a voltage, a current, a
	// temperature) with limits, Requirement.Quantity (ADR-EMG-310): no
	// machine models it; analysis, simulation or test verifies it.
	RequirementKindParametric = "parametric"
)

// RequirementKinds are the values of Requirement.Kind, the default first.
var RequirementKinds = []string{
	RequirementKindReaction, RequirementKindInvariant, RequirementKindBoundedResponse,
	RequirementKindLiveness, RequirementKindRelational, RequirementKindParametric,
}

// Requirement evidence kinds (Requirement.Evidence): where the engine looks
// for the verification of a requirement that no machine models.
const (
	RequirementEvidenceTest                  = "test"
	RequirementEvidenceTranslationValidation = "translation-validation"
	RequirementEvidenceAnalysis              = "analysis"
)

// RequirementEvidenceKinds are the values of Requirement.Evidence.
var RequirementEvidenceKinds = []string{
	RequirementEvidenceTest, RequirementEvidenceTranslationValidation, RequirementEvidenceAnalysis,
}

// RequirementDeadline is the bound of a bounded-response requirement: the
// response holds within Bound Units, counted on the machine variable Clock.
// Unit is a catalog term ID (for example TERM-SAMPLE-PERIOD); Clock is a
// machine variable written MACHINE-ID.variable, or the bare variable name
// when exactly one local machine declares it (ResolveMachineVariable).
// TRLC-LINKS: REQ-EMG-275
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RequirementDeadline struct {
	Bound float64 `yaml:"bound" json:"bound"`
	Unit  string  `yaml:"unit" json:"unit"`
	Clock string  `yaml:"clock" json:"clock"`
}

// String renders the deadline for a reader: "within 1 TERM-SAMPLE-PERIOD,
// clock SM-AUDIO.cycles".
// TRLC-LINKS: REQ-EMG-278
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (d RequirementDeadline) String() string {
	out := "within " + strings.TrimSpace(fmt.Sprintf("%g %s", d.Bound, strings.TrimSpace(d.Unit)))
	if clock := strings.TrimSpace(d.Clock); clock != "" {
		out += ", clock " + clock
	}
	return out
}

// RequirementKindOf returns the kind of a requirement: its trimmed Kind, or
// RequirementKindReaction when it has none. An unknown kind is returned as
// written (requirement.kind_unknown reports it).
// TRLC-LINKS: REQ-EMG-275, REQ-EMG-276
// ENGMODEL-LINKS: FU-MODEL-LOADER
func RequirementKindOf(r Requirement) string {
	if kind := strings.TrimSpace(r.Kind); kind != "" {
		return kind
	}
	return RequirementKindReaction
}

// KnownRequirementKind reports whether kind is one of RequirementKinds.
// TRLC-LINKS: REQ-EMG-275
// ENGMODEL-LINKS: FU-MODEL-LOADER
func KnownRequirementKind(kind string) bool {
	for _, k := range RequirementKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// MachineVariableRef is a machine variable that a reference resolves to.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type MachineVariableRef struct {
	Machine  string
	Variable MachineVariable
}

// ResolveMachineVariable resolves a machine variable reference among the
// machines: MACHINE-ID.variable names the variable of that machine, and a bare
// variable name the variable of the one machine that declares it. It returns
// an error that says why a reference does not resolve: an unknown machine, an
// unknown variable, or a bare name that several machines declare.
// TRLC-LINKS: REQ-EMG-275
// ENGMODEL-LINKS: FU-MODEL-LOADER
func ResolveMachineVariable(machines []Machine, ref string) (MachineVariableRef, error) {
	ref = strings.TrimSpace(ref)
	if machineID, name, qualified := strings.Cut(ref, "."); qualified {
		return qualifiedMachineVariable(machines, machineID, name)
	}
	var found []MachineVariableRef
	for _, m := range machines {
		if v, ok := variableOfMachine(m, ref); ok {
			found = append(found, MachineVariableRef{Machine: strings.TrimSpace(m.ID), Variable: v})
		}
	}
	switch len(found) {
	case 0:
		return MachineVariableRef{}, fmt.Errorf("no machine declares a variable %q", ref)
	case 1:
		return found[0], nil
	}
	return MachineVariableRef{}, fmt.Errorf("%d machines declare a variable %q; write MACHINE-ID.%s", len(found), ref, ref)
}

// qualifiedMachineVariable resolves the variable name of the machine machineID.
// TRLC-LINKS: REQ-EMG-275
func qualifiedMachineVariable(machines []Machine, machineID, name string) (MachineVariableRef, error) {
	for _, m := range machines {
		if strings.TrimSpace(m.ID) != machineID {
			continue
		}
		if v, ok := variableOfMachine(m, name); ok {
			return MachineVariableRef{Machine: machineID, Variable: v}, nil
		}
		return MachineVariableRef{}, fmt.Errorf("machine %s declares no variable %q", machineID, name)
	}
	return MachineVariableRef{}, fmt.Errorf("no machine %s", machineID)
}

// variableOfMachine returns the variable of a machine with the name.
// TRLC-LINKS: REQ-EMG-275
func variableOfMachine(m Machine, name string) (MachineVariable, bool) {
	for _, v := range m.Variables {
		if strings.TrimSpace(v.Name) == name {
			return v, true
		}
	}
	return MachineVariable{}, false
}
