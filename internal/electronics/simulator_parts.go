// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The parts of a board that a simulator must cover (ADR-EMG-331): the
// active parts with an interface the firmware sees. A fitted IC (reference
// U or IC) that is not the regulator of a rail is one when its EM_IF names
// a hardware interface, when its part has an I2C address, or when one of
// its signal pins is on a net with a signal pin of another such IC (a bus,
// chip select, interrupt or GPIO line between the MCU and a device).
// Passives, connectors and power parts need no simulator. A part's
// firmwareVisible decides for every symbol of the part, whatever its
// reference.

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
)

// signalPinTypes are the KiCad pin types that carry a signal; power,
// passive, unspecified, free and no_connect pins do not.
var signalPinTypes = map[string]bool{"input": true, "output": true, "bidirectional": true, "tri_state": true,
	"open_collector": true, "open_emitter": true}

// visibility decides which parts of one board the firmware sees.
type visibility struct {
	x       *index
	scan    BoardScan
	power   map[string]bool
	grounds map[string]bool
	byRef   map[string]kicad.Symbol
}

// firmwareVisibleParts are the fitted symbols of a board, in schematic
// order, that a simulator of the board must cover.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func firmwareVisibleParts(x *index, scan BoardScan) []kicad.Symbol {
	v := visibility{x: x, scan: scan, power: supplyParts(x), grounds: map[string]bool{}, byRef: map[string]kicad.Symbol{}}
	for _, g := range scan.Board.Grounds() {
		v.grounds[strings.TrimSpace(g)] = true
	}
	for _, s := range scan.Schematic.Symbols {
		v.byRef[s.Reference] = s
	}
	var out []kicad.Symbol
	for _, s := range scan.Schematic.Symbols {
		if v.fitted(s) && v.visible(s) {
			out = append(out, s)
		}
	}
	return out
}

// supplyParts are the parts that regulate a rail.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func supplyParts(x *index) map[string]bool {
	out := map[string]bool{}
	for _, r := range x.b.Electronics.Electronics.Rails {
		if r.Supply != nil && strings.TrimSpace(r.Supply.Part) != "" {
			out[strings.TrimSpace(r.Supply.Part)] = true
		}
	}
	return out
}

// fitted reports whether a symbol is a part the default variant places on
// the board.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) fitted(s kicad.Symbol) bool {
	return !s.Power && s.OnBoard && !s.DNP
}

// visible reports whether the firmware sees a fitted symbol: its part's
// firmwareVisible, else an active IC with an interface.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) visible(s kicad.Symbol) bool {
	part, known := v.x.parts[strings.TrimSpace(s.Properties[PropPart])]
	if known && part.FirmwareVisible != nil {
		return *part.FirmwareVisible
	}
	if !v.activeIC(s) {
		return false
	}
	return v.hasInterface(s, known && part.I2C != nil) || v.sharesSignalNet(s)
}

// hasInterface reports whether an IC names a known hardware interface or its
// part has an I2C address.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) hasInterface(s kicad.Symbol, i2c bool) bool {
	return i2c || len(v.interfaces(s)) > 0
}

// activeIC reports whether a symbol is an IC that is no regulator of a
// rail.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) activeIC(s kicad.Symbol) bool {
	return icPrefixes[kicad.RefPrefix(s.Reference)] && !v.power[strings.TrimSpace(s.Properties[PropPart])]
}

// interfaces are the known hardware interfaces the EM_IF of a symbol names.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) interfaces(s kicad.Symbol) []string {
	var out []string
	for _, id := range splitList(s.Properties[PropInterface]) {
		if _, ok := v.x.interfaces[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// sharesSignalNet reports whether a signal pin of the symbol is on a net
// (no rail, ground or unconnected net) with a signal pin of another fitted
// active IC; false without a netlist.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) sharesSignalNet(s kicad.Symbol) bool {
	n := v.scan.Netlist
	if n == nil {
		return false
	}
	for _, p := range n.PinsOf(s.Reference) {
		if signalPinTypes[p.Type] && v.signalNet(p.Net) && v.otherIC(s.Reference, n.NetPins(p.Net)) {
			return true
		}
	}
	return false
}

// signalNet reports whether a net is no rail, ground or unconnected net of
// the board.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) signalNet(net string) bool {
	_, rail := v.x.railOn(v.scan.Board.ID, net)
	return !rail && !v.grounds[net] && !strings.HasPrefix(net, unconnectedPrefix)
}

// otherIC reports whether a pin of the net is a signal pin of another
// fitted active IC than ref.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) otherIC(ref string, pins []kicad.NetPin) bool {
	for _, p := range pins {
		if p.Ref != ref && signalPinTypes[p.Type] && v.fittedIC(p.Ref) {
			return true
		}
	}
	return false
}

// fittedIC reports whether a reference is a fitted active IC of the board.
// TRLC-LINKS: REQ-EMG-341
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (v visibility) fittedIC(ref string) bool {
	s, ok := v.byRef[ref]
	return ok && v.fitted(s) && v.activeIC(s)
}
