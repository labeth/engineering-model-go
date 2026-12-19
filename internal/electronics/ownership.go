// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
)

// checkOwnership gives every sheet its block and reports the sheets of no
// block, the EM_BLOCK values that name no block, the sheets whose EM_BLOCK
// names a block of another sheet and the blocks whose sheet the board does
// not have. See sheetBlock for the block of one sheet.
// TRLC-LINKS: REQ-EMG-312, REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkOwnership() {
	bySheet := c.blocksBySheet()
	c.scan.SheetBlock = map[string]string{}
	for _, s := range c.scan.Schematic.Sheets {
		c.scan.SheetBlock[s.Path] = c.sheetBlock(s, bySheet)
	}
	c.checkBlockSheets()
}

// blocksBySheet maps the sheet paths of the blocks of the board to the
// blocks.
// TRLC-LINKS: REQ-EMG-312
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) blocksBySheet() map[string]string {
	out := map[string]string{}
	for _, b := range c.x.b.Electronics.Electronics.Blocks {
		if strings.TrimSpace(b.Board) == c.scan.Board.ID {
			out[b.SheetPath()] = b.ID
		}
	}
	return out
}

// sheetBlock is the block of one sheet; it reports what is wrong with it.
// The root sheet is the block whose sheet is "/". Every other sheet carries
// its own EM_BLOCK or inherits the block of a non-root parent sheet; a
// block that names a sheet without the marker does not stand in for it.
// TRLC-LINKS: REQ-EMG-312, REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) sheetBlock(s kicad.Sheet, bySheet map[string]string) string {
	if own := strings.TrimSpace(s.Properties[PropBlock]); own != "" {
		c.checkSheetProperty(s, own)
		return own
	}
	if s.Path == "/" {
		return bySheet["/"]
	}
	if s.Parent != "/" && c.scan.SheetBlock[s.Parent] != "" {
		return orElse(bySheet[s.Path], c.scan.SheetBlock[s.Parent])
	}
	if block := bySheet[s.Path]; block != "" {
		c.report(CodeBlockMarkerMissing, s.Source, fmt.Sprintf("sheet %s (%s) has no EM_BLOCK, which a sheet below the root needs; block %q names it, so set EM_BLOCK %s on the sheet", s.Path, s.File, block, block))
		return block
	}
	c.report(CodeSheetOrphan, s.Source, fmt.Sprintf("sheet %s (%s) is in no block: it has no EM_BLOCK and no sheet above it below the root has one", s.Path, s.File))
	return ""
}

// checkSheetProperty reports an EM_BLOCK that names no block, or a block
// whose sheet is another one.
// TRLC-LINKS: REQ-EMG-312, REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSheetProperty(s kicad.Sheet, id string) {
	if !c.link(blockMarker, s.Source, id) {
		return
	}
	if b := c.x.blocks[id]; b.SheetPath() != s.Path {
		c.report(CodeBlockSheetMismatch, s.Source, fmt.Sprintf("sheet %s has EM_BLOCK %s, whose sheet is %s", s.Path, id, b.SheetPath()))
	}
}

// marker is a KiCad property that links to model records of one kind.
type marker struct {
	prop, kind string
}

// The markers a schematic carries.
var (
	blockMarker = marker{PropBlock, "block"}
	linkMarkers = []marker{{PropInterface, "hardware_interface"}, {PropRequirement, "requirement"}, {PropPart, "part"}}
)

// link reports a marker value at a schematic source that names no record of
// the marker's kind; it reports whether the value resolves.
// TRLC-LINKS: REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) link(m marker, at, id string) bool {
	if c.x.kinds[id] == m.kind {
		return true
	}
	what := "names nothing the model defines"
	if k := c.x.kinds[id]; k != "" {
		what = "is a " + k
	}
	c.report(CodeLinkUnknown, at, fmt.Sprintf("%s %q %s; %s takes a %s", m.prop, id, what, m.prop, m.kind))
	return false
}

// checkBlockSheets reports each block of the board whose sheet the
// schematic does not have.
// TRLC-LINKS: REQ-EMG-312
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkBlockSheets() {
	for i, b := range c.x.b.Electronics.Electronics.Blocks {
		if strings.TrimSpace(b.Board) != c.scan.Board.ID {
			continue
		}
		if _, ok := c.scan.SheetBlock[b.SheetPath()]; !ok {
			c.report(CodeBlockSheetMismatch, blockPath(i)+".sheet", fmt.Sprintf("block %q names sheet %s, which the schematic of board %q does not have", b.ID, b.SheetPath(), c.scan.Board.ID))
		}
	}
}

