// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The small electrical analyses of the netlist (ADR-EMG-327): a pull-up on
// each open-drain net, a decoupling capacitor at each IC supply pin and a
// port for each used pin of a connector that carries an interface. Each
// recognizes the parts by their reference prefix (R, C, U or IC, J, P or
// CN) and the pins by their KiCad electrical type.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// The reference prefixes the analyses recognize.
var (
	icPrefixes        = map[string]bool{"U": true, "IC": true}
	connectorPrefixes = map[string]bool{"J": true, "P": true, "CN": true}
)

// unconnectedPrefix starts the name KiCad gives the net of a single pin.
const unconnectedPrefix = "unconnected-"

// fitted reports whether a reference is a fitted part of the board: a
// symbol on the board that is not DNP.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) fitted(ref string) bool {
	s, ok := c.symbolIndex()[ref]
	return ok && s.OnBoard && !s.DNP
}

// symbolIndex is the symbols by reference, read once per board.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) symbolIndex() map[string]kicad.Symbol {
	if c.bySymbol == nil {
		c.bySymbol = c.symbols()
	}
	return c.bySymbol
}

// twoPinPart is a two-pin part of a reference prefix (R, C) on a net.
type twoPinPart struct {
	prefix string
	net    string
}

// other is the other net of a fitted two-pin part of the prefix with one
// pin on the net, or "".
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) other(ref string, part twoPinPart) string {
	pins := c.scan.Netlist.PinsOf(ref)
	if kicad.RefPrefix(ref) != part.prefix || len(pins) != 2 || !c.fitted(ref) {
		return ""
	}
	switch part.net {
	case pins[0].Net:
		return pins[1].Net
	case pins[1].Net:
		return pins[0].Net
	}
	return ""
}

// collectPullups records the nets of the board with a fitted resistor to
// a rail and reports each net with open-collector pins of two parts and no
// pull-up on the board.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) collectPullups() {
	c.scan.PulledUp = map[string]bool{}
	for _, net := range c.scan.Netlist.Nets {
		c.scan.PulledUp[net.Name] = c.pulledUp(net)
	}
	for _, net := range c.scan.Netlist.Nets {
		if openCollectors(net) >= 2 && !c.scan.PulledUp[net.Name] {
			c.report(CodePullupMissing, c.netlistPath(), fmt.Sprintf("net %s of board %q joins open-collector pins of several parts but has no resistor to a rail", net.Name, c.scan.Board.ID))
		}
	}
}

// pulledUp reports whether a fitted resistor joins a net to a rail.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) pulledUp(net kicad.Net) bool {
	for _, p := range net.Pins {
		if _, ok := c.x.railOn(c.scan.Board.ID, c.other(p.Ref, twoPinPart{prefix: "R", net: net.Name})); ok {
			return true
		}
	}
	return false
}

// openCollectors is the number of parts with an open-collector pin on a
// net.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func openCollectors(net kicad.Net) int {
	refs := map[string]bool{}
	for _, p := range net.Pins {
		if p.Type == "open_collector" {
			refs[p.Ref] = true
		}
	}
	return len(refs)
}

// pullupDiagnostics reports each open-drain interface net (an I2C SDA or
// SCL, or a signal marked openDrain) that a board has and no board pulls
// up: a breakout may rely on the pull-ups of the board it mates with.
// TRLC-LINKS: REQ-EMG-332, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func pullupDiagnostics(x *index, boards []BoardScan) []validate.Diagnostic {
	var out []validate.Diagnostic
	for i, h := range x.b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		out = append(out, interfacePullups(fmt.Sprintf("authoredArchitecture.hardwareInterfaces[%d]", i), h, boards)...)
	}
	return out
}

// interfacePullups reports the open-drain nets of one interface that no
// board pulls up.
// TRLC-LINKS: REQ-EMG-332, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func interfacePullups(at string, h model.HardwareInterface, boards []BoardScan) []validate.Diagnostic {
	var out []validate.Diagnostic
	for _, net := range openDrainNets(h) {
		if on, pulled := netPresence(boards, net); len(on) > 0 && !pulled {
			out = append(out, validate.Diagnostic{Code: CodePullupMissing, Severity: severityOf(CodePullupMissing), Path: at,
				Message: fmt.Sprintf("open-drain net %s of %s (on board %s) has no resistor to a rail on any board", net, h.ID, strings.Join(on, ", ")), Remedy: validate.ElectronicsRemedy(CodePullupMissing)})
		}
	}
	return out
}

// openDrainNets are the nets of the open-drain signals of an interface.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func openDrainNets(h model.HardwareInterface) []string {
	i2c := strings.EqualFold(strings.TrimSpace(h.BusType), "i2c")
	var out []string
	for _, s := range h.Signals {
		if net := strings.TrimSpace(s.Net); net != "" && openDrain(s, i2c) {
			out = append(out, net)
		}
	}
	return out
}

