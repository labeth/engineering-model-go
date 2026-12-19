// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The model rules of the electronics document (ADR-EMG-310), which need no
// KiCad file: the references between its records and to the rest of the
// model, the signals of the ports, the rail budgets, the parametric
// requirements on rails, the completeness of the parts and the I2C
// addresses the parts declare. The rules that read the KiCad files are in
// internal/electronics. Every rule fires only on the opt-in electronics
// document, so none needs a rollout.

import (
	"fmt"
	"math"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the electronics model rules.
const (
	codeElectronicsReference = "electronics.reference_unknown"
	codePortSignalMismatch   = "electronics.port_signal_mismatch"
	codeSignalWithoutPort    = "electronics.signal_without_port"
	codeRailOverloaded       = "electronics.rail_overloaded"
	codeRailOutOfRequirement = "electronics.rail_out_of_requirement"
	codePartIncomplete       = "electronics.part_incomplete"
	codeI2CAddressDuplicate  = "electronics.i2c_address_duplicate"
	codeConstraintInvalid    = "electronics.constraint_invalid"
	electronicsDocumentKey   = "electronics"
)

// electronicsChecker runs the model rules of one electronics document.
type electronicsChecker struct {
	b     model.Bundle
	e     model.ElectronicsModel
	kinds map[string]string
	diags []Diagnostic
}

// ElectronicsDiagnostics reports the findings of the electronics document
// of b that the model alone decides.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-314, REQ-EMG-315, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318, REQ-EMG-319, REQ-EMG-326, REQ-EMG-328, REQ-EMG-331, REQ-EMG-334, REQ-EMG-335, REQ-EMG-339, REQ-EMG-361, REQ-EMG-374, REQ-EMG-375, REQ-EMG-376, REQ-EMG-377, REQ-EMG-379, REQ-EMG-380
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-ELECTRONICS-CHECKS
func ElectronicsDiagnostics(b model.Bundle) []Diagnostic {
	if !b.Sources.Has(electronicsDocumentKey) {
		return nil
	}
	c := &electronicsChecker{b: b, e: b.Electronics.Electronics, kinds: ElectronicsKinds(b)}
	c.checkReferences()
	c.checkPorts()
	c.checkRails()
	c.checkParts()
	c.checkPartLifecycle()
	c.checkConstraints()
	c.checkConstraintReasons()
	c.checkVariants()
	c.checkMates()
	c.checkDesignators()
	c.checkDatasheets()
	return c.diags
}

// ElectronicsKinds maps the IDs an electronics reference may name to their
// kind: the records of the electronics document, the requirements, the
// decisions, the functional units, the hardware items and interfaces.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-313
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-ELECTRONICS-CHECKS
func ElectronicsKinds(b model.Bundle) map[string]string {
	kinds := map[string]string{}
	add := func(kind string, ids ...string) {
		for _, id := range ids {
			kinds[strings.TrimSpace(id)] = kind
		}
	}
	a := b.Architecture.AuthoredArchitecture
	for _, x := range a.FunctionalUnits {
		add("functional_unit", x.ID)
	}
	for _, x := range a.HardwareItems {
		add("hardware_item", x.ID)
	}
	for _, x := range a.HardwareInterfaces {
		add("hardware_interface", x.ID)
	}
	for _, x := range b.Requirements.Requirements {
		add("requirement", x.ID)
	}
	for _, x := range b.Architecture.Decisions {
		add("decision", x.ID)
	}
	addElectronicsKinds(b.Electronics.Electronics, add)
	return kinds
}

// addElectronicsKinds adds the records of the electronics document.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-374
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func addElectronicsKinds(e model.ElectronicsModel, add func(kind string, ids ...string)) {
	add("board", idsOf(e.Boards, func(x model.Board) string { return x.ID })...)
	add("block", idsOf(e.Blocks, func(x model.Block) string { return x.ID })...)
	add("port", idsOf(e.Ports, func(x model.Port) string { return x.ID })...)
	add("rail", idsOf(e.Rails, func(x model.Rail) string { return x.ID })...)
	add("net_class", idsOf(e.NetClasses, func(x model.NetClass) string { return x.ID })...)
	add("layout_constraint", idsOf(e.Constraints, func(x model.LayoutConstraint) string { return x.ID })...)
	add("part", idsOf(e.Parts, func(x model.Part) string { return x.ID })...)
	add("electronics_verification", idsOf(e.Verifications, func(x model.ElectronicsVerification) string { return x.ID })...)
	add("board_mate", idsOf(e.Mates, func(x model.BoardMate) string { return x.ID })...)
	add("board_simulator", idsOf(e.Simulators, func(x model.BoardSimulator) string { return x.ID })...)
	add("datasheet", idsOf(e.Datasheets, func(x model.Datasheet) string { return x.ID })...)
}

// electronicsRef is one reference field of an electronics record: its path,
// the IDs it names, the kinds it takes and whether it is a list.
type electronicsRef struct {
	path  string
	ids   []string
	kinds []string
	list  bool
}

// oneRef is the reference of a single-valued field.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func oneRef(path, id string, kinds ...string) electronicsRef {
	return electronicsRef{path: path, ids: []string{id}, kinds: kinds}
}