// blockPath is the path of a block of the document.
// TRLC-LINKS: REQ-EMG-312
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func blockPath(i int) string {
	return "electronics.blocks[" + itoa(i) + "]"
}

// checkSymbols gives every symbol its block and checks its markers: a
// symbol of no block is an orphan, a marker must resolve, the MPN must be
// the part's, a symbol with an MPN needs its Manufacturer and its Datasheet
// is its part's.
// TRLC-LINKS: REQ-EMG-312, REQ-EMG-313, REQ-EMG-318, REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbols() {
	c.scan.SymbolBlock = map[string]string{}
	for _, s := range c.scan.Schematic.Symbols {
		if s.Power {
			continue
		}
		c.scan.SymbolBlock[s.Reference] = c.symbolBlock(s)
		c.checkSymbolLinks(s)
		c.checkSymbolPart(s)
		c.checkSymbolDatasheet(s)
	}
}

// symbolBlock is the block of a symbol: its own EM_BLOCK, else its sheet's.
// TRLC-LINKS: REQ-EMG-312, REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) symbolBlock(s kicad.Symbol) string {
	if own := strings.TrimSpace(s.Properties[PropBlock]); own != "" {
		c.link(blockMarker, s.Source, own)
		return own
	}
	block := c.scan.SheetBlock[s.Sheet]
	if block == "" {
		c.report(CodeSymbolOrphan, s.Source, fmt.Sprintf("symbol %s on sheet %s is in no block", s.Reference, s.Sheet))
	}
	return block
}

// checkSymbolLinks reports each EM_IF, EM_REQ and EM_PART value of a
// symbol that names nothing of its kind.
// TRLC-LINKS: REQ-EMG-313
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolLinks(s kicad.Symbol) {
	for _, m := range linkMarkers {
		for _, id := range splitList(s.Properties[m.prop]) {
			c.link(m, s.Source, id)
		}
	}
}

// checkSymbolPart reports a symbol whose MPN is not its part's and a symbol
// with an MPN but no Manufacturer.
// TRLC-LINKS: REQ-EMG-318
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolPart(s kicad.Symbol) {
	mpn := strings.TrimSpace(s.Properties[PropMPN])
	if mpn == "" {
		return
	}
	if strings.TrimSpace(s.Properties[PropManufacturer]) == "" {
		c.report(CodeSymbolPartIncomplete, s.Source, fmt.Sprintf("symbol %s has MPN %q but no Manufacturer", s.Reference, mpn))
	}
	p, ok := c.x.parts[strings.TrimSpace(s.Properties[PropPart])]
	if ok && strings.TrimSpace(p.MPN) != "" && !strings.EqualFold(strings.TrimSpace(p.MPN), mpn) {
		c.report(CodePartMismatch, s.Source, fmt.Sprintf("symbol %s has MPN %q, but its part %q is %q", s.Reference, mpn, p.ID, p.MPN))
	}
}

// checkDesignators reports each designator a block of the board states
// that is no symbol of the board's schematic, or whose symbol is in another
// block (its own EM_BLOCK, else its sheet's; ADR-EMG-333).
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkDesignators() {
	for i, b := range c.x.b.Electronics.Electronics.Blocks {
		if strings.TrimSpace(b.Board) != c.scan.Board.ID {
			continue
		}
		for j, d := range b.Designators {
			c.checkDesignator(blockPath(i)+".designators["+itoa(j)+"]", b.ID, strings.TrimSpace(d))
		}
	}
}

// checkDesignator reports one designator of a block that the schematic
// lacks or puts in another block.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkDesignator(path, block, d string) {
	owner, ok := c.scan.SymbolBlock[d]
	switch {
	case !ok:
		c.report(CodeDesignatorBlockMismatch, path, fmt.Sprintf("block %q states designator %s, which the schematic of board %q does not have", block, d, c.scan.Board.ID))
	case owner != block:
		c.report(CodeDesignatorBlockMismatch, path, fmt.Sprintf("block %q states designator %s, but the schematic of board %q puts %s in %s", block, d, c.scan.Board.ID, d, orElse(blockLabel(owner), "no block")))
	}
}

// blockLabel names a block for a message, and is empty for no block.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func blockLabel(id string) string {
	if id == "" {
		return ""
	}
	return fmt.Sprintf("block %q", id)
}
