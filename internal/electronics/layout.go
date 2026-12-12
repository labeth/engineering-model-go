// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The board file checks (ADR-EMG-323): the revision of the schematic and
// the board file, the footprints against the symbols and the parts, the
// pad nets against the netlist, the copper layers and the outline.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// maxListed is the most items one finding lists.
const maxListed = 12

// checkRevision reports a schematic root sheet whose title block revision
// is not the board's revision (the board file is checked when it is read).
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkRevision() {
	want := strings.TrimSpace(c.scan.Board.Revision)
	if got := strings.TrimSpace(c.scan.Schematic.Revision); want != "" && got != want {
		c.report(CodeRevisionMismatch, c.scan.Schematic.Root, fmt.Sprintf("the title block of the root sheet of board %q has revision %q, not the board's revision %q", c.scan.Board.ID, got, want))
	}
}

// checkLayout reads the board file and checks its footprints, revision,
// copper layers and outline.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) checkLayout() {
	abs, ok := c.optionalFile(c.scan.Board.PCB)
	if !ok {
		return
	}
	pcb, err := kicad.ReadPCB(c.x.root, abs)
	if err != nil {
		c.report(CodeUnreadable, c.path+".pcb", fmt.Sprintf("board %q: %v", c.scan.Board.ID, err))
		return
	}
	c.scan.PCB = pcb
	c.checkPCBRevision()
	c.checkStackup()
	c.checkFootprints()
}

// checkPCBRevision reports a board file whose title block revision is not
// the board's revision.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPCBRevision() {
	want := strings.TrimSpace(c.scan.Board.Revision)
	if got := strings.TrimSpace(c.scan.PCB.Revision); want != "" && got != want {
		c.report(CodeRevisionMismatch, c.scan.PCB.File, fmt.Sprintf("the title block of the board file of %q has revision %q, not the board's revision %q", c.scan.Board.ID, got, want))
	}
}

// checkStackup reports a board file whose copper layers are not the
// board's layer count, or that has no outline on Edge.Cuts.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkStackup() {
	pcb, board := c.scan.PCB, c.scan.Board
	if n := len(pcb.CopperLayers); board.Layers > 0 && n != board.Layers {
		c.report(CodePCBStackupMismatch, pcb.File, fmt.Sprintf("the board file of %q has %d copper layers (%s), the model %d", board.ID, n, strings.Join(pcb.CopperLayers, ", "), board.Layers))
	}
	if pcb.Outline.Shapes == 0 {
		c.report(CodePCBStackupMismatch, pcb.File, fmt.Sprintf("the board file of %q has no outline on Edge.Cuts", board.ID))
	}
}

// footprintIndex indexes the footprints of the board file by reference.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) footprintIndex() map[string]kicad.Footprint {
	out := map[string]kicad.Footprint{}
	for _, f := range c.scan.PCB.Footprints {
		out[f.Reference] = f
	}
	return out
}

// checkFootprints reports each symbol that the board file does not place
// (except symbols not on the board and DNP ones), each footprint of no
// symbol (except board-only ones) and each footprint that is not the
// symbol's or its part's.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkFootprints() {
	placed := c.footprintIndex()
	for _, s := range c.scan.Schematic.Symbols {
		if c.fitted(s.Reference) {
			c.checkSymbolFootprint(s, placed)
		}
	}
	c.checkExtraFootprints()
}

// checkExtraFootprints reports each footprint of no symbol that is not
// board-only.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkExtraFootprints() {
	for _, f := range c.scan.PCB.Footprints {
		if c.extra(f) {
			c.report(CodeFootprintExtra, f.Source, fmt.Sprintf("footprint %s (%s) of board %q has no symbol in the schematic and is not board-only", f.Reference, f.LibID, c.scan.Board.ID))
		}
	}
}

