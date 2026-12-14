// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The board simulators (ADR-EMG-329 to ADR-EMG-331). A board has simulators
// at two levels (a firmware emulator and a host board model), each either
// code of a functional unit of the project or an external tool. The code of
// a simulator in the project carries ENGMODEL-SIMULATES markers that name
// the board and the parts it simulates; internal/codescan reads them and
// passes them here. An external simulator names its pinned tool, its
// configuration file and the parts it covers. CheckSimulators reports a
// board without a simulator, a part the firmware sees that no simulator
// covers, a simulator without its code or configuration, an unpinned tool
// and a marker that names an unknown board or part.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// SimulatesMarker is the trace marker of the code of a simulator in the
// project: ENGMODEL-SIMULATES: <BRD-ID>: <part>, <part>.
const SimulatesMarker = "ENGMODEL-SIMULATES:"

// KindSimulator is the kind of a simulator trace item: a marker in the code
// of a simulator in the project, or the configuration file of an external
// one.
const KindSimulator = "simulator"

// SimulatorMarker is one ENGMODEL-SIMULATES marker: the board and the parts
// (reference designators or PART-* IDs) it names, the owner unit of its
// file and where it is (model-relative file:line).
type SimulatorMarker struct {
	Board  string
	Parts  []string
	Unit   string
	Source string
}

// SimulatorTrace is a simulator trace item: the trace item and the
// references of the board parts it covers.
type SimulatorTrace struct {
	TraceItem
	Covers []string
}

// exactVersion is a release version: digits and dots, an optional v and a
// pre-release or build suffix; latest, a range or a wildcard is not one.
var exactVersion = regexp.MustCompile(`^v?[0-9]+(\.[0-9]+)*([-+][0-9A-Za-z][0-9A-Za-z.+-]*)?$`)

// wellFormedDigest is a sha256 or sha512 digest in hex.
var wellFormedDigest = regexp.MustCompile(`^(sha256:[0-9a-f]{64}|sha512:[0-9a-f]{128})$`)

// simChecker runs the simulator checks of one model.
type simChecker struct {
	x       *index
	boards  map[string]BoardScan
	markers map[string]int
	covered map[string]map[string]bool
	diags   []validate.Diagnostic
	items   []SimulatorTrace
}

// CheckSimulators reports the simulator findings of a model with its scan
// and the ENGMODEL-SIMULATES markers of its code, and returns the simulator
// trace items; a model without the electronics document yields nothing.
// TRLC-LINKS: REQ-EMG-340, REQ-EMG-341, REQ-EMG-342, REQ-EMG-343
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FLOW-ELECTRONICS-CHECK
func CheckSimulators(b model.Bundle, r Result, markers []SimulatorMarker) ([]validate.Diagnostic, []SimulatorTrace) {
	if !b.Sources.Has("electronics") {
		return nil, nil
	}
	c := &simChecker{x: newIndex(b), boards: map[string]BoardScan{}, markers: map[string]int{}, covered: map[string]map[string]bool{}}
	for _, s := range r.Boards {
		if len(s.Schematic.Sheets) > 0 {
			c.boards[s.Board.ID] = s
		}
	}
	for i, sim := range c.simulators() {
		c.checkDeclared(fmt.Sprintf("electronics.simulators[%d]", i), sim)
	}
	for _, m := range markers {
		c.checkMarker(m)
	}
	c.checkUnits()
	c.checkBoards()
	return c.diags, c.items
}

// simulators are the simulators of the model.
// TRLC-LINKS: REQ-EMG-339
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) simulators() []model.BoardSimulator {
	return c.x.b.Electronics.Electronics.Simulators
}

// report records a diagnostic with the severity of its code.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) report(code, path, message string) {
	c.diags = append(c.diags, validate.Diagnostic{Code: code, Severity: severityOf(code), Path: path, Message: message, Remedy: validate.ElectronicsRemedy(code)})
}