// manyRef is the reference of a list field.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func manyRef(path string, ids []string, kinds ...string) electronicsRef {
	return electronicsRef{path: path, ids: ids, kinds: kinds, list: true}
}

// checkReferences reports each reference that names no record of a kind
// its field takes.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-313
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkReferences() {
	for _, r := range c.references() {
		for j, id := range r.ids {
			c.checkReference(r, j, strings.TrimSpace(id))
		}
	}
}

// checkReference reports one ID of a reference field.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-313
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkReference(r electronicsRef, j int, id string) {
	kind := c.kinds[id]
	for _, k := range r.kinds {
		if k == kind {
			return
		}
	}
	path := r.path
	if r.list {
		path = indexedPath(r.path, j)
	}
	what := "names nothing the model defines"
	if kind != "" {
		what = "is a " + kind
	}
	c.add(Diagnostic{Code: codeElectronicsReference, Severity: SeverityError, Path: path,
		Message: fmt.Sprintf("%q %s; the field takes a %s", id, what, strings.Join(r.kinds, " or "))})
}

// add records a diagnostic.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) add(d Diagnostic) {
	d.Remedy = ElectronicsRemedy(d.Code)
	c.diags = append(c.diags, d)
}

// references lists the reference fields of the document.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-313, REQ-EMG-374
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) references() []electronicsRef {
	var refs []electronicsRef
	refs = append(refs, c.boardAndBlockRefs()...)
	refs = append(refs, c.railAndPortRefs()...)
	refs = append(refs, c.designRefs()...)
	refs = append(refs, c.simulatorRefs()...)
	refs = append(refs, c.datasheetRefs()...)
	return append(refs, c.partAndVerificationRefs()...)
}

// simulatorRefs are the references of the board simulators: the board and
// the unit of an in-project simulator (ADR-EMG-331).
// TRLC-LINKS: REQ-EMG-339
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) simulatorRefs() []electronicsRef {
	var refs []electronicsRef
	for i, x := range c.e.Simulators {
		at := indexedPath("electronics.simulators", i)
		refs = append(refs, oneRef(at+".board", x.Board, "board"))
		refs = append(refs, optionalRef(at+".unit", x.Unit, "functional_unit")...)
	}
	return refs
}

// boardAndBlockRefs are the references of the boards and blocks.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-313
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) boardAndBlockRefs() []electronicsRef {
	var refs []electronicsRef
	for i, x := range c.e.Boards {
		refs = append(refs, optionalRef(indexedPath("electronics.boards", i)+".hardwareItem", x.HardwareItem, "hardware_item")...)
	}
	for i, x := range c.e.Blocks {
		at := indexedPath("electronics.blocks", i)
		refs = append(refs, oneRef(at+".board", x.Board, "board"), manyRef(at+".realizes", x.Realizes, "functional_unit", "hardware_item"),
			manyRef(at+".requirements", x.Requirements, "requirement"))
	}
	return refs
}

