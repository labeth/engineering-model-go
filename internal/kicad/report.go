// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

// The machine outputs of kicad-cli the checks read besides the netlist
// (ADR-EMG-323): the JSON report of ERC and DRC (kicad-cli sch erc and pcb
// drc --format json, DRC with --schematic-parity) and the project file
// (.kicad_pro, JSON) with its net classes and their patterns.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
)

// Violation is one item of a KiCad report: its type (clearance,
// unconnected_items, missing_footprint, ...), severity, description, the
// descriptions of the items it names and the list it came from
// (violations, unconnected_items or schematic_parity).
type Violation struct {
	Type        string `json:"type"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Items       []struct {
		Description string `json:"description"`
	} `json:"items"`
	List string `json:"-"`
}

// The lists of a report a violation comes from.
const (
	ListViolations  = "violations"
	ListUnconnected = "unconnected_items"
	ListParity      = "schematic_parity"
)

// Report is a KiCad ERC or DRC JSON report.
type Report struct {
	Source  string `json:"source"`
	Version string `json:"kicad_version"`
	Sheets  []struct {
		Violations []Violation `json:"violations"`
	} `json:"sheets"`
	Violations  []Violation `json:"violations"`
	Unconnected []Violation `json:"unconnected_items"`
	Parity      []Violation `json:"schematic_parity"`
}

// ReadReport reads a kicad-cli JSON report inside tree within the limits.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadReport(tree, abs string) (*Report, error) {
	data, err := ReadBounded(tree, abs)
	if err != nil {
		return nil, err
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(abs), err)
	}
	return &r, nil
}

// All are the violations of every list and sheet, each with its list.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *Report) All() []Violation {
	var out []Violation
	add := func(list string, vs []Violation) {
		for _, v := range vs {
			v.List = list
			out = append(out, v)
		}
	}
	add(ListViolations, r.Violations)
	for _, s := range r.Sheets {
		add(ListViolations, s.Violations)
	}
	add(ListUnconnected, r.Unconnected)
	add(ListParity, r.Parity)
	return out
}

// Text is the description of a violation with the descriptions of its
// items.
// TRLC-LINKS: REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v Violation) Text() string {
	text := v.Description
	for _, it := range v.Items {
		text += "; " + it.Description
	}
	return text
}

// NetClass is one net class of a project file: its name and the defaults
// it gives the nets of the class, in millimetres.
type NetClass struct {
	Name        string  `json:"name"`
	TrackWidth  float64 `json:"track_width"`
	Clearance   float64 `json:"clearance"`
	DiffPairGap float64 `json:"diff_pair_gap"`
}

// NetClassPattern assigns the nets that match a wildcard pattern to a
// class.
type NetClassPattern struct {
	NetClass string `json:"netclass"`
	Pattern  string `json:"pattern"`
}

// Project is the part of a .kicad_pro the checks read: the net classes,
// their patterns and the text variables.
type Project struct {
	NetSettings struct {
		Classes  []NetClass        `json:"classes"`
		Patterns []NetClassPattern `json:"netclass_patterns"`
	} `json:"net_settings"`
	TextVariables map[string]string `json:"text_variables"`
}

// ReadProject reads a .kicad_pro inside tree within the limits.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadProject(tree, abs string) (*Project, error) {
	data, err := ReadBounded(tree, abs)
	if err != nil {
		return nil, err
	}
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(abs), err)
	}
	return &p, nil
}

// Class is the net class of the name.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *Project) Class(name string) (NetClass, bool) {
	for _, c := range p.NetSettings.Classes {
		if c.Name == name {
			return c, true
		}
	}
	return NetClass{}, false
}

// PatternsOf are the patterns that assign nets to a class.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *Project) PatternsOf(class string) []string {
	var out []string
	for _, pat := range p.NetSettings.Patterns {
		if pat.NetClass == class {
			out = append(out, pat.Pattern)
		}
	}
	return out
}