// checkDeclared checks the configuration file of a simulator and, for an
// external one, its tool and the parts it covers.
// TRLC-LINKS: REQ-EMG-342
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkDeclared(path string, sim model.BoardSimulator) {
	c.checkConfig(path, sim)
	if !sim.External() {
		return
	}
	c.checkPinned(path, sim)
	board := strings.TrimSpace(sim.Board)
	var refs []string
	for j, entry := range sim.Covers {
		if got, ok := c.resolve(board, entry); ok {
			refs = append(refs, got...)
		} else {
			c.report(CodeSimulatorMarkerUnknown, fmt.Sprintf("%s.covers[%d]", path, j), c.unknownText(board, entry, "simulator "+sim.ID+" covers"))
		}
	}
	c.cover(sim, strings.TrimSpace(sim.Config)+":1", refs)
}

// checkConfig reports a configuration file that is not a readable regular
// file inside the model folder, and an external simulator without one.
// TRLC-LINKS: REQ-EMG-342
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *simChecker) checkConfig(path string, sim model.BoardSimulator) {
	config := strings.TrimSpace(sim.Config)
	if config == "" {
		if sim.External() {
			c.report(CodeSimulatorConfigMissing, path+".config", fmt.Sprintf("external simulator %s names no platform or configuration file", sim.ID))
		}
		return
	}
	abs := filepath.Join(c.x.root, filepath.FromSlash(config))
	if _, err := kicad.ReadBounded(c.x.root, abs); err != nil {
		c.report(CodeSimulatorConfigMissing, path+".config", fmt.Sprintf("simulator %s: configuration file %s: %v", sim.ID, config, err))
	}
}

// checkPinned reports an external tool without an exact version, or with
// a digest that is no sha256 or sha512 digest.
// TRLC-LINKS: REQ-EMG-342
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkPinned(path string, sim model.BoardSimulator) {
	if sim.Tool == nil {
		c.report(CodeSimulatorExternalUnpinned, path+".tool", fmt.Sprintf("external simulator %s names no tool", sim.ID))
		return
	}
	if v := strings.TrimSpace(sim.Tool.Version); !exactVersion.MatchString(v) {
		c.report(CodeSimulatorExternalUnpinned, path+".tool.version", fmt.Sprintf("external simulator %s: tool %s version %q is no exact release version", sim.ID, sim.Tool.Name, v))
	}
	if d := strings.TrimSpace(sim.Tool.Digest); d != "" && !wellFormedDigest.MatchString(d) {
		c.report(CodeSimulatorExternalUnpinned, path+".tool.digest", fmt.Sprintf("external simulator %s: tool %s digest %q is no sha256:<64 hex> or sha512:<128 hex>", sim.ID, sim.Tool.Name, d))
	}
}

// checkMarker resolves one marker against the in-project simulators of its
// board and the parts of the board, and reports what it cannot resolve.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkMarker(m SimulatorMarker) {
	if c.x.kinds[m.Board] != "board" {
		c.report(CodeSimulatorMarkerUnknown, m.Source, fmt.Sprintf("%s names %q, which is no board of the model", SimulatesMarker, m.Board))
		return
	}
	sims := c.projectSimulators(m.Board, m.Unit)
	if len(sims) == 0 {
		c.report(CodeSimulatorMarkerUnknown, m.Source, fmt.Sprintf("%s names board %s, but no in-project simulator of the board has unit %s, the owner unit of the file", SimulatesMarker, m.Board, m.Unit))
		return
	}
	var refs []string
	for _, entry := range m.Parts {
		if got, ok := c.resolve(m.Board, entry); ok {
			refs = append(refs, got...)
		} else {
			c.report(CodeSimulatorMarkerUnknown, m.Source, c.unknownText(m.Board, entry, SimulatesMarker+" names"))
		}
	}
	for _, sim := range sims {
		c.markers[sim.ID]++
		c.cover(sim, m.Source, refs)
	}
}

// unknownText says that an entry names no part of a board.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) unknownText(board, entry, what string) string {
	return fmt.Sprintf("%s %q, which is no reference designator of a part of board %s and no PART-* record of a symbol on it", what, entry, board)
}

