// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

// The KiCad sources of the electronics document (ADR-EMG-310) as
// implementation and verification evidence beside the source code: the
// scan of internal/electronics gives the sheets of the blocks that have
// parts (implementing the requirements allocated to the blocks) and the
// marked symbols as code items of kind kicad_sheet and kicad_symbol, its
// findings as diagnostics, and the verifications of the document as
// verification checks.

import (
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/textutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// IsHardwareItem reports whether a code item is a KiCad sheet, symbol or
// layout rule.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-322, REQ-EMG-335
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func IsHardwareItem(it CodeItem) bool {
	switch it.Kind {
	case electronics.KindSheet, electronics.KindSymbol, electronics.KindRule:
		return true
	}
	return false
}

// electronicsCodeItems scans the KiCad sources of the bundle: the hardware
// code items, the simulator items of the markers of the code and of the
// external simulators, and the findings of the checks.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-320, REQ-EMG-340, REQ-EMG-343
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func electronicsCodeItems(bundle model.Bundle, markers []electronics.SimulatorMarker) ([]CodeItem, []validate.Diagnostic) {
	if !bundle.Sources.Has("electronics") {
		return nil, nil
	}
	result := electronics.Scan(bundle)
	baseDir := ModelRootDir(bundle)
	var items []CodeItem
	for _, t := range electronics.TraceItems(bundle, result) {
		items = append(items, traceCodeItem(baseDir, t))
	}
	simDiags, simulators := electronics.CheckSimulators(bundle, result, markers)
	for _, t := range simulators {
		item := traceCodeItem(baseDir, t.TraceItem)
		item.Simulates = t.Covers
		items = append(items, item)
	}
	return items, append(result.Diagnostics, simDiags...)
}

// traceCodeItem is the code item of a hardware or simulator trace item.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-343
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func traceCodeItem(baseDir string, t electronics.TraceItem) CodeItem {
	path, _ := SplitSourceLine(t.Source)
	return CodeItem{
		Element: t.Element, Kind: t.Kind, Source: t.Source, AbsPath: filepath.Join(baseDir, filepath.FromSlash(path)),
		EvidencePath: path, Implements: t.Implements, ModelLinks: t.ModelLinks,
	}
}

// electronicsChecks are the verification checks of the electronics
// document: a check per verification, with the result the engine decides
// (erc, drc, netlist) or the results of its evidence file.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func electronicsChecks(bundle model.Bundle) []VerificationCheck {
	if !bundle.Sources.Has("electronics") {
		return nil
	}
	baseDir := ModelRootDir(bundle)
	var out []VerificationCheck
	for _, v := range electronics.Verifications(bundle, electronics.Scan(bundle)) {
		out = append(out, electronicsCheck(baseDir, v))
	}
	return out
}

// electronicsCheck is the verification check of one verification.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func electronicsCheck(baseDir string, v electronics.Verification) VerificationCheck {
	reqs := textutil.UniqueSorted(v.Requirements)
	c := VerificationCheck{ID: v.ID, Name: orID(v.Name, v.ID), Kind: v.Kind, Method: v.Method, Description: strings.TrimSpace(v.Command), Verifies: reqs}
	evidence := strings.TrimSpace(v.Evidence)
	if evidence != "" {
		c.Evidence = []string{evidence}
	}
	for _, req := range reqs {
		c.Results = append(c.Results, VerificationResult{Requirement: req, Status: resultOf(baseDir, v, req), Evidence: evidence})
	}
	completeCheck(&c)
	return c
}

// orID is the name, or the ID without one.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func orID(name, id string) string {
	if strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	return id
}

// resultOf is the result of a verification for one requirement: the
// engine's own for erc, drc and netlist, else the last result its
// evidence file records for the requirement, else not-run.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func resultOf(baseDir string, v electronics.Verification, req string) string {
	if v.Status != "" {
		return v.Status
	}
	evidence := strings.TrimSpace(v.Evidence)
	if evidence == "" {
		return "not-run"
	}
	results, _ := parseVerificationArtifact(filepath.Join(baseDir, filepath.FromSlash(evidence)))
	status := "not-run"
	for _, r := range results {
		if strings.TrimSpace(r.Requirement) == req {
			status = NormalizeResultStatus(r.Status)
		}
	}
	return status
}

// electronicsEvidence is the set of the evidence files of the electronics
// verifications, which the generic result scan leaves to their check.
// TRLC-LINKS: REQ-EMG-320
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func electronicsEvidence(bundle model.Bundle) map[string]bool {
	out := map[string]bool{}
	for _, v := range bundle.Electronics.Electronics.Verifications {
		if e := strings.TrimSpace(v.Evidence); e != "" {
			out[filepath.ToSlash(filepath.Clean(e))] = true
		}
	}
	return out
}
