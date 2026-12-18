// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The KiCad checks of the electronics document (ADR-EMG-310). Scan reads
// the KiCad sources of every board of the model through internal/kicad (the
// .kicad_sch hierarchy directly, the nets from the XML netlist) and checks
// them against the model the way the code scan checks source code against
// it: ownership (every sheet and symbol is in a block), links (every
// EM_BLOCK, EM_IF, EM_REQ and EM_PART resolves), the interface ports and
// nets, the rails and supply voltages, the I2C buses, the parts and the
// generated files. The model rules that need no KiCad file are
// validate.ElectronicsDiagnostics.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// The KiCad properties that carry the trace markers.
const (
	PropBlock        = "EM_BLOCK"
	PropInterface    = "EM_IF"
	PropRequirement  = "EM_REQ"
	PropPart         = "EM_PART"
	PropMPN          = "MPN"
	PropManufacturer = "Manufacturer"
	PropDatasheet    = "Datasheet"
)

// BoardScan is what the scan read of one board: the schematic, the netlist
// (nil without one), the board file, the project file, the DRC report and
// the BOM export of each variant (each nil or empty without one), the
// block of each sheet and symbol, the nets with a pull-up, the number of
// errors its checks found and the release state of its package.
type BoardScan struct {
	Board       model.Board
	Schematic   kicad.Schematic
	Netlist     *kicad.Netlist
	PCB         *kicad.PCB
	Project     *kicad.Project
	DRC         *kicad.Report
	BOMs        map[string][]kicad.BOMRow
	SheetBlock  map[string]string
	SymbolBlock map[string]string
	PulledUp    map[string]bool
	Errors      int
	Release     ReleaseState
}

// ReleaseState is the state of a board's design package: whether its
// manifest was read and how many release errors the checks found.
type ReleaseState struct {
	Manifest *Manifest
	Errors   int
}

// Result is the scan of every board of a model and its diagnostics.
type Result struct {
	Boards      []BoardScan
	Diagnostics []validate.Diagnostic
}

// index is what the checks look up in the model.
type index struct {
	b          model.Bundle
	root       string
	kinds      map[string]string
	blocks     map[string]model.Block
	parts      map[string]model.Part
	interfaces map[string]model.HardwareInterface
	rails      map[string][]model.Rail
}

// newIndex indexes the model for the checks.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func newIndex(b model.Bundle) *index {
	e := b.Electronics.Electronics
	x := &index{b: b, root: filepath.Dir(b.ManifestPath), kinds: validate.ElectronicsKinds(b),
		blocks: map[string]model.Block{}, parts: map[string]model.Part{}, interfaces: map[string]model.HardwareInterface{}, rails: map[string][]model.Rail{}}
	for _, v := range e.Blocks {
		x.blocks[strings.TrimSpace(v.ID)] = v
	}
	for _, v := range e.Parts {
		x.parts[strings.TrimSpace(v.ID)] = v
	}
	for _, v := range b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		x.interfaces[strings.TrimSpace(v.ID)] = v
	}
	for _, v := range e.Rails {
		net := strings.TrimSpace(v.Net)
		x.rails[net] = append(x.rails[net], v)
	}
	return x
}

// railOn is the rail of a net on a board: the rail of that board, else a
// rail of every board.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (x *index) railOn(board, net string) (model.Rail, bool) {
	var shared *model.Rail
	for i, r := range x.rails[net] {
		switch strings.TrimSpace(r.Board) {
		case board:
			return r, true
		case "":
			shared = &x.rails[net][i]
		}
	}
	if shared == nil {
		return model.Rail{}, false
	}
	return *shared, true
}

