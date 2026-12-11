// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The power tree of the electronics document (ADR-EMG-327). A rail with a
// supply is made by a regulator from another rail, so the demand of a rail
// is its own loads plus the input current of each regulator it feeds: an
// LDO draws its output current plus its quiescent current, a switching
// regulator Vout x Iout / (Vin,low x efficiency) plus its quiescent
// current, recursively. The budget of electronics.rail_overloaded is the
// demand with the rail's margin. An LDO needs its dropout between the low
// end of its input band and its nominal output (electronics.regulator_dropout),
// and the junction of a regulator part with thermal data stays below its
// maximum at the board's ambient temperature (electronics.regulator_thermal):
// Tj = Ta + P x thetaJA, with P = (Vin,high - Vout,low) x Iout + Vin,high x Iq
// for an LDO and Vout x Iout x (1/efficiency - 1) for a switching one, Iout
// the output demand with the margin.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the power tree rules.
const (
	codePowerTreeInvalid = "electronics.power_tree_invalid"
	codeRegulatorDropout = "electronics.regulator_dropout"
	codeRegulatorThermal = "electronics.regulator_thermal"
)

// powerTree computes the demand of each rail of a document.
type powerTree struct {
	e        model.ElectronicsModel
	rails    map[string]model.Rail
	parts    map[string]model.Part
	feeds    map[string][]string
	demand   map[string]float64
	visiting map[string]bool
	looped   map[string]bool
}

// newPowerTree indexes the rails, the parts and the rails each rail feeds.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func newPowerTree(e model.ElectronicsModel) *powerTree {
	t := &powerTree{e: e, rails: map[string]model.Rail{}, parts: map[string]model.Part{}, feeds: map[string][]string{},
		demand: map[string]float64{}, visiting: map[string]bool{}, looped: map[string]bool{}}
	for _, r := range e.Rails {
		t.rails[strings.TrimSpace(r.ID)] = r
		if r.Supply != nil {
			from := strings.TrimSpace(r.Supply.From)
			t.feeds[from] = append(t.feeds[from], strings.TrimSpace(r.ID))
		}
	}
	for _, p := range e.Parts {
		t.parts[strings.TrimSpace(p.ID)] = p
	}
	return t
}

// own is the sum of the loads a rail lists.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func own(r model.Rail) float64 {
	sum := 0.0
	for _, l := range r.Loads {
		sum += l.CurrentA
	}
	return sum
}

// Demand is the current a rail delivers: its loads and the input current
// of the regulators it feeds. A rail on a supply loop is marked looped and
// counts only its own loads.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (t *powerTree) Demand(id string) float64 {
	if d, ok := t.demand[id]; ok {
		return d
	}
	r := t.rails[id]
	if t.visiting[id] {
		t.looped[id] = true
		return own(r)
	}
	t.visiting[id] = true
	sum := own(r)
	for _, child := range t.feeds[id] {
		sum += t.inputCurrent(t.rails[child])
	}
	t.visiting[id] = false
	t.demand[id] = sum
	return sum
}

// inputCurrent is the current the regulator of a rail draws from the rail
// it is fed from.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (t *powerTree) inputCurrent(r model.Rail) float64 {
	out := t.Demand(strings.TrimSpace(r.ID))
	q := t.quiescent(r)
	if r.Supply.Kind != model.SupplySwitching {
		return out + q
	}
	low, _ := t.rails[strings.TrimSpace(r.Supply.From)].Band()
	if low <= 0 {
		return out + q
	}
	return r.NominalV*out/(low*r.Supply.Efficiency()) + q
}

// quiescent is the quiescent current of the regulator part of a rail.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (t *powerTree) quiescent(r model.Rail) float64 {
	if p, ok := t.regulatorPart(r); ok && p.Regulator != nil {
		return p.Regulator.QuiescentA
	}
	return 0
}

// regulatorPart is the part of a rail's supply.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (t *powerTree) regulatorPart(r model.Rail) (model.Part, bool) {
	if r.Supply == nil {
		return model.Part{}, false
	}
	p, ok := t.parts[strings.TrimSpace(r.Supply.Part)]
	return p, ok
}

// checkPowerTree reports the rails on a supply loop and, for each
// regulated rail, the dropout and the junction temperature of its
// regulator.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPowerTree(t *powerTree) {
	for i, r := range c.e.Rails {
		at := indexedPath("electronics.rails", i)
		t.Demand(strings.TrimSpace(r.ID))
		if t.looped[strings.TrimSpace(r.ID)] {
			c.add(Diagnostic{Code: codePowerTreeInvalid, Severity: SeverityError, Path: at + ".supply.from",
				Message: fmt.Sprintf("rail %q is on a supply loop: following supply.from leads back to it", r.ID)})
		}
		if r.Supply != nil {
			c.checkRegulator(at, regulatedRail{rail: r, tree: t})
		}
	}
}