// railAndPortRefs are the references of the rails, ports and constraints.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-314, REQ-EMG-315
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) railAndPortRefs() []electronicsRef {
	var refs []electronicsRef
	for i, x := range c.e.Ports {
		refs = append(refs, oneRef(indexedPath("electronics.ports", i)+".interface", x.Interface, "hardware_interface"))
	}
	for i, x := range c.e.Rails {
		at := indexedPath("electronics.rails", i)
		refs = append(refs, optionalRef(at+".source", x.Source, "block")...)
		for j, l := range x.Loads {
			refs = append(refs, oneRef(indexedPath(at+".loads", j)+".block", l.Block, "block"))
		}
	}
	for i, x := range c.e.Constraints {
		at := indexedPath("electronics.constraints", i)
		refs = append(refs, oneRef(at+".netClass", x.NetClass, "net_class"), manyRef(at+".reasons", x.Reasons, "requirement", "decision"))
	}
	return refs
}

// partAndVerificationRefs are the references of the parts and
// verifications.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-317, REQ-EMG-320
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) partAndVerificationRefs() []electronicsRef {
	var refs []electronicsRef
	for i, x := range c.e.Parts {
		if x.I2C != nil {
			refs = append(refs, oneRef(indexedPath("electronics.parts", i)+".i2c.interface", x.I2C.Interface, "hardware_interface"))
		}
	}
	for i, x := range c.e.Verifications {
		at := indexedPath("electronics.verifications", i)
		refs = append(refs, manyRef(at+".requirements", x.Requirements, "requirement"))
		refs = append(refs, optionalRef(at+".board", x.Board, "board")...)
	}
	return refs
}

// optionalRef is the reference of an optional field, none when it is empty.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func optionalRef(path, id, kind string) []electronicsRef {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	return []electronicsRef{oneRef(path, id, kind)}
}

// hardwareInterfaces indexes the hardware interfaces by ID.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hardwareInterfaces(b model.Bundle) map[string]model.HardwareInterface {
	out := map[string]model.HardwareInterface{}
	for _, h := range b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		out[strings.TrimSpace(h.ID)] = h
	}
	return out
}

// checkPorts reports a port whose signal its interface does not have or
// whose net is not the signal's net, and a signal of an interface with
// ports that no port carries.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPorts() {
	interfaces := hardwareInterfaces(c.b)
	carried := map[string]bool{}
	for i, p := range c.e.Ports {
		h, ok := interfaces[strings.TrimSpace(p.Interface)]
		if !ok {
			continue
		}
		carried[h.ID] = true
		carried[h.ID+"|"+strings.ToUpper(strings.TrimSpace(p.Signal))] = true
		c.checkPortSignal(indexedPath("electronics.ports", i), p, h)
	}
	c.checkCarriedSignals(carried)
}

// checkPortSignal reports a port whose signal or net does not match its
// interface.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPortSignal(path string, p model.Port, h model.HardwareInterface) {
	s, ok := h.Signal(p.Signal)
	switch {
	case !ok:
		c.add(Diagnostic{Code: codePortSignalMismatch, Severity: SeverityError, Path: path + ".signal",
			Message: fmt.Sprintf("port %q carries signal %q, which hardware interface %q does not have (signals: %s)", p.ID, p.Signal, h.ID, signalNames(h))})
	case strings.TrimSpace(s.Net) != "" && strings.TrimSpace(s.Net) != strings.TrimSpace(p.Net):
		c.add(Diagnostic{Code: codePortSignalMismatch, Severity: SeverityError, Path: path + ".net",
			Message: fmt.Sprintf("port %q puts signal %s on net %q, but hardware interface %q has it on net %q", p.ID, s.Name, p.Net, h.ID, s.Net)})
	}
}

// signalNames lists the signal names of an interface.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func signalNames(h model.HardwareInterface) string {
	var names []string
	for _, s := range h.Signals {
		names = append(names, s.Name)
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// checkCarriedSignals warns at each signal of an interface with ports that
// no port carries.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkCarriedSignals(carried map[string]bool) {
	for i, h := range c.b.Architecture.AuthoredArchitecture.HardwareInterfaces {
		if carried[h.ID] {
			c.checkInterfaceSignals(indexedPath("authoredArchitecture.hardwareInterfaces", i), h, carried)
		}
	}
}