// Scan reads and checks the KiCad sources of the boards of b; a model
// without an electronics document yields nothing.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-312, REQ-EMG-313, REQ-EMG-314, REQ-EMG-315, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318, REQ-EMG-319, REQ-EMG-321, REQ-EMG-323, REQ-EMG-324, REQ-EMG-325, REQ-EMG-327, REQ-EMG-328, REQ-EMG-329, REQ-EMG-332, REQ-EMG-334, REQ-EMG-361
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, FLOW-ELECTRONICS-CHECK, DO-KICAD-DESIGN
func Scan(b model.Bundle) Result {
	if !b.Sources.Has("electronics") {
		return Result{}
	}
	x := newIndex(b)
	var out Result
	placed := map[string][]string{}
	var checkers []*checker
	for i, board := range b.Electronics.Electronics.Boards {
		c := &checker{x: x, scan: BoardScan{Board: board}, path: fmt.Sprintf("electronics.boards[%d]", i)}
		c.run(placed)
		checkers = append(checkers, c)
	}
	reports := reportStatuses(b)
	for _, c := range checkers {
		c.checkRelease(reports)
		out.Boards = append(out.Boards, c.scan)
		out.Diagnostics = append(out.Diagnostics, c.diags...)
	}
	out.Diagnostics = append(out.Diagnostics, unplacedPorts(b, placed)...)
	out.Diagnostics = append(out.Diagnostics, pullupDiagnostics(x, out.Boards)...)
	out.Diagnostics = append(out.Diagnostics, GeneratedDiagnostics(b)...)
	return out
}

// checker runs the checks of one board.
type checker struct {
	x        *index
	scan     BoardScan
	path     string
	diags    []validate.Diagnostic
	bySymbol map[string]kicad.Symbol
}

// run reads the board and runs its checks; placed collects the boards each
// port is on.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-323, REQ-EMG-332, REQ-EMG-361
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) run(placed map[string][]string) {
	if !c.read() {
		return
	}
	c.checkOwnership()
	c.checkSymbols()
	c.checkDesignators()
	c.checkDesignPackage()
	if c.scan.Netlist == nil {
		return
	}
	c.checkNetlistFresh()
	c.checkPorts(placed)
	c.checkInterfaceNets()
	c.checkPowerPins()
	c.checkI2CBuses()
	c.checkPCBNets()
	c.collectPullups()
	c.checkDecoupling()
	c.checkConnectorPins()
}

// checkDesignPackage reads and checks the design package files of the
// board that need no netlist: the revision, the board file, the project
// file, the DRC report and the BOM exports.
// TRLC-LINKS: REQ-EMG-323, REQ-EMG-324, REQ-EMG-325, REQ-EMG-327, REQ-EMG-328, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkDesignPackage() {
	c.checkRevision()
	c.checkLayout()
	c.checkProject()
	c.checkDRC()
	c.checkVariantReferences()
	c.checkBOMs()
}

// report records a diagnostic with the severity of its code, counting the
// errors of the board.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) report(code, path, message string) {
	severity := severityOf(code)
	if severity == validate.SeverityError {
		c.scan.Errors++
	}
	c.diags = append(c.diags, validate.Diagnostic{Code: code, Severity: severity, Path: path, Message: message, Remedy: validate.ElectronicsRemedy(code)})
}

// optionalFile is a model path of the board that is read when it is set,
// and the absolute path.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) optionalFile(rel string) (string, bool) {
	if strings.TrimSpace(rel) == "" {
		return "", false
	}
	return c.abs(rel), true
}

// read reads the schematic and the netlist of the board; false when the
// root sheet could not be read.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) read() bool {
	board := c.scan.Board
	sch, problems := kicad.ReadSchematic(c.x.root, c.abs(board.Schematic))
	for _, p := range problems {
		c.report(CodeUnreadable, p.Path, fmt.Sprintf("board %q: %s", board.ID, p.Message))
	}
	if len(sch.Sheets) == 0 {
		return false
	}
	c.scan.Schematic = sch
	c.readNetlist()
	return true
}

// readNetlist reads the netlist of the board, or says the net checks do not
// run without one.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) readNetlist() {
	board := c.scan.Board
	if strings.TrimSpace(board.Netlist) == "" {
		c.report(CodeNetlistMissing, c.path+".netlist", fmt.Sprintf("board %q names no netlist, so the port, interface net, rail, supply voltage and I2C bus checks do not run", board.ID))
		return
	}
	n, err := kicad.ReadNetlist(c.x.root, c.abs(board.Netlist))
	if err != nil {
		c.report(CodeUnreadable, c.path+".netlist", fmt.Sprintf("board %q: %v", board.ID, err))
		return
	}
	c.scan.Netlist = n
}

// abs is a model path as an absolute path.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) abs(rel string) string {
	return filepath.Join(c.x.root, filepath.FromSlash(strings.TrimSpace(rel)))
}

// splitList splits a comma-separated property value.
// TRLC-LINKS: REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
