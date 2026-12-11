// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// The kinds of the hardware trace items.
const (
	KindSheet  = "kicad_sheet"
	KindSymbol = "kicad_symbol"
)

// TraceItem is a piece of the board the trace counts like a code item: the
// sheets of a block that has parts implement the requirements allocated to
// the block, and a symbol implements its EM_REQ requirements and links its
// block, interfaces and part. Source is file:line, model relative.
type TraceItem struct {
	Element    string
	Kind       string
	Source     string
	Implements []string
	ModelLinks []string
}

// TraceItems are the hardware trace items of a scan.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-322
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FU-ALLOCATION-TRACE
func TraceItems(b model.Bundle, r Result) []TraceItem {
	allocated := allocations(b)
	connectors := portInterfaces(b)
	known := validKinds(b)
	var out []TraceItem
	for _, board := range r.Boards {
		out = append(out, sheetItems(board, allocated)...)
		out = append(out, symbolItems(board, connectors, known)...)
	}
	return out
}

// validKinds is the set of the IDs a link of a trace item may name.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func validKinds(b model.Bundle) map[string]string {
	return newIndex(b).kinds
}

// allocations maps each block to the requirements allocated to it: its
// requirements and the requirements that apply to it.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func allocations(b model.Bundle) map[string][]string {
	out := map[string][]string{}
	for _, blk := range b.Electronics.Electronics.Blocks {
		out[blk.ID] = append(out[blk.ID], blk.Requirements...)
	}
	for _, r := range b.Requirements.Requirements {
		allocate(out, r.ID, r.AppliesTo)
	}
	return out
}

// allocate adds a requirement to each block it applies to.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func allocate(out map[string][]string, req string, appliesTo []string) {
	for _, target := range appliesTo {
		id := strings.TrimSpace(target)
		if _, ok := out[id]; ok {
			out[id] = append(out[id], req)
		}
	}
}

// portInterfaces maps each connector reference to the interfaces of the
// ports on it.
// TRLC-LINKS: REQ-EMG-322
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func portInterfaces(b model.Bundle) map[string][]string {
	out := map[string][]string{}
	for _, p := range b.Electronics.Electronics.Ports {
		ref := strings.TrimSpace(p.Connector)
		out[ref] = append(out[ref], strings.TrimSpace(p.Interface))
	}
	return out
}

// sheetItems are the sheet items of the blocks of a board that have a
// part: one per block, at its first sheet.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func sheetItems(board BoardScan, allocated map[string][]string) []TraceItem {
	parts := map[string]int{}
	for _, block := range board.SymbolBlock {
		parts[block]++
	}
	var out []TraceItem
	seen := map[string]bool{}
	for _, s := range board.Schematic.Sheets {
		block := board.SheetBlock[s.Path]
		if block == "" || parts[block] == 0 || seen[block] {
			continue
		}
		seen[block] = true
		out = append(out, TraceItem{Element: block + " " + s.Path, Kind: KindSheet, Source: s.Source,
			Implements: uniqueSorted(allocated[block]), ModelLinks: []string{block}})
	}
	return out
}

// symbolItems are the items of the symbols with a marker or a port.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-322
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func symbolItems(board BoardScan, connectors map[string][]string, known map[string]string) []TraceItem {
	var out []TraceItem
	for _, s := range board.Schematic.Symbols {
		if s.Power {
			continue
		}
		links := append(splitList(s.Properties[PropInterface]), connectors[s.Reference]...)
		links = append(links, splitList(s.Properties[PropPart])...)
		reqs := splitList(s.Properties[PropRequirement])
		if len(links)+len(reqs) == 0 {
			continue
		}
		links = append(links, board.SymbolBlock[s.Reference])
		out = append(out, TraceItem{Element: s.Reference, Kind: KindSymbol, Source: s.Source,
			Implements: uniqueSorted(only(reqs, known, "requirement")), ModelLinks: uniqueSorted(only(links, known, ""))})
	}
	return out
}

// only keeps the IDs the model defines, of the kind when one is given.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func only(ids []string, known map[string]string, kind string) []string {
	var out []string
	for _, id := range ids {
		if k, ok := known[id]; ok && (kind == "" || k == kind) {
			out = append(out, id)
		}
	}
	return out
}

// uniqueSorted is the sorted distinct non-empty values.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if v = strings.TrimSpace(v); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

// Verification is an electronics verification as the trace sees it.
// Status is the result the engine decides for erc, drc and netlist
// (pass, fail, not-run); for the other kinds it is empty and the evidence
// file holds the results.
type Verification struct {
	model.ElectronicsVerification
	Method string
	Status string
}

// Verifications are the verifications of the electronics document with
// the results the engine decides from the scan and the KiCad reports.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FU-ALLOCATION-TRACE
func Verifications(b model.Bundle, r Result) []Verification {
	root := filepath.Dir(b.ManifestPath)
	var out []Verification
	for _, v := range b.Electronics.Electronics.Verifications {
		out = append(out, Verification{ElectronicsVerification: v, Method: verificationMethod(v.Kind), Status: decidedStatus(root, v, r)})
	}
	return out
}

// verificationMethod is analysis for the checks of the design (erc, drc,
// netlist, simulation) and empty (test) for a test or an inspection.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func verificationMethod(kind string) string {
	switch kind {
	case "erc", "drc", "netlist", "simulation":
		return "analysis"
	}
	return ""
}

// decidedStatus is the result the engine decides for a verification, or
// "" when the evidence file holds it.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func decidedStatus(root string, v model.ElectronicsVerification, r Result) string {
	switch v.Kind {
	case "erc", "drc":
		return reportStatus(root, v.Evidence)
	case "netlist":
		return netlistStatus(v, r)
	}
	return ""
}

// netlistStatus is pass when the board of the verification (the only one,
// when it names none) has a netlist and its checks found no error.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func netlistStatus(v model.ElectronicsVerification, r Result) string {
	for _, board := range r.Boards {
		if board.Board.ID != strings.TrimSpace(v.Board) && !(v.Board == "" && len(r.Boards) == 1) {
			continue
		}
		switch {
		case board.Netlist == nil:
			return "not-run"
		case board.Errors > 0:
			return "fail"
		}
		return "pass"
	}
	return "not-run"
}

// kicadReport is the part of a kicad-cli ERC or DRC JSON report the result
// needs: the violations of each sheet (ERC) or of the board (DRC).
type kicadReport struct {
	Sheets []struct {
		Violations []kicadViolation `json:"violations"`
	} `json:"sheets"`
	Violations  []kicadViolation `json:"violations"`
	Unconnected []kicadViolation `json:"unconnected_items"`
	Parity      []kicadViolation `json:"schematic_parity"`
}

// kicadViolation is one violation of a report.
type kicadViolation struct {
	Severity string `json:"severity"`
}

// reportStatus is pass for a kicad-cli report without a violation of
// severity error, fail with one and not-run without a readable report.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func reportStatus(root, evidence string) string {
	if strings.TrimSpace(evidence) == "" {
		return "not-run"
	}
	data, err := kicad.ReadBounded(root, filepath.Join(root, filepath.FromSlash(evidence)))
	var rep kicadReport
	if err != nil || json.Unmarshal(data, &rep) != nil {
		return "not-run"
	}
	all := append(append(append([]kicadViolation(nil), rep.Violations...), rep.Unconnected...), rep.Parity...)
	for _, s := range rep.Sheets {
		all = append(all, s.Violations...)
	}
	for _, v := range all {
		if v.Severity == "error" {
			return "fail"
		}
	}
	return "pass"
}
