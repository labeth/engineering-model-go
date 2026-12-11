// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import "strings"

// The electronics document (ADR-EMG-310) holds the architecture of a circuit
// board at the level the model holds code: the board, its blocks (a KiCad
// hierarchical sheet each), the ports of the hardware interfaces, the power
// rails with their budgets, net classes, layout constraints, the parts that
// matter and the verifications. The schematic and layout detail (symbols,
// wiring inside a block, footprints, routing) stay in KiCad; internal/kicad
// reads them and internal/electronics checks them against this document.

// ElectronicsDocument is the optional electronics document,
// documents.electronics in engmod.yml.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsDocument struct {
	SchemaVersion int              `yaml:"schemaVersion" json:"schemaVersion"`
	Electronics   ElectronicsModel `yaml:"electronics" json:"electronics"`
}

// ElectronicsModel is the content of the electronics document.
// TRLC-LINKS: REQ-EMG-310
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsModel struct {
	Boards        []Board                   `yaml:"boards,omitempty" json:"boards,omitempty"`
	Blocks        []Block                   `yaml:"blocks,omitempty" json:"blocks,omitempty"`
	Ports         []Port                    `yaml:"ports,omitempty" json:"ports,omitempty"`
	Rails         []Rail                    `yaml:"rails,omitempty" json:"rails,omitempty"`
	NetClasses    []NetClass                `yaml:"netClasses,omitempty" json:"netClasses,omitempty"`
	Constraints   []LayoutConstraint        `yaml:"constraints,omitempty" json:"constraints,omitempty"`
	Parts         []Part                    `yaml:"parts,omitempty" json:"parts,omitempty"`
	Verifications []ElectronicsVerification `yaml:"verifications,omitempty" json:"verifications,omitempty"`
	Generate      ElectronicsOutputs        `yaml:"generate,omitempty" json:"generate,omitempty"`
}

// Board is a printed circuit board (BRD-*) and its KiCad sources: the root
// schematic sheet and, optionally, the XML netlist kicad-cli exports from it,
// which is the source of the nets. GroundNets are the nets that count as
// ground for the power pin check; empty means GND.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-311
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Board struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Layers       int      `yaml:"layers,omitempty" json:"layers,omitempty"`
	HardwareItem string   `yaml:"hardwareItem,omitempty" json:"hardwareItem,omitempty"`
	Schematic    string   `yaml:"schematic" json:"schematic"`
	Netlist      string   `yaml:"netlist,omitempty" json:"netlist,omitempty"`
	GroundNets   []string `yaml:"groundNets,omitempty" json:"groundNets,omitempty"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// Grounds are the ground nets of the board: GroundNets, else GND.
// TRLC-LINKS: REQ-EMG-315
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) Grounds() []string {
	if len(b.GroundNets) == 0 {
		return []string{"GND"}
	}
	return b.GroundNets
}

// Block is a functional block of a board (BLK-*): one KiCad hierarchical
// sheet, named by its sheet path (the sheet names from the root, /power/;
// / is the root sheet). It realizes functional units or hardware items and
// may be allocated requirements.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-312, REQ-EMG-313
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Block struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Board        string   `yaml:"board" json:"board"`
	Sheet        string   `yaml:"sheet" json:"sheet"`
	Realizes     []string `yaml:"realizes,omitempty" json:"realizes,omitempty"`
	Requirements []string `yaml:"requirements,omitempty" json:"requirements,omitempty"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// SheetPath is the normalized sheet path of the block: a leading and a
// trailing slash, so power and /power/ name the same sheet.
// TRLC-LINKS: REQ-EMG-312
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Block) SheetPath() string {
	return NormalizeSheetPath(b.Sheet)
}

// NormalizeSheetPath gives a KiCad sheet path a leading and a trailing
// slash; an empty path stays empty.
// TRLC-LINKS: REQ-EMG-312
// ENGMODEL-LINKS: FU-MODEL-LOADER
func NormalizeSheetPath(p string) string {
	p = strings.TrimSpace(p)
	inner := strings.Trim(p, "/")
	switch {
	case p == "":
		return ""
	case inner == "":
		return "/"
	}
	return "/" + inner + "/"
}

