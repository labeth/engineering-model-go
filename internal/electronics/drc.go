// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The project file and DRC checks (ADR-EMG-323): the net classes of the
// .kicad_pro against the NC records and their constraints, the generated
// rules next to the project, and the kicad-cli DRC JSON report (run with
// --schematic-parity) as findings, less the waived violations.

import (
	"fmt"
	"path"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// defaultNetClass is the class KiCad gives every project.
const defaultNetClass = "Default"

// checkProject reads the project file of a board with a board file (or a
// project) and checks its net classes against the model.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) checkProject() {
	board := c.scan.Board
	if strings.TrimSpace(board.Project) == "" && strings.TrimSpace(board.PCB) == "" {
		return
	}
	file := board.ProjectFile()
	p, err := kicad.ReadProject(c.x.root, c.abs(file))
	if err != nil {
		c.report(CodeUnreadable, c.path+".project", fmt.Sprintf("board %q: %v", board.ID, err))
		return
	}
	c.scan.Project = p
	c.checkRulesPath(file)
	c.checkClasses(file)
}

// checkRulesPath reports generated rules that KiCad does not read: KiCad
// reads the .kicad_dru with the project's name, next to it.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkRulesPath(project string) {
	rules := strings.TrimSpace(c.scan.Board.Rules)
	want := strings.TrimSuffix(project, ".kicad_pro") + ".kicad_dru"
	if rules != "" && path.Clean(rules) != path.Clean(want) {
		c.report(CodeGeneratedStale, c.path+".rules", fmt.Sprintf("board %q generates its rules to %s, but KiCad reads %s", c.scan.Board.ID, rules, want))
	}
}

// checkClasses reports each NC record without its class and pattern in
// the project file, each class of the project no NC record names, and each
// class default below a constraint on the class.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkClasses(file string) {
	p, e := c.scan.Project, c.x.b.Electronics.Electronics
	known := map[string]bool{defaultNetClass: true}
	for _, nc := range e.NetClasses {
		known[nc.ID] = true
		c.checkClass(file, nc)
	}
	for _, kc := range p.NetSettings.Classes {
		if !known[kc.Name] {
			c.report(CodeNetClassDrift, file, fmt.Sprintf("net class %q of the project file of board %q is no NC record of the model", kc.Name, c.scan.Board.ID))
		}
	}
	for _, con := range e.Constraints {
		c.checkClassDefault(file, con)
	}
}

// checkClass checks the class and pattern of one NC record.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkClass(file string, nc model.NetClass) {
	p := c.scan.Project
	if _, ok := p.Class(nc.ID); !ok {
		c.report(CodeNetClassDrift, file, fmt.Sprintf("the project file of board %q has no net class %q", c.scan.Board.ID, nc.ID))
		return
	}
	patterns := p.PatternsOf(nc.ID)
	if len(patterns) != 1 || strings.TrimSpace(patterns[0]) != strings.TrimSpace(nc.Pattern) {
		c.report(CodeNetClassDrift, file, fmt.Sprintf("net class %q of board %q assigns the nets %s in the project file, the model %q", nc.ID, c.scan.Board.ID, listOrNone(quoted(patterns)), nc.Pattern))
	}
}

// quoted quotes each item.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func quoted(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

// classField is the default of a class that a constraint kind bounds, in
// millimetres.
var classField = map[string]func(kicad.NetClass) float64{
	"track_width":   func(n kicad.NetClass) float64 { return n.TrackWidth },
	"clearance":     func(n kicad.NetClass) float64 { return n.Clearance },
	"diff_pair_gap": func(n kicad.NetClass) float64 { return n.DiffPairGap },
}

// mmPer is the millimetres of one unit of a constraint value.
var mmPer = map[string]float64{"": 1, "mm": 1, "mil": 0.0254, "in": 25.4}