// i2cLines are the open-drain signals of an I2C bus.
var i2cLines = map[string]bool{"SDA": true, "SCL": true}

// openDrain reports whether a signal needs a pull-up: marked openDrain,
// or an I2C line.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func openDrain(s model.HardwareSignal, i2c bool) bool {
	return s.OpenDrain || i2c && i2cLines[strings.ToUpper(strings.TrimSpace(s.Name))]
}

// netPresence is the boards whose netlist has the net and whether one of
// them pulls it up.
// TRLC-LINKS: REQ-EMG-332, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func netPresence(boards []BoardScan, net string) ([]string, bool) {
	var on []string
	pulled := false
	for _, b := range boards {
		if b.Netlist != nil && len(b.Netlist.NetPins(net)) > 0 {
			on = append(on, b.Board.ID)
			pulled = pulled || b.PulledUp[net]
		}
	}
	return on, pulled
}

// checkDecoupling reports each supply pin of a fitted IC on a rail that
// has no fitted capacitor from that net to ground on the IC's sheet.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkDecoupling() {
	symbols := c.symbolIndex()
	for _, ref := range sortedKeys(symbols) {
		if icPrefixes[kicad.RefPrefix(ref)] && c.fitted(ref) {
			c.checkICDecoupling(symbols[ref])
		}
	}
}

// groundSet is the set of the ground nets of the board.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) groundSet() map[string]bool {
	out := map[string]bool{}
	for _, g := range c.scan.Board.Grounds() {
		out[strings.TrimSpace(g)] = true
	}
	return out
}

// supplied reports whether a net is a rail of the board that is no
// ground.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) supplied(net string) bool {
	_, rail := c.x.railOn(c.scan.Board.ID, net)
	return rail && !c.groundSet()[net]
}

// checkICDecoupling checks the supply pins of one IC.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkICDecoupling(s kicad.Symbol) {
	seen := map[string]bool{}
	for _, p := range c.scan.Netlist.PinsOf(s.Reference) {
		if p.Type != "power_in" || seen[p.Net] || !c.supplied(p.Net) {
			continue
		}
		seen[p.Net] = true
		if !c.decoupled(s, p.Net) {
			c.report(CodeDecouplingMissing, s.Source, fmt.Sprintf("supply pin %s (%s) of %s is on %s with no capacitor to ground on its sheet %s", p.Pin, p.Name, s.Reference, p.Net, s.Sheet))
		}
	}
}

// decoupled reports whether a fitted capacitor on the sheet of s joins
// net to a ground.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) decoupled(s kicad.Symbol, net string) bool {
	ground, symbols := c.groundSet(), c.symbolIndex()
	for _, p := range c.scan.Netlist.NetPins(net) {
		if symbols[p.Ref].Sheet == s.Sheet && ground[c.other(p.Ref, twoPinPart{prefix: "C", net: net})] {
			return true
		}
	}
	return false
}

// checkConnectorPins reports each used pin of a fitted connector that
// carries a port of the board but has no port and is on no rail or
// ground net (a rail record models a supply pin): the connector's pin-out
// is then not in the interface contract.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkConnectorPins() {
	mapped := c.mappedPins()
	for _, ref := range sortedKeys(mapped) {
		if connectorPrefixes[kicad.RefPrefix(ref)] && c.fitted(ref) {
			c.checkConnector(c.symbolIndex()[ref], mapped[ref])
		}
	}
}

// mappedPins are the pins with a port of the board, by connector.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) mappedPins() map[string]map[string]bool {
	mapped := map[string]map[string]bool{}
	for _, p := range c.x.b.Electronics.Electronics.Ports {
		ref := strings.TrimSpace(p.Connector)
		if c.onBoard(p.Board) && mapped[ref] == nil {
			mapped[ref] = map[string]bool{}
		}
		if c.onBoard(p.Board) {
			mapped[ref][strings.TrimSpace(p.Pin)] = true
		}
	}
	return mapped
}

// checkConnector reports the used pins of one connector without a port.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkConnector(s kicad.Symbol, mapped map[string]bool) {
	var unmapped []string
	for _, p := range c.scan.Netlist.PinsOf(s.Reference) {
		if !mapped[p.Pin] && c.signalNet(p.Net) {
			unmapped = append(unmapped, fmt.Sprintf("pin %s (%s)", p.Pin, p.Net))
		}
	}
	if len(unmapped) > 0 {
		sort.Strings(unmapped)
		c.report(CodeConnectorPinUnmapped, s.Source, fmt.Sprintf("connector %s of board %q has used pins without a port: %s", s.Reference, c.scan.Board.ID, bounded(unmapped)))
	}
}

// signalNet reports whether a net carries a signal: it is no rail, no
// ground and not the net of a single unconnected pin.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) signalNet(net string) bool {
	_, rail := c.x.railOn(c.scan.Board.ID, net)
	return !rail && !c.groundSet()[net] && !strings.HasPrefix(net, unconnectedPrefix)
}