// Port is one pin of a hardware interface on a connector (PORT-*): the
// connector reference designator and pin number, the interface signal it
// carries and the KiCad net that signal is on.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-314
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Port struct {
	ID        string   `yaml:"id" json:"id"`
	Interface string   `yaml:"interface" json:"interface"`
	Connector string   `yaml:"connector" json:"connector"`
	Pin       string   `yaml:"pin" json:"pin"`
	Signal    string   `yaml:"signal" json:"signal"`
	Net       string   `yaml:"net" json:"net"`
	Direction string   `yaml:"direction,omitempty" json:"direction,omitempty"`
	Voltage   *float64 `yaml:"voltage,omitempty" json:"voltage,omitempty"`
}

// Rail is a power rail (RAIL-*): its net, nominal voltage and tolerance,
// the current it can deliver and the loads the blocks draw from it.
// MarginPct is the headroom the loads keep (default 20): the loads times
// 1 + MarginPct/100 must not exceed MaxCurrentA.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-315
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Rail struct {
	ID           string     `yaml:"id" json:"id"`
	Name         string     `yaml:"name,omitempty" json:"name,omitempty"`
	Net          string     `yaml:"net" json:"net"`
	NominalV     float64    `yaml:"nominalV" json:"nominalV"`
	TolerancePct float64    `yaml:"tolerancePct,omitempty" json:"tolerancePct,omitempty"`
	MaxCurrentA  float64    `yaml:"maxCurrentA" json:"maxCurrentA"`
	MarginPct    *float64   `yaml:"marginPct,omitempty" json:"marginPct,omitempty"`
	Source       string     `yaml:"source,omitempty" json:"source,omitempty"`
	Loads        []RailLoad `yaml:"loads,omitempty" json:"loads,omitempty"`
}

// DefaultRailMarginPct is the headroom of a rail without marginPct.
const DefaultRailMarginPct = 20.0

// Margin is the headroom of the rail in percent: MarginPct, else 20.
// TRLC-LINKS: REQ-EMG-315
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (r Rail) Margin() float64 {
	if r.MarginPct == nil {
		return DefaultRailMarginPct
	}
	return *r.MarginPct
}

// Band is the lowest and highest voltage of the rail: the nominal voltage
// less and plus its tolerance.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (r Rail) Band() (low, high float64) {
	delta := r.NominalV * r.TolerancePct / 100
	return r.NominalV - delta, r.NominalV + delta
}

// RailLoad is the current one block draws from a rail.
// TRLC-LINKS: REQ-EMG-315
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RailLoad struct {
	Block    string  `yaml:"block" json:"block"`
	CurrentA float64 `yaml:"currentA" json:"currentA"`
}

// NetClass is a class of nets (NC-*) by a KiCad wildcard pattern over net
// names (* and ?), with its voltage class.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-319
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type NetClass struct {
	ID           string `yaml:"id" json:"id"`
	Name         string `yaml:"name,omitempty" json:"name,omitempty"`
	Pattern      string `yaml:"pattern" json:"pattern"`
	VoltageClass string `yaml:"voltageClass,omitempty" json:"voltageClass,omitempty"`
}

// LayoutConstraint is a layout rule (CON-*) on a net class: a kind
// (track_width, clearance, ...), a value with its unit and bound, and the
// requirements or decisions it exists for. The generator writes it to the
// board's .kicad_dru.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-319
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type LayoutConstraint struct {
	ID       string   `yaml:"id" json:"id"`
	Kind     string   `yaml:"kind" json:"kind"`
	Value    float64  `yaml:"value" json:"value"`
	Unit     string   `yaml:"unit,omitempty" json:"unit,omitempty"`
	Bound    string   `yaml:"bound,omitempty" json:"bound,omitempty"`
	NetClass string   `yaml:"netClass" json:"netClass"`
	Reasons  []string `yaml:"reasons" json:"reasons"`
}