// projectSimulators are the in-project simulators of a board with a unit.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) projectSimulators(board, unit string) []model.BoardSimulator {
	var out []model.BoardSimulator
	for _, sim := range c.simulators() {
		if !sim.External() && strings.TrimSpace(sim.Board) == board && strings.TrimSpace(sim.Unit) == unit {
			out = append(out, sim)
		}
	}
	return out
}

// resolve maps an entry of a marker or of covers to the references of the
// board it names: a reference designator of a part of the board, or a
// PART-* record and the references of its symbols. ok is true for any
// entry on a board whose schematic was not read, whose parts are unknown.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) resolve(board, entry string) ([]string, bool) {
	entry = strings.TrimSpace(entry)
	scan, read := c.boards[board]
	if !read {
		return nil, true
	}
	var refs []string
	for _, s := range scan.Schematic.Symbols {
		if !s.Power && (s.Reference == entry || s.Properties[PropPart] == entry) {
			refs = append(refs, s.Reference)
		}
	}
	return refs, len(refs) > 0
}

// cover records the references a simulator covers and its trace item at
// the source.
// TRLC-LINKS: REQ-EMG-341, REQ-EMG-343
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FU-ALLOCATION-TRACE
func (c *simChecker) cover(sim model.BoardSimulator, source string, refs []string) {
	board := strings.TrimSpace(sim.Board)
	if c.covered[board] == nil {
		c.covered[board] = map[string]bool{}
	}
	links := []string{sim.ID, board}
	for _, ref := range refs {
		c.covered[board][ref] = true
		links = append(links, c.partOf(board, ref))
	}
	c.items = append(c.items, SimulatorTrace{TraceItem: TraceItem{Element: sim.ID, Kind: KindSimulator, Source: source,
		ModelLinks: uniqueSorted(only(links, c.x.kinds, ""))}, Covers: uniqueSorted(refs)})
}

// partOf is the EM_PART of a reference of a board, or "".
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) partOf(board, ref string) string {
	for _, s := range c.boards[board].Schematic.Symbols {
		if s.Reference == ref {
			return strings.TrimSpace(s.Properties[PropPart])
		}
	}
	return ""
}

// checkUnits reports each in-project simulator whose unit has no source
// file with a marker of its board.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkUnits() {
	for i, sim := range c.simulators() {
		if !sim.External() && c.markers[sim.ID] == 0 {
			c.report(CodeSimulatorUnitMissing, fmt.Sprintf("electronics.simulators[%d].unit", i),
				fmt.Sprintf("in-project simulator %s: no source file of unit %s carries %s %s: <part>, ...", sim.ID, sim.Unit, SimulatesMarker, strings.TrimSpace(sim.Board)))
		}
	}
}

// checkBoards reports each board without a simulator and, for a board
// with one, each part the firmware sees that no simulator covers.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkBoards() {
	simulated := map[string]bool{}
	for _, sim := range c.simulators() {
		simulated[strings.TrimSpace(sim.Board)] = true
	}
	for i, board := range c.x.b.Electronics.Electronics.Boards {
		if !simulated[board.ID] {
			c.report(CodeSimulatorMissing, fmt.Sprintf("electronics.boards[%d]", i), fmt.Sprintf("board %s has no simulator: declare a firmware emulator or a host board model in electronics.simulators", board.ID))
			continue
		}
		if scan, read := c.boards[board.ID]; read {
			c.checkCoverage(scan)
		}
	}
}

// checkCoverage reports each part of a board the firmware sees that no
// simulator of the board covers.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *simChecker) checkCoverage(scan BoardScan) {
	for _, s := range firmwareVisibleParts(c.x, scan) {
		if !c.covered[scan.Board.ID][s.Reference] {
			c.report(CodeSimulatorPartUncovered, s.Source, fmt.Sprintf("part %s (%s) of board %s is visible to the firmware, but no simulator of the board covers it", s.Reference, orNone(s.Properties[PropPart]), scan.Board.ID))
		}
	}
}

// orNone is the value, or "no EM_PART".
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func orNone(v string) string {
	if strings.TrimSpace(v) == "" {
		return "no EM_PART"
	}
	return v
}