// checkInterfaceSignals warns at each signal of one interface that no port
// carries.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkInterfaceSignals(path string, h model.HardwareInterface, carried map[string]bool) {
	for j, s := range h.Signals {
		if !carried[h.ID+"|"+strings.ToUpper(strings.TrimSpace(s.Name))] {
			c.add(Diagnostic{Code: codeSignalWithoutPort, Severity: SeverityWarning, Path: indexedPath(path+".signals", j),
				Message: fmt.Sprintf("signal %s of hardware interface %q has ports for other signals but none for it", s.Name, h.ID)})
		}
	}
}

// checkRails reports a rail whose loads with its margin exceed its current
// and a rail outside a parametric voltage requirement that applies to it.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkRails() {
	byID := map[string]model.Rail{}
	tree := newPowerTree(c.e)
	for i, r := range c.e.Rails {
		byID[strings.TrimSpace(r.ID)] = r
		c.checkRailBudget(indexedPath("electronics.rails", i), r, tree)
	}
	c.checkPowerTree(tree)
	for i, r := range c.b.Requirements.Requirements {
		c.checkRailRequirement(indexedPath("requirements", i), r, byID)
	}
}

// checkRailBudget reports a rail whose demand (its loads and the input
// current of the regulators it feeds), with the margin, exceeds its
// maximum current.
// TRLC-LINKS: REQ-EMG-315, REQ-EMG-331
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkRailBudget(path string, r model.Rail, tree *powerTree) {
	id := strings.TrimSpace(r.ID)
	sum := tree.Demand(id)
	need := sum * (1 + r.Margin()/100)
	if need > r.MaxCurrentA+1e-9 {
		c.add(Diagnostic{Code: codeRailOverloaded, Severity: SeverityError, Path: path + ".loads",
			Message: fmt.Sprintf("rail %q: its loads draw %s A%s, %s A with the %s%% margin, more than its %s A", r.ID, num(sum), tree.feedsOf(id), num(need), num(r.Margin()), num(r.MaxCurrentA))})
	}
}

// num formats a value with at most four decimals.
// TRLC-LINKS: REQ-EMG-315
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func num(x float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", math.Round(x*1e4)/1e4), "0"), ".")
}

// checkRailRequirement reports each rail a parametric voltage requirement
// applies to whose band leaves the requirement's limits.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkRailRequirement(path string, req model.Requirement, rails map[string]model.Rail) {
	q := req.Quantity
	if q == nil || !strings.EqualFold(strings.TrimSpace(q.Unit), "V") {
		return
	}
	for _, target := range req.AppliesTo {
		r, ok := rails[strings.TrimSpace(target)]
		if !ok {
			continue
		}
		if low, high := r.Band(); outside(low, high, q) {
			c.add(Diagnostic{Code: codeRailOutOfRequirement, Severity: SeverityError, Path: path + ".quantity",
				Message: fmt.Sprintf("rail %q spans %s to %s V (%s V +/- %s%%), outside the %s of requirement %q", r.ID, num(low), num(high), num(r.NominalV), num(r.TolerancePct), limits(q), req.ID)})
		}
	}
}

// outside reports whether a band leaves the limits of a quantity.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func outside(low, high float64, q *model.RequirementQuantity) bool {
	below := q.Min != nil && low < *q.Min-1e-9
	above := q.Max != nil && high > *q.Max+1e-9
	return below || above
}

// limits describes the limits of a quantity.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func limits(q *model.RequirementQuantity) string {
	var parts []string
	if q.Min != nil {
		parts = append(parts, "min "+num(*q.Min))
	}
	if q.Max != nil {
		parts = append(parts, "max "+num(*q.Max))
	}
	return "limits " + strings.Join(parts, " and ") + " " + q.Unit
}