// extra reports whether a footprint has no symbol and is not board-only.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) extra(f kicad.Footprint) bool {
	_, ok := c.symbolIndex()[f.Reference]
	return !ok && !f.BoardOnly() && f.Reference != ""
}

// checkSymbolFootprint checks the footprint of one fitted symbol.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolFootprint(s kicad.Symbol, placed map[string]kicad.Footprint) {
	want := strings.TrimSpace(s.Properties["Footprint"])
	if want == "" {
		c.report(CodeFootprintMissing, s.Source, fmt.Sprintf("symbol %s has no Footprint", s.Reference))
		return
	}
	if p, ok := c.x.parts[strings.TrimSpace(s.Properties[PropPart])]; ok && strings.TrimSpace(p.Footprint) != "" && strings.TrimSpace(p.Footprint) != want {
		c.report(CodeFootprintMismatch, s.Source, fmt.Sprintf("symbol %s has footprint %s, but its part %q has %s", s.Reference, want, p.ID, p.Footprint))
	}
	f, ok := placed[s.Reference]
	switch {
	case !ok:
		c.report(CodeFootprintMissing, s.Source, fmt.Sprintf("symbol %s (%s) has no footprint on the board file %s", s.Reference, want, c.scan.PCB.File))
	case f.LibID != want:
		c.report(CodeFootprintMismatch, f.Source, fmt.Sprintf("footprint %s on the board is %s, but its symbol has %s", s.Reference, f.LibID, want))
	}
}

// checkPCBNets reports each footprint whose pads are not on the nets the
// netlist puts the symbol's pins on: the board was not updated from the
// schematic.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPCBNets() {
	if c.scan.PCB == nil {
		return
	}
	for _, f := range c.scan.PCB.Footprints {
		if pins := c.scan.Netlist.PinsOf(f.Reference); len(pins) > 0 {
			c.checkPadNets(f, pins)
		}
	}
}

// checkPadNets reports the pads of one footprint that are not on the net
// of their pin.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPadNets(f kicad.Footprint, pins []kicad.PinOnNet) {
	pads := map[string][]string{}
	for _, p := range f.Pads {
		pads[p.Number] = append(pads[p.Number], p.Net)
	}
	var wrong []string
	for _, pin := range pins {
		wrong = append(wrong, wrongPads(pin, pads[pin.Pin])...)
	}
	if len(wrong) > 0 {
		sort.Strings(wrong)
		c.report(CodePCBNetMismatch, f.Source, fmt.Sprintf("footprint %s of board %q is not on the netlist's nets: %s", f.Reference, c.scan.Board.ID, bounded(wrong)))
	}
}

// wrongPads describes the pads of a pin's number that are not on its net.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func wrongPads(pin kicad.PinOnNet, nets []string) []string {
	var out []string
	for _, net := range orMissing(nets) {
		if net != pin.Net {
			out = append(out, fmt.Sprintf("pad %s on %s, pin on %s", pin.Pin, padNetText(net), pin.Net))
		}
	}
	return out
}

// missingPad stands for a pad the footprint does not have.
const missingPad = "\x00missing"

// orMissing is the nets of the pads of one number, or the missing pad.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func orMissing(nets []string) []string {
	if len(nets) == 0 {
		return []string{missingPad}
	}
	return nets
}

// padNetText describes the net of a pad.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func padNetText(net string) string {
	switch net {
	case missingPad:
		return "no pad"
	case "":
		return "no net"
	}
	return net
}

// bounded joins at most maxListed items and says how many more there are.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func bounded(items []string) string {
	if len(items) <= maxListed {
		return strings.Join(items, "; ")
	}
	return strings.Join(items[:maxListed], "; ") + fmt.Sprintf("; and %d more", len(items)-maxListed)
}

// boardOf is the board of the ID in the model.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func boardOf(b model.Bundle, id string) (model.Board, bool) {
	for _, board := range b.Electronics.Electronics.Boards {
		if board.ID == id {
			return board, true
		}
	}
	return model.Board{}, false
}
