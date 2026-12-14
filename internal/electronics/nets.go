// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// itoa formats an int.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func itoa(i int) string {
	return strconv.Itoa(i)
}

// netlistPath is the path of the netlist of the board.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) netlistPath() string {
	return strings.TrimSpace(c.scan.Board.Netlist)
}

// checkNetlistFresh reports a netlist whose components are not the parts
// of the schematic: it was exported from another revision.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkNetlistFresh() {
	inNetlist := map[string]bool{}
	for _, ref := range c.scan.Netlist.References() {
		inNetlist[ref] = true
	}
	inSchematic := map[string]bool{}
	for _, s := range c.scan.Schematic.Symbols {
		if !s.Power && s.OnBoard {
			inSchematic[s.Reference] = true
		}
	}
	only, missing := difference(inNetlist, inSchematic), difference(inSchematic, inNetlist)
	if len(only)+len(missing) > 0 {
		c.report(CodeNetlistStale, c.netlistPath(), fmt.Sprintf("the netlist of board %q is not the schematic's: only in the netlist %s; only in the schematic %s", c.scan.Board.ID, listOrNone(only), listOrNone(missing)))
	}
}

// difference is the sorted keys of a that b lacks.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func difference(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// listOrNone joins a list, or says none.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func listOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

// symbols indexes the parts of the schematic by reference.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) symbols() map[string]kicad.Symbol {
	out := map[string]kicad.Symbol{}
	for _, s := range c.scan.Schematic.Symbols {
		if !s.Power {
			out[s.Reference] = s
		}
	}
	return out
}

// checkPorts reports each port of the board (its board, or any board for a
// port without one) whose connector the board has and whose pin the
// netlist does not put on the port's net (two swapped pins, a wrong pin
// number); placed collects the boards each port is on.
// TRLC-LINKS: REQ-EMG-314, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPorts(placed map[string][]string) {
	symbols := c.symbols()
	for i, p := range c.x.b.Electronics.Electronics.Ports {
		s, ok := symbols[strings.TrimSpace(p.Connector)]
		if !ok || !c.onBoard(p.Board) {
			continue
		}
		placed[p.ID] = append(placed[p.ID], c.scan.Board.ID)
		net, onNet := c.scan.Netlist.PinNet(s.Reference, strings.TrimSpace(p.Pin))
		if !onNet || net != strings.TrimSpace(p.Net) {
			c.report(CodePortNetMismatch, fmt.Sprintf("electronics.ports[%d]", i), fmt.Sprintf("port %q: pin %s of %s (%s) is on net %s, not on %q", p.ID, p.Pin, s.Reference, s.Source, netOrNone(net, onNet), p.Net))
		}
	}
}

// netOrNone names a net, or says the pin is on none.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func netOrNone(net string, ok bool) string {
	if !ok {
		return "no net"
	}
	return fmt.Sprintf("%q", net)
}

// onBoard reports whether a record with the board field is on the board
// of the checker: its board, or every board when it names none.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) onBoard(board string) bool {
	board = strings.TrimSpace(board)
	return board == "" || board == c.scan.Board.ID
}

// unplacedPorts reports each port whose connector no board with a netlist
// has, and each port without a board whose connector several boards have.
// TRLC-LINKS: REQ-EMG-314, REQ-EMG-334
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unplacedPorts(b model.Bundle, placed map[string][]string) []validate.Diagnostic {
	if len(placed) == 0 && !anyNetlist(b) {
		return nil
	}
	var out []validate.Diagnostic
	for i, p := range b.Electronics.Electronics.Ports {
		message := ""
		switch boards := placed[p.ID]; {
		case len(boards) == 0:
			message = fmt.Sprintf("port %q is on connector %s, which no board's schematic has", p.ID, p.Connector)
		case len(boards) > 1:
			message = fmt.Sprintf("port %q names no board, and boards %s all have connector %s; set the port's board", p.ID, strings.Join(boards, ", "), p.Connector)
		default:
			continue
		}
		out = append(out, validate.Diagnostic{Code: CodePortNetMismatch, Severity: validate.SeverityError, Path: fmt.Sprintf("electronics.ports[%d].connector", i),
			Message: message, Remedy: validate.ElectronicsRemedy(CodePortNetMismatch)})
	}
	return out
}