// checkParts reports a part without its identity fields and two parts with
// one I2C address on one interface.
// TRLC-LINKS: REQ-EMG-317, REQ-EMG-318
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkParts() {
	first := map[string]string{}
	layout := c.hasLayout()
	for i, p := range c.e.Parts {
		path := indexedPath("electronics.parts", i)
		if missing := missingPartFields(p, layout); len(missing) > 0 {
			c.add(Diagnostic{Code: codePartIncomplete, Severity: SeverityError, Path: path,
				Message: fmt.Sprintf("part %q lacks %s", p.ID, strings.Join(missing, ", "))})
		}
		c.checkPartAddress(path, p, first)
	}
}

// missingPartFields are the identity fields a part leaves out (a
// structured export determination gives the export class, ADR-EMG-338);
// once a board has a layout, a part needs its footprint and value too.
// TRLC-LINKS: REQ-EMG-318, REQ-EMG-326, REQ-EMG-391
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func missingPartFields(p model.Part, layout bool) []string {
	var missing []string
	fields := []struct{ name, value string }{{"mpn", p.MPN}, {"manufacturer", p.Manufacturer}, {"lifecycle", p.Lifecycle}, {"exportClass", partExportClass(p)}}
	if layout {
		fields = append(fields, struct{ name, value string }{"footprint", p.Footprint}, struct{ name, value string }{"value", p.Value})
	}
	for _, f := range fields {
		if strings.TrimSpace(f.value) == "" {
			missing = append(missing, f.name)
		}
	}
	return missing
}

// checkPartAddress reports a part whose I2C address an earlier part has on
// the same interface.
// TRLC-LINKS: REQ-EMG-317
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPartAddress(path string, p model.Part, first map[string]string) {
	if p.I2C == nil {
		return
	}
	key := fmt.Sprintf("%s|%d", strings.TrimSpace(p.I2C.Interface), p.I2C.Address)
	if other, dup := first[key]; dup {
		c.add(Diagnostic{Code: codeI2CAddressDuplicate, Severity: SeverityError, Path: path + ".i2c.address",
			Message: fmt.Sprintf("part %q has I2C address 0x%02X on %s, which part %q has already", p.ID, p.I2C.Address, p.I2C.Interface, other)})
		return
	}
	first[key] = p.ID
}

// checkConstraints reports a net class pattern a rule cannot hold and a
// constraint whose unit does not fit its kind.
// TRLC-LINKS: REQ-EMG-319
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkConstraints() {
	c.checkNetClassPatterns()
	for i, x := range c.e.Constraints {
		if problem := ConstraintUnitProblem(x); problem != "" {
			c.add(Diagnostic{Code: codeConstraintInvalid, Severity: SeverityError, Path: indexedPath("electronics.constraints", i) + ".unit",
				Message: fmt.Sprintf("constraint %q: %s", x.ID, problem)})
		}
	}
}

// checkNetClassPatterns reports a net class pattern a KiCad rule condition
// cannot hold.
// TRLC-LINKS: REQ-EMG-319
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkNetClassPatterns() {
	for i, nc := range c.e.NetClasses {
		if strings.ContainsAny(nc.Pattern, "'\"\\\n") {
			c.add(Diagnostic{Code: codeConstraintInvalid, Severity: SeverityError, Path: indexedPath("electronics.netClasses", i) + ".pattern",
				Message: fmt.Sprintf("net class %q: the pattern %q has a quote, backslash or newline, which a KiCad rule condition cannot hold", nc.ID, nc.Pattern)})
		}
	}
}

// ConstraintUnitProblem says why the unit of a layout constraint does not
// fit its kind, or "": via_count takes no unit, length and skew take a
// length or ps, every other kind a length (mm, mil or in).
// TRLC-LINKS: REQ-EMG-319
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-ELECTRONICS-CHECKS
func ConstraintUnitProblem(x model.LayoutConstraint) string {
	unit := strings.TrimSpace(x.Unit)
	if x.Kind == "via_count" {
		if unit != "" {
			return "via_count takes no unit"
		}
		return ""
	}
	if unit == "" {
		return x.Kind + " needs a unit (mm, mil or in)"
	}
	if unit == "ps" && !timedKinds[x.Kind] {
		return "only length and skew take ps"
	}
	return ""
}

// timedKinds are the constraint kinds that take a delay in ps.
var timedKinds = map[string]bool{"length": true, "skew": true}