// Part is a part that matters to the model (PART-*): its identity, life
// cycle and export class, the rated voltage of its supply pins by pin name
// and, for an I2C device, its address on an interface.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Part struct {
	ID           string      `yaml:"id" json:"id"`
	MPN          string      `yaml:"mpn,omitempty" json:"mpn,omitempty"`
	Manufacturer string      `yaml:"manufacturer,omitempty" json:"manufacturer,omitempty"`
	Lifecycle    string      `yaml:"lifecycle,omitempty" json:"lifecycle,omitempty"`
	ExportClass  string      `yaml:"exportClass,omitempty" json:"exportClass,omitempty"`
	SupplyPins   []SupplyPin `yaml:"supplyPins,omitempty" json:"supplyPins,omitempty"`
	I2C          *I2CAddress `yaml:"i2c,omitempty" json:"i2c,omitempty"`
	Description  string      `yaml:"description,omitempty" json:"description,omitempty"`
}

// SupplyPin is the rated voltage of the supply pins of a part with one pin
// name (the name of the pin in the KiCad library symbol).
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SupplyPin struct {
	Pin  string   `yaml:"pin" json:"pin"`
	MinV *float64 `yaml:"minV,omitempty" json:"minV,omitempty"`
	MaxV float64  `yaml:"maxV" json:"maxV"`
}

// I2CAddress is the 7-bit address of an I2C device on a hardware interface.
// TRLC-LINKS: REQ-EMG-317
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type I2CAddress struct {
	Interface string `yaml:"interface" json:"interface"`
	Address   int    `yaml:"address" json:"address"`
}

// ElectronicsVerification is a verification of the board (VER-*): an ERC
// or DRC run, the netlist check, a simulation, a test or an inspection, the
// command that produces its evidence file and the requirements it verifies.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-320
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsVerification struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name,omitempty" json:"name,omitempty"`
	Kind         string   `yaml:"kind" json:"kind"`
	Board        string   `yaml:"board,omitempty" json:"board,omitempty"`
	Command      string   `yaml:"command,omitempty" json:"command,omitempty"`
	Evidence     string   `yaml:"evidence,omitempty" json:"evidence,omitempty"`
	Requirements []string `yaml:"requirements" json:"requirements"`
}

// ElectronicsOutputs names the files the engine generates from the
// electronics document: the KiCad custom design rules (.kicad_dru) of the
// constraints and the Rust constants of the interfaces. Each path is
// relative to the folder of engmod.yml.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsOutputs struct {
	KicadRules    string `yaml:"kicadRules,omitempty" json:"kicadRules,omitempty"`
	RustConstants string `yaml:"rustConstants,omitempty" json:"rustConstants,omitempty"`
}

// HardwareSignal is one signal of a hardware interface and the KiCad net
// that carries it.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type HardwareSignal struct {
	Name string `yaml:"name" json:"name"`
	Net  string `yaml:"net,omitempty" json:"net,omitempty"`
}

// Signal returns the signal of the interface with the name.
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (h HardwareInterface) Signal(name string) (HardwareSignal, bool) {
	for _, s := range h.Signals {
		if strings.EqualFold(strings.TrimSpace(s.Name), strings.TrimSpace(name)) {
			return s, true
		}
	}
	return HardwareSignal{}, false
}

// RequirementQuantity is the quantity of a parametric requirement: a named
// value with a unit and its limits (ADR-EMG-310).
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RequirementQuantity struct {
	Name string   `yaml:"name" json:"name"`
	Min  *float64 `yaml:"min,omitempty" json:"min,omitempty"`
	Max  *float64 `yaml:"max,omitempty" json:"max,omitempty"`
	Unit string   `yaml:"unit" json:"unit"`
}

// Bounded reports whether a quantity is set and has a min, a max or both.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (q *RequirementQuantity) Bounded() bool {
	return q != nil && (q.Min != nil || q.Max != nil)
}