// anyNetlist reports whether a board names a netlist.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func anyNetlist(b model.Bundle) bool {
	for _, board := range b.Electronics.Electronics.Boards {
		if strings.TrimSpace(board.Netlist) != "" {
			return true
		}
	}
	return false
}

// checkInterfaceNets checks the symbols with EM_IF against the signal nets
// of each interface: every signal net has a pin of at least one of them,
// and each of them has a pin on at least one signal net. So a pull-up or a
// test point on one signal may carry EM_IF.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkInterfaceNets() {
	covered := c.coveredNets()
	for _, h := range c.x.b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		if nets, marked := covered[h.ID]; marked {
			c.checkInterfaceCovered(h, nets)
		}
	}
}

// coveredNets checks each symbol with EM_IF against its interfaces and
// returns the nets the symbols of each interface reach, by interface ID.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) coveredNets() map[string]map[string]bool {
	covered := map[string]map[string]bool{}
	for _, s := range c.scan.Schematic.Symbols {
		nets := c.scan.Netlist.NetsOf(s.Reference)
		for _, h := range c.interfacesOf(s) {
			c.checkSymbolOnInterface(s, h, nets)
			covered[h.ID] = unionNets(covered[h.ID], nets)
		}
	}
	return covered
}

// unionNets adds the nets of more to nets.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unionNets(nets, more map[string]bool) map[string]bool {
	if nets == nil {
		nets = map[string]bool{}
	}
	for n := range more {
		nets[n] = true
	}
	return nets
}

// interfacesOf are the hardware interfaces the EM_IF of a symbol names.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) interfacesOf(s kicad.Symbol) []model.HardwareInterface {
	var out []model.HardwareInterface
	for _, id := range splitList(s.Properties[PropInterface]) {
		if h, ok := c.x.interfaces[id]; ok {
			out = append(out, h)
		}
	}
	return out
}

// checkSymbolOnInterface reports a symbol with EM_IF that has no pin on any
// signal net of the interface.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolOnInterface(s kicad.Symbol, h model.HardwareInterface, nets map[string]bool) {
	signals := signalNets(h)
	if len(signals) == 0 || len(missingNets(signals, nets)) < len(signals) {
		return
	}
	c.report(CodeInterfaceUnconnected, s.Source, fmt.Sprintf("symbol %s has EM_IF %s but no pin on any of its signal nets (%s)", s.Reference, h.ID, strings.Join(signals, ", ")))
}

// checkInterfaceCovered reports the signal nets of an interface that no
// symbol with its EM_IF has a pin on.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkInterfaceCovered(h model.HardwareInterface, nets map[string]bool) {
	if missing := missingNets(signalNets(h), nets); len(missing) > 0 {
		c.report(CodeInterfaceUnconnected, c.path, fmt.Sprintf("hardware interface %s: no symbol with EM_IF %s has a pin on %s on board %q", h.ID, h.ID, strings.Join(missing, ", "), c.scan.Board.ID))
	}
}

// signalNets are the nets of the signals of an interface, in model order.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func signalNets(h model.HardwareInterface) []string {
	var out []string
	for _, sig := range h.Signals {
		if net := strings.TrimSpace(sig.Net); net != "" {
			out = append(out, net)
		}
	}
	return out
}

// missingNets are the nets of want that nets lacks.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func missingNets(want []string, nets map[string]bool) []string {
	var out []string
	for _, n := range want {
		if !nets[n] {
			out = append(out, n)
		}
	}
	return out
}

// checkPowerPins reports each power input pin on a net that is no rail and
// no ground, and each rated supply pin on a rail outside its rating.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPowerPins() {
	ground := map[string]bool{}
	for _, g := range c.scan.Board.Grounds() {
		ground[strings.TrimSpace(g)] = true
	}
	for _, s := range c.scan.Schematic.Symbols {
		if !s.Power {
			c.checkSymbolPower(s, ground)
		}
	}
}