// checkClassDefault reports a class whose default for the kind of a
// minimum constraint is below the constraint: the router would start
// below the rule.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkClassDefault(file string, con model.LayoutConstraint) {
	field, scale := classField[con.Kind], mmPer[strings.TrimSpace(con.Unit)]
	kc, ok := c.scan.Project.Class(strings.TrimSpace(con.NetClass))
	if !ok || !minimumOf(con, field, scale) {
		return
	}
	const epsilon = 1e-9
	if got, want := field(kc), con.Value*scale; got+epsilon < want {
		c.report(CodeNetClassDrift, file, fmt.Sprintf("net class %q of board %q has %s %smm in the project file, below %s %smm", kc.Name, c.scan.Board.ID, con.Kind, fmtV(got), con.ID, fmtV(want)))
	}
}

// minimumOf reports whether a constraint is a minimum (or optimum) of a
// class default the project holds, in a length unit.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func minimumOf(con model.LayoutConstraint, field func(kicad.NetClass) float64, scale float64) bool {
	return field != nil && scale != 0 && strings.TrimSpace(con.Bound) != "max"
}

// verificationOf is the verification of a kind of the board (one naming
// no board counts for a model with one board).
// TRLC-LINKS: REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) verificationOf(kind string) (model.ElectronicsVerification, bool) {
	for _, v := range c.x.b.Electronics.Electronics.Verifications {
		if v.Kind == kind && c.ofBoard(v.Board) {
			return v, true
		}
	}
	return model.ElectronicsVerification{}, false
}

// ofBoard reports whether a verification's board is the checker's: its
// ID, or none in a model with one board.
// TRLC-LINKS: REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) ofBoard(board string) bool {
	board = strings.TrimSpace(board)
	return board == c.scan.Board.ID || board == "" && len(c.x.b.Electronics.Electronics.Boards) == 1
}

// checkDRC reads the DRC report of a board with a board file and reports
// each violation no waiver accepts, by its list and severity.
// TRLC-LINKS: REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) checkDRC() {
	if strings.TrimSpace(c.scan.Board.PCB) == "" {
		return
	}
	v, ok := c.verificationOf(model.VerificationDRC)
	if !ok || strings.TrimSpace(v.Evidence) == "" {
		c.report(CodeDRCReportMissing, c.path+".pcb", fmt.Sprintf("board %q has a board file but no drc verification with an evidence report, so routing, clearance and schematic parity are not checked", c.scan.Board.ID))
		return
	}
	rep, err := kicad.ReadReport(c.x.root, c.abs(v.Evidence))
	if err != nil {
		c.report(CodeDRCReportMissing, v.Evidence, fmt.Sprintf("the DRC report of board %q cannot be read: %v", c.scan.Board.ID, err))
		return
	}
	c.scan.DRC = rep
	for _, item := range rep.All() {
		if !Waived(v.Waivers, item) {
			c.reportViolation(v.Evidence, item)
		}
	}
}

// violationCodes are the codes of the KiCad errors of each report list.
var violationCodes = map[string]string{kicad.ListViolations: CodeDRCViolation, kicad.ListUnconnected: CodeDRCUnrouted, kicad.ListParity: CodeDRCParity}

// reportViolation reports one DRC item: an error by its list, a warning
// as a DRC warning; KiCad's ignored items are not reported.
// TRLC-LINKS: REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) reportViolation(file string, v kicad.Violation) {
	code := violationCodes[v.List]
	switch v.Severity {
	case "warning":
		code = CodeDRCWarning
	case "error":
	default:
		return
	}
	c.report(code, file, fmt.Sprintf("board %q, DRC %s: %s", c.scan.Board.ID, v.Type, v.Text()))
}

// Waived reports whether a waiver accepts a report item: its type, and
// its text when the waiver has a match.
// TRLC-LINKS: REQ-EMG-324, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func Waived(waivers []model.ReportWaiver, v kicad.Violation) bool {
	for _, w := range waivers {
		if strings.TrimSpace(w.Type) == v.Type && strings.Contains(v.Text(), strings.TrimSpace(w.Match)) {
			return true
		}
	}
	return false
}