// regulatedRail is a rail with a supply and the tree it is in.
type regulatedRail struct {
	rail model.Rail
	tree *powerTree
}

// input is the rail the supply draws from.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (g regulatedRail) input() (model.Rail, bool) {
	r, ok := g.tree.rails[strings.TrimSpace(g.rail.Supply.From)]
	return r, ok
}

// output is the output current of the regulator with the rail's margin.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (g regulatedRail) output() float64 {
	return g.tree.Demand(strings.TrimSpace(g.rail.ID)) * (1 + g.rail.Margin()/100)
}

// checkRegulator reports the dropout of an LDO and the junction
// temperature of a regulator part with thermal data.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkRegulator(at string, g regulatedRail) {
	in, ok := g.input()
	part, known := g.tree.regulatorPart(g.rail)
	if !ok || !known {
		return
	}
	if g.rail.Supply.Kind == model.SupplyLDO {
		c.checkDropout(at, g, regulator{in: in, part: part})
	}
	if part.Thermal != nil {
		c.checkThermal(at, g, regulator{in: in, part: part})
	}
}

// regulator is the input rail and the part of a regulated rail.
type regulator struct {
	in   model.Rail
	part model.Part
}

// checkDropout reports an LDO whose input band, at its low end, leaves
// less than the part's dropout above the nominal output.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkDropout(at string, g regulatedRail, reg regulator) {
	if reg.part.Regulator == nil || reg.part.Regulator.DropoutV <= 0 {
		return
	}
	low, _ := reg.in.Band()
	headroom := low - g.rail.NominalV
	if headroom < reg.part.Regulator.DropoutV-1e-9 {
		c.add(Diagnostic{Code: codeRegulatorDropout, Severity: SeverityError, Path: at + ".supply",
			Message: fmt.Sprintf("rail %q: its LDO %q has %s V from %q at %s V to %s V, less than its dropout of %s V", g.rail.ID, reg.part.ID, num(headroom), reg.in.ID, num(low), num(g.rail.NominalV), num(reg.part.Regulator.DropoutV))})
	}
}

// checkThermal reports a regulator whose estimated junction temperature
// exceeds its maximum at the ambient temperature of its board.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkThermal(at string, g regulatedRail, reg regulator) {
	power := dissipation(g, reg)
	ambient := c.ambientOf(g.rail)
	tj := ambient + power*reg.part.Thermal.ThetaJA
	if tj > reg.part.Thermal.MaxTjC+1e-9 {
		c.add(Diagnostic{Code: codeRegulatorThermal, Severity: SeverityError, Path: at + ".supply",
			Message: fmt.Sprintf("rail %q: regulator %q dissipates %s W at %s A out, so its junction reaches %s °C (ambient %s °C + %s °C/W), above its maximum of %s °C", g.rail.ID, reg.part.ID, num(power), num(g.output()), num(tj), num(ambient), num(reg.part.Thermal.ThetaJA), num(reg.part.Thermal.MaxTjC))})
	}
}

// dissipation is the power a regulator dissipates at its output demand
// with the margin.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func dissipation(g regulatedRail, reg regulator) float64 {
	out := g.output()
	_, vinHigh := reg.in.Band()
	if g.rail.Supply.Kind == model.SupplySwitching {
		return g.rail.NominalV * out * (1/g.rail.Supply.Efficiency() - 1)
	}
	voutLow, _ := g.rail.Band()
	q := 0.0
	if reg.part.Regulator != nil {
		q = reg.part.Regulator.QuiescentA
	}
	return (vinHigh-voutLow)*out + vinHigh*q
}

// ambientOf is the ambient temperature of a rail's board: its own board,
// else the board of its source block, else the only board, else 25 °C.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) ambientOf(r model.Rail) float64 {
	board := strings.TrimSpace(r.Board)
	if board == "" {
		board = c.blockBoard(strings.TrimSpace(r.Source))
	}
	for _, b := range c.e.Boards {
		if strings.TrimSpace(b.ID) == board || board == "" && len(c.e.Boards) == 1 {
			return b.Ambient()
		}
	}
	return model.DefaultAmbientC
}

// blockBoard is the board of a block, "" for none.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) blockBoard(id string) string {
	for _, b := range c.e.Blocks {
		if strings.TrimSpace(b.ID) == id {
			return strings.TrimSpace(b.Board)
		}
	}
	return ""
}

// feedsOf describes the regulator input currents a rail's demand holds.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (t *powerTree) feedsOf(id string) string {
	var parts []string
	for _, child := range t.feeds[id] {
		parts = append(parts, fmt.Sprintf("%s A for %s", num(t.inputCurrent(t.rails[child])), child))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}