// checkSymbolPower checks the power and supply pins of one symbol.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSymbolPower(s kicad.Symbol, ground map[string]bool) {
	part, rated := c.x.parts[strings.TrimSpace(s.Properties[PropPart])]
	for _, p := range c.scan.Netlist.PinsOf(s.Reference) {
		c.checkPowerPin(s, p, ground)
		if rated && !ground[p.Net] {
			c.checkSupplyPin(s, p, part)
		}
	}
}

// checkPowerPin reports a power input pin that is on no rail or ground net.
// TRLC-LINKS: REQ-EMG-315
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPowerPin(s kicad.Symbol, p kicad.PinOnNet, ground map[string]bool) {
	if p.Type != "power_in" || ground[p.Net] {
		return
	}
	if _, rail := c.x.railOn(c.scan.Board.ID, p.Net); !rail {
		c.report(CodePowerPinUnrailed, s.Source, fmt.Sprintf("power input %s (pin %s) of %s is on net %q, which is no rail of the model and no ground net", p.Name, p.Pin, s.Reference, p.Net))
	}
}

// checkSupplyPin reports a rated supply pin of a part on a rail whose band
// leaves the rating.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSupplyPin(s kicad.Symbol, p kicad.PinOnNet, part model.Part) {
	rail, ok := c.x.railOn(c.scan.Board.ID, p.Net)
	if !ok {
		return
	}
	for _, rating := range part.SupplyPins {
		if strings.EqualFold(strings.TrimSpace(rating.Pin), p.Name) {
			c.checkRating(supplyCase{symbol: s, pin: p, rail: rail, rating: rating})
		}
	}
}

// supplyCase is a supply pin of a symbol on a rail, with the rating of the
// pin in its part.
type supplyCase struct {
	symbol kicad.Symbol
	pin    kicad.PinOnNet
	rail   model.Rail
	rating model.SupplyPin
}

// checkRating reports a rail band outside the rating of a supply pin.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkRating(k supplyCase) {
	s, p, rail, rating := k.symbol, k.pin, k.rail, k.rating
	low, high := rail.Band()
	over := high > rating.MaxV+1e-9
	under := rating.MinV != nil && low < *rating.MinV-1e-9
	if over || under {
		c.report(CodeSupplyVoltage, s.Source, fmt.Sprintf("supply pin %s of %s is on rail %q (%s to %s V), outside its rating %s", p.Name, s.Reference, rail.ID, fmtV(low), fmtV(high), ratingText(rating)))
	}
}

// ratingText describes the rating of a supply pin.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ratingText(r model.SupplyPin) string {
	if r.MinV == nil {
		return "up to " + fmtV(r.MaxV) + " V"
	}
	return fmtV(*r.MinV) + " to " + fmtV(r.MaxV) + " V"
}

// fmtV formats a voltage with at most three decimals.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func fmtV(v float64) string {
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 3, 64), "0"), ".")
}

// checkI2CBuses reports two parts with one I2C address on one bus: the
// parts with a pin on the SDA net of an I2C interface.
// TRLC-LINKS: REQ-EMG-317
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkI2CBuses() {
	for _, h := range c.x.b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		sda, ok := h.Signal("SDA")
		if strings.EqualFold(strings.TrimSpace(h.BusType), "i2c") && ok && strings.TrimSpace(sda.Net) != "" {
			c.checkBus(h, strings.TrimSpace(sda.Net))
		}
	}
}

// checkBus reports the parts on one SDA net whose address an earlier one
// has.
// TRLC-LINKS: REQ-EMG-317
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkBus(h model.HardwareInterface, net string) {
	first := map[int]string{}
	for _, s := range c.scan.Schematic.Symbols {
		part, ok := c.x.parts[strings.TrimSpace(s.Properties[PropPart])]
		if !ok || part.I2C == nil || !c.scan.Netlist.NetsOf(s.Reference)[net] {
			continue
		}
		if other, dup := first[part.I2C.Address]; dup {
			c.report(CodeI2CAddressDuplicate, s.Source, fmt.Sprintf("%s and %s both have I2C address 0x%02X on bus %s (net %s)", other, s.Reference, part.I2C.Address, h.ID, net))
			continue
		}
		first[part.I2C.Address] = s.Reference
	}
}
