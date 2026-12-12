// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"slices"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/model"
)

// simulatorKind is the kind of the code items of the board simulators.
const simulatorKind = "simulator"

// The status of a simulator row: it covers board parts, or none.
const (
	SimulatorCovering = "covering"
	SimulatorNone     = "none"
)

// SimulatorRow is the trace of one board simulator (ADR-EMG-329 to
// ADR-EMG-331): its board, level and source, the unit of an in-project
// simulator or the pinned tool and configuration of an external one, the
// references and PART records of the board parts it covers and where its
// coverage is recorded (the ENGMODEL-SIMULATES markers of its code, or its
// configuration file).
type SimulatorRow struct {
	ID     string    `json:"id"`
	Name   string    `json:"name,omitempty"`
	Board  string    `json:"board"`
	Kind   string    `json:"kind"`
	Source string    `json:"source"`
	Unit   string    `json:"unit,omitempty"`
	Tool   string    `json:"tool,omitempty"`
	Config string    `json:"config,omitempty"`
	Covers []string  `json:"covers,omitempty"`
	Parts  []string  `json:"parts,omitempty"`
	Code   []CodeRef `json:"code,omitempty"`
	Status string    `json:"status"`
}

// simulatorRows are the rows of the board simulators of a model with an
// electronics document, in model order; none without one.
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
func simulatorRows(bundle model.Bundle, code []codescan.CodeItem) []SimulatorRow {
	if !bundle.Sources.Has("electronics") {
		return nil
	}
	var rows []SimulatorRow
	for _, sim := range bundle.Electronics.Electronics.Simulators {
		rows = append(rows, simulatorRow(sim, code))
	}
	return rows
}

// simulatorRow is the row of one simulator with its code items.
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func simulatorRow(sim model.BoardSimulator, code []codescan.CodeItem) SimulatorRow {
	row := SimulatorRow{ID: sim.ID, Name: sim.Name, Board: strings.TrimSpace(sim.Board), Kind: sim.Kind, Source: sim.Source,
		Unit: strings.TrimSpace(sim.Unit), Tool: toolText(sim.Tool), Config: strings.TrimSpace(sim.Config)}
	for _, it := range code {
		if it.Kind != simulatorKind || it.Element != sim.ID {
			continue
		}
		row.Code = append(row.Code, codeRefOf(it))
		row.Covers = append(row.Covers, it.Simulates...)
		row.Parts = append(row.Parts, partLinks(it.ModelLinks)...)
	}
	row.Covers, row.Parts = sortedUnique(row.Covers), sortedUnique(row.Parts)
	row.Status = SimulatorNone
	if len(row.Covers) > 0 {
		row.Status = SimulatorCovering
	}
	return row
}

// partLinks are the PART-* records among the model links of a code item.
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func partLinks(links []string) []string {
	var out []string
	for _, link := range links {
		if strings.HasPrefix(link, "PART-") {
			out = append(out, link)
		}
	}
	return out
}

// toolText is name@version of a tool, or "".
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func toolText(t *model.SimulatorTool) string {
	if t == nil {
		return ""
	}
	if v := strings.TrimSpace(t.Version); v != "" {
		return strings.TrimSpace(t.Name) + "@" + v
	}
	return strings.TrimSpace(t.Name)
}

// sortedUnique is the sorted distinct values.
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func sortedUnique(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
