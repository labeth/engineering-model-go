// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"strings"
	"unicode"
)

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
	Mates         []BoardMate               `yaml:"mates,omitempty" json:"mates,omitempty"`
	Simulators    []BoardSimulator          `yaml:"simulators,omitempty" json:"simulators,omitempty"`
	Datasheets    []Datasheet               `yaml:"datasheets,omitempty" json:"datasheets,omitempty"`
	Generate      ElectronicsOutputs        `yaml:"generate,omitempty" json:"generate,omitempty"`
}

// Board is a printed circuit board (BRD-*) and its KiCad sources: the root
// schematic sheet and, optionally, the XML netlist kicad-cli exports from it,
// which is the source of the nets. GroundNets are the nets that count as
// ground for the power pin check; empty means GND. The design package
// fields (ADR-EMG-323) name the board file, the project file with its net
// classes, the generated rules KiCad reads next to it, the per-variant BOM
// exports, the revision, the ambient temperature of the thermal estimate,
// the assembly variants and the release package.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-311, REQ-EMG-323
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Board struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Layers       int      `yaml:"layers,omitempty" json:"layers,omitempty"`
	HardwareItem string   `yaml:"hardwareItem,omitempty" json:"hardwareItem,omitempty"`
	Schematic    string   `yaml:"schematic" json:"schematic"`
	Netlist      string   `yaml:"netlist,omitempty" json:"netlist,omitempty"`
	GroundNets   []string `yaml:"groundNets,omitempty" json:"groundNets,omitempty"`
	Revision     string   `yaml:"revision,omitempty" json:"revision,omitempty"`
	PCB          string   `yaml:"pcb,omitempty" json:"pcb,omitempty"`
	Project      string   `yaml:"project,omitempty" json:"project,omitempty"`
	Rules        string   `yaml:"rules,omitempty" json:"rules,omitempty"`
	BOM          string   `yaml:"bom,omitempty" json:"bom,omitempty"`
	AmbientC     *float64 `yaml:"ambientC,omitempty" json:"ambientC,omitempty"`
	// AmbientMinC is the cold end of the board's ambient and InternalRiseC
	// the rise of the air inside the enclosure (ADR-EMG-338).
	AmbientMinC   *float64       `yaml:"ambientMinC,omitempty" json:"ambientMinC,omitempty"`
	InternalRiseC *float64       `yaml:"internalRiseC,omitempty" json:"internalRiseC,omitempty"`
	Variants      []BoardVariant `yaml:"variants,omitempty" json:"variants,omitempty"`
	Release       *BoardRelease  `yaml:"release,omitempty" json:"release,omitempty"`
	Description   string         `yaml:"description,omitempty" json:"description,omitempty"`
}

// DefaultAmbientC is the ambient temperature of a board without ambientC.
const DefaultAmbientC = 25.0

// Ambient is the ambient temperature of the board in degrees Celsius:
// AmbientC, else 25.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) Ambient() float64 {
	if b.AmbientC == nil {
		return DefaultAmbientC
	}
	return *b.AmbientC
}

// ProjectFile is the KiCad project file of the board: Project, else the
// root schematic with the .kicad_pro extension.
// TRLC-LINKS: REQ-EMG-325
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) ProjectFile() string {
	if p := strings.TrimSpace(b.Project); p != "" {
		return p
	}
	return strings.TrimSuffix(strings.TrimSpace(b.Schematic), ".kicad_sch") + ".kicad_pro"
}

// DefaultVariantName is the name of the one variant of a board that lists
// none.
const DefaultVariantName = "default"

// AllVariants are the variants of the board: its variants, or one default
// variant with every part fitted when it lists none.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) AllVariants() []BoardVariant {
	if len(b.Variants) == 0 {
		return []BoardVariant{{Name: DefaultVariantName, Default: true}}
	}
	return b.Variants
}

// BOMFile is the BOM export of one variant: BOM with {variant} replaced by
// the variant name; "" when the board names no BOM.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) BOMFile(variant string) string {
	if strings.TrimSpace(b.BOM) == "" {
		return ""
	}
	return strings.ReplaceAll(strings.TrimSpace(b.BOM), "{variant}", variant)
}

// Released reports whether the board claims a released design package.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Board) Released() bool {
	return b.Release != nil && b.Release.Status == ReleaseStatusReleased
}

// BoardVariant is an assembly variant of a board: its name (the KiCad 10
// design variant of that name; the default variant is KiCad's default),
// the references it does not fit (DNP) and the parts it fits in place of
// the schematic's.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BoardVariant struct {
	Name          string             `yaml:"name" json:"name"`
	Default       bool               `yaml:"default,omitempty" json:"default,omitempty"`
	DNP           []string           `yaml:"dnp,omitempty" json:"dnp,omitempty"`
	Substitutions []PartSubstitution `yaml:"substitutions,omitempty" json:"substitutions,omitempty"`
	Description   string             `yaml:"description,omitempty" json:"description,omitempty"`
}

// PartSubstitution fits another part at one reference in a variant.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartSubstitution struct {
	Reference string `yaml:"reference" json:"reference"`
	Part      string `yaml:"part" json:"part"`
}

// The release states of a board: a draft package, or a released one whose
// manifest the checks hold to its files and sources.
const (
	ReleaseStatusDraft    = "draft"
	ReleaseStatusReleased = "released"
)

// The outputs a design package may contain (engkicad release).
const (
	OutputSchematicPDF    = "schematic_pdf"
	OutputGerbers         = "gerbers"
	OutputDrill           = "drill"
	OutputPositions       = "positions"
	OutputBOM             = "bom"
	OutputSTEP            = "step"
	OutputFabDrawing      = "fab_drawing"
	OutputAssemblyDrawing = "assembly_drawing"
)

// ReleaseOutputs are every output kind of a design package, in the order
// engkicad release writes them.
var ReleaseOutputs = []string{OutputSchematicPDF, OutputGerbers, OutputDrill, OutputPositions, OutputBOM, OutputSTEP, OutputFabDrawing, OutputAssemblyDrawing}

// BoardRelease is the design package of a board: its state, the folder
// engkicad release writes it to (with manifest.json) and the outputs it
// must contain; no outputs means all of them.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BoardRelease struct {
	Status  string   `yaml:"status" json:"status"`
	Dir     string   `yaml:"dir" json:"dir"`
	Outputs []string `yaml:"outputs,omitempty" json:"outputs,omitempty"`
}

// Required are the outputs the package must contain: Outputs, else all.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (r BoardRelease) Required() []string {
	if len(r.Outputs) == 0 {
		return ReleaseOutputs
	}
	return r.Outputs
}

// BoardMate joins a connector of one board to a connector of another (a
// cable or a board-to-board connector): pin a of one carries what pin b of
// the other carries, by PinMap or, without one, pin for pin.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BoardMate struct {
	ID        string    `yaml:"id" json:"id"`
	Interface string    `yaml:"interface,omitempty" json:"interface,omitempty"`
	A         MateEnd   `yaml:"a" json:"a"`
	B         MateEnd   `yaml:"b" json:"b"`
	PinMap    []PinPair `yaml:"pinMap,omitempty" json:"pinMap,omitempty"`
}

// MateEnd is one connector of a mate: its board and reference.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type MateEnd struct {
	Board     string `yaml:"board" json:"board"`
	Connector string `yaml:"connector" json:"connector"`
}

// PinPair is a pin of end a and the pin of end b it mates with.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PinPair struct {
	A string `yaml:"a" json:"a"`
	B string `yaml:"b" json:"b"`
}

// MatedPin is the pin of end b that pin a of end a mates with: by the pin
// map, else the same number.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (m BoardMate) MatedPin(a string) string {
	if len(m.PinMap) == 0 {
		return a
	}
	for _, p := range m.PinMap {
		if strings.TrimSpace(p.A) == a {
			return strings.TrimSpace(p.B)
		}
	}
	return ""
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
// may be allocated requirements. Designators are the reference designators
// of the parts it owns on its board (U1, J4, R1; ADR-EMG-333), so a reader
// finds the block of the connector a port names without reading KiCad.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-312, REQ-EMG-313, REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Block struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Board        string   `yaml:"board" json:"board"`
	Sheet        string   `yaml:"sheet" json:"sheet"`
	Realizes     []string `yaml:"realizes,omitempty" json:"realizes,omitempty"`
	Requirements []string `yaml:"requirements,omitempty" json:"requirements,omitempty"`
	Designators  []string `yaml:"designators,omitempty" json:"designators,omitempty"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// HasDesignator reports whether the block states the reference designator
// (compared without surrounding space, case-sensitive as KiCad compares
// references).
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (b Block) HasDesignator(designator string) bool {
	designator = strings.TrimSpace(designator)
	if designator == "" {
		return false
	}
	for _, d := range b.Designators {
		if strings.TrimSpace(d) == designator {
			return true
		}
	}
	return false
}

// BlockOfDesignator returns the block of the board that states the
// reference designator, and false when no block of the board states it.
// The checks hold a designator to one block of its board
// (electronics.designator_duplicate); were two to state it, the first is
// returned. The lists may be partial: false means no block states the
// designator, not that KiCad puts it in no block.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) BlockOfDesignator(board, designator string) (Block, bool) {
	board = strings.TrimSpace(board)
	for _, b := range e.Blocks {
		if strings.TrimSpace(b.Board) == board && b.HasDesignator(designator) {
			return b, true
		}
	}
	return Block{}, false
}

// connectorPrefixes are the reference prefixes of a connector.
var connectorPrefixes = map[string]bool{"J": true, "P": true, "CN": true}

// IsConnectorDesignator reports whether a reference designator names a
// connector: its letters before the first other character are J, P or CN
// (J4, P1, CN2).
// TRLC-LINKS: REQ-EMG-332, REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER
func IsConnectorDesignator(ref string) bool {
	ref = strings.TrimSpace(ref)
	if i := strings.IndexFunc(ref, func(r rune) bool { return !unicode.IsLetter(r) }); i >= 0 {
		ref = ref[:i]
	}
	return connectorPrefixes[ref]
}

// PortBoard returns the board of a port: its own board, else the one board
// of the model; a port without a board in a model of several boards has
// none, and PortBoard returns false.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) PortBoard(p Port) (string, bool) {
	if board := strings.TrimSpace(p.Board); board != "" {
		return board, true
	}
	if len(e.Boards) != 1 {
		return "", false
	}
	return strings.TrimSpace(e.Boards[0].ID), true
}

// PortBlock returns the block that owns the connector of a port: the block
// of the port's board (PortBoard) that states the connector's designator.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) PortBlock(p Port) (Block, bool) {
	board, ok := e.PortBoard(p)
	if !ok {
		return Block{}, false
	}
	return e.BlockOfDesignator(board, p.Connector)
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
// carries and the KiCad net that signal is on. Board names the board of
// the connector; a model with several boards names it, a port without one
// is on every board that has the connector.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-314
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Port struct {
	ID        string   `yaml:"id" json:"id"`
	Interface string   `yaml:"interface" json:"interface"`
	Board     string   `yaml:"board,omitempty" json:"board,omitempty"`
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
// 1 + MarginPct/100 must not exceed MaxCurrentA. Supply names the regulator
// that makes the rail from another rail, so the power tree adds its input
// current to that rail (ADR-EMG-327). Board limits the rail to one board;
// a rail without one is on every board.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-315
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Rail struct {
	ID           string      `yaml:"id" json:"id"`
	Name         string      `yaml:"name,omitempty" json:"name,omitempty"`
	Net          string      `yaml:"net" json:"net"`
	NominalV     float64     `yaml:"nominalV" json:"nominalV"`
	TolerancePct float64     `yaml:"tolerancePct,omitempty" json:"tolerancePct,omitempty"`
	MaxCurrentA  float64     `yaml:"maxCurrentA" json:"maxCurrentA"`
	MarginPct    *float64    `yaml:"marginPct,omitempty" json:"marginPct,omitempty"`
	Source       string      `yaml:"source,omitempty" json:"source,omitempty"`
	Board        string      `yaml:"board,omitempty" json:"board,omitempty"`
	Supply       *RailSupply `yaml:"supply,omitempty" json:"supply,omitempty"`
	Loads        []RailLoad  `yaml:"loads,omitempty" json:"loads,omitempty"`
}

// The kinds of regulator a rail supply is.
const (
	SupplyLDO       = "ldo"
	SupplySwitching = "switching"
)

// RailSupply is the regulator of a rail: an LDO or a switching regulator,
// its part (for the dropout, quiescent current and thermal data), the rail
// it draws from and, for a switching regulator, its efficiency in percent.
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RailSupply struct {
	Kind          string   `yaml:"kind" json:"kind"`
	Part          string   `yaml:"part,omitempty" json:"part,omitempty"`
	From          string   `yaml:"from" json:"from"`
	EfficiencyPct *float64 `yaml:"efficiencyPct,omitempty" json:"efficiencyPct,omitempty"`
}

// DefaultEfficiencyPct is the efficiency of a switching supply without
// efficiencyPct.
const DefaultEfficiencyPct = 85.0

// Efficiency is the efficiency of the supply as a fraction: 1 for an LDO
// (its input current is its output current), else EfficiencyPct/100
// (default 85 %).
// TRLC-LINKS: REQ-EMG-331
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (s RailSupply) Efficiency() float64 {
	switch {
	case s.Kind != SupplySwitching:
		return 1
	case s.EfficiencyPct == nil || *s.EfficiencyPct <= 0:
		return DefaultEfficiencyPct / 100
	}
	return *s.EfficiencyPct / 100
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
	Reasons  []string `yaml:"reasons,omitempty" json:"reasons,omitempty"`
}

// Part is a part that matters to the model (PART-*): its identity, life
// cycle and export class, the rated voltage of its supply pins by pin name
// and, for an I2C device, its address on an interface. The design package
// fields (ADR-EMG-323) are its KiCad footprint and value, its second
// sources, the accepted decision that keeps an end-of-life part, and the
// thermal and regulator data of the power checks. FirmwareVisible says
// whether the firmware sees the part, so a simulator of its board must cover
// it (ADR-EMG-331); without it the checks decide from the board. Datasheet
// (a DS-* record) and Docs are the documents its values were read from, and
// each value group says where in its Source (ADR-EMG-337).
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318, REQ-EMG-326, REQ-EMG-341, REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Part struct {
	ID                string          `yaml:"id" json:"id"`
	MPN               string          `yaml:"mpn,omitempty" json:"mpn,omitempty"`
	Manufacturer      string          `yaml:"manufacturer,omitempty" json:"manufacturer,omitempty"`
	Footprint         string          `yaml:"footprint,omitempty" json:"footprint,omitempty"`
	Value             string          `yaml:"value,omitempty" json:"value,omitempty"`
	Lifecycle         string          `yaml:"lifecycle,omitempty" json:"lifecycle,omitempty"`
	LifecycleDecision string          `yaml:"lifecycleDecision,omitempty" json:"lifecycleDecision,omitempty"`
	ExportClass       string          `yaml:"exportClass,omitempty" json:"exportClass,omitempty"`
	Alternates        []PartAlternate `yaml:"alternates,omitempty" json:"alternates,omitempty"`
	Datasheet         string          `yaml:"datasheet,omitempty" json:"datasheet,omitempty"`
	Docs              []string        `yaml:"docs,omitempty" json:"docs,omitempty"`
	SupplyPins        []SupplyPin     `yaml:"supplyPins,omitempty" json:"supplyPins,omitempty"`
	I2C               *I2CAddress     `yaml:"i2c,omitempty" json:"i2c,omitempty"`
	Thermal           *PartThermal    `yaml:"thermal,omitempty" json:"thermal,omitempty"`
	Regulator         *PartRegulator  `yaml:"regulator,omitempty" json:"regulator,omitempty"`
	FirmwareVisible   *bool           `yaml:"firmwareVisible,omitempty" json:"firmwareVisible,omitempty"`
	// TempRangeC, Qualification and Export are the qualification fields of
	// the part (ADR-EMG-338).
	TempRangeC    *PartTempRange       `yaml:"tempRangeC,omitempty" json:"tempRangeC,omitempty"`
	Qualification *PartQualification   `yaml:"qualification,omitempty" json:"qualification,omitempty"`
	Export        *ExportDetermination `yaml:"export,omitempty" json:"export,omitempty"`
	Description   string               `yaml:"description,omitempty" json:"description,omitempty"`
}

// EndOfLife reports whether the part's life cycle is eol or obsolete.
// TRLC-LINKS: REQ-EMG-326
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (p Part) EndOfLife() bool {
	switch strings.ToLower(strings.TrimSpace(p.Lifecycle)) {
	case "eol", "obsolete":
		return true
	}
	return false
}

// PartAlternate is a second source of a part: another MPN and maker that
// fit the same footprint.
// TRLC-LINKS: REQ-EMG-326
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartAlternate struct {
	MPN          string `yaml:"mpn" json:"mpn"`
	Manufacturer string `yaml:"manufacturer" json:"manufacturer"`
}

// PartThermal is the thermal data of a part: the junction-to-ambient
// thermal resistance on the board in degrees Celsius per watt and the
// maximum junction temperature, and where they were read.
// TRLC-LINKS: REQ-EMG-331, REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartThermal struct {
	ThetaJA float64      `yaml:"thetaJA" json:"thetaJA"`
	MaxTjC  float64      `yaml:"maxTjC" json:"maxTjC"`
	Source  *ValueSource `yaml:"source,omitempty" json:"source,omitempty"`
}

// PartRegulator is the data of a regulator part: its dropout voltage at
// full load and its quiescent (ground) current, and where they were read.
// TRLC-LINKS: REQ-EMG-331, REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartRegulator struct {
	DropoutV   float64      `yaml:"dropoutV,omitempty" json:"dropoutV,omitempty"`
	QuiescentA float64      `yaml:"quiescentA,omitempty" json:"quiescentA,omitempty"`
	Source     *ValueSource `yaml:"source,omitempty" json:"source,omitempty"`
}

// SupplyPin is the rated voltage of the supply pins of a part with one pin
// name (the name of the pin in the KiCad library symbol), and where the
// rating was read.
// TRLC-LINKS: REQ-EMG-316, REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SupplyPin struct {
	Pin    string       `yaml:"pin" json:"pin"`
	MinV   *float64     `yaml:"minV,omitempty" json:"minV,omitempty"`
	MaxV   float64      `yaml:"maxV" json:"maxV"`
	Source *ValueSource `yaml:"source,omitempty" json:"source,omitempty"`
}

// I2CAddress is the 7-bit address of an I2C device on a hardware
// interface, and where the address was read.
// TRLC-LINKS: REQ-EMG-317, REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type I2CAddress struct {
	Interface string       `yaml:"interface" json:"interface"`
	Address   int          `yaml:"address" json:"address"`
	Source    *ValueSource `yaml:"source,omitempty" json:"source,omitempty"`
}

// ElectronicsVerification is a verification of the board (VER-*): an ERC
// or DRC run, the netlist check, a simulation, a test or an inspection, the
// command that produces its evidence file and the requirements it verifies.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-320
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsVerification struct {
	ID           string             `yaml:"id" json:"id"`
	Name         string             `yaml:"name,omitempty" json:"name,omitempty"`
	Kind         string             `yaml:"kind" json:"kind"`
	Board        string             `yaml:"board,omitempty" json:"board,omitempty"`
	Command      string             `yaml:"command,omitempty" json:"command,omitempty"`
	Evidence     string             `yaml:"evidence,omitempty" json:"evidence,omitempty"`
	Measure      *SimulationMeasure `yaml:"measure,omitempty" json:"measure,omitempty"`
	Waivers      []ReportWaiver     `yaml:"waivers,omitempty" json:"waivers,omitempty"`
	Requirements []string           `yaml:"requirements" json:"requirements"`
}

// The verification kinds the engine decides itself.
const (
	VerificationERC        = "erc"
	VerificationDRC        = "drc"
	VerificationNetlist    = "netlist"
	VerificationSimulation = "simulation"
	VerificationRelease    = "release"
)

// SimulationMeasure is the measure a simulation result must hold: a
// .meas name of the ngspice output and its limits.
// TRLC-LINKS: REQ-EMG-333
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SimulationMeasure struct {
	Name string   `yaml:"name" json:"name"`
	Min  *float64 `yaml:"min,omitempty" json:"min,omitempty"`
	Max  *float64 `yaml:"max,omitempty" json:"max,omitempty"`
	Unit string   `yaml:"unit,omitempty" json:"unit,omitempty"`
}

// ReportWaiver accepts the KiCad ERC or DRC violations of one type (and,
// with Match, whose description or items hold that text) for a reason.
// TRLC-LINKS: REQ-EMG-324, REQ-EMG-329
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ReportWaiver struct {
	Type   string `yaml:"type" json:"type"`
	Match  string `yaml:"match,omitempty" json:"match,omitempty"`
	Reason string `yaml:"reason" json:"reason"`
}

// The levels of a board simulator (ADR-EMG-329): a firmware emulator runs
// the real firmware binary on an emulated MCU with simulated peripherals
// (Renode, QEMU); a host board model runs the application on the host
// against simulated devices behind the HAL.
const (
	SimulatorFirmwareEmulator = "firmware_emulator"
	SimulatorHostModel        = "host_model"
)

// Where a board simulator comes from (ADR-EMG-331): code of a functional
// unit of the project, or an external tool with a pinned version and a
// platform or configuration file in the repository.
const (
	SimulatorSourceProject  = "project"
	SimulatorSourceExternal = "external"
)

// BoardSimulator is a simulator of a board (SIM-*): its level (kind), its
// source and, for a simulator in the project, the functional unit whose
// code carries the ENGMODEL-SIMULATES markers of the board and its parts;
// for an external simulator, the tool, its configuration file and the
// parts it covers (covers: reference designators or PART-* IDs). Command
// says how to run it.
// TRLC-LINKS: REQ-EMG-339
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BoardSimulator struct {
	ID          string         `yaml:"id" json:"id"`
	Name        string         `yaml:"name,omitempty" json:"name,omitempty"`
	Board       string         `yaml:"board" json:"board"`
	Kind        string         `yaml:"kind" json:"kind"`
	Source      string         `yaml:"source" json:"source"`
	Unit        string         `yaml:"unit,omitempty" json:"unit,omitempty"`
	Tool        *SimulatorTool `yaml:"tool,omitempty" json:"tool,omitempty"`
	Config      string         `yaml:"config,omitempty" json:"config,omitempty"`
	Covers      []string       `yaml:"covers,omitempty" json:"covers,omitempty"`
	Command     string         `yaml:"command,omitempty" json:"command,omitempty"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
}

// External reports whether the simulator is an external tool.
// TRLC-LINKS: REQ-EMG-339
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (s BoardSimulator) External() bool {
	return strings.TrimSpace(s.Source) == SimulatorSourceExternal
}

// SimulatorTool is the external tool of a simulator: its name, the exact
// version it is pinned to and, where the tool publishes one, the digest of
// its release or image (sha256:<hex>).
// TRLC-LINKS: REQ-EMG-342
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SimulatorTool struct {
	Name    string `yaml:"name" json:"name"`
	Version string `yaml:"version,omitempty" json:"version,omitempty"`
	Digest  string `yaml:"digest,omitempty" json:"digest,omitempty"`
}

// ElectronicsOutputs names the files the engine generates from the
// electronics document: the KiCad custom design rules (.kicad_dru) of the
// constraints and the constants of the hardware interfaces in Rust, C (a
// header that C++ includes too), Go, TypeScript, Python and SystemVerilog.
// OwnerUnit is the functional unit that owns the generated code; each
// generated source names it in ENGMODEL-OWNER-UNIT (ADR-EMG-328). Each path
// is relative to the folder of engmod.yml.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321, REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ElectronicsOutputs struct {
	OwnerUnit     string `yaml:"ownerUnit,omitempty" json:"ownerUnit,omitempty"`
	KicadRules    string `yaml:"kicadRules,omitempty" json:"kicadRules,omitempty"`
	RustConstants string `yaml:"rustConstants,omitempty" json:"rustConstants,omitempty"`
	C             string `yaml:"c,omitempty" json:"c,omitempty"`
	Go            string `yaml:"go,omitempty" json:"go,omitempty"`
	TS            string `yaml:"ts,omitempty" json:"ts,omitempty"`
	Py            string `yaml:"py,omitempty" json:"py,omitempty"`
	SV            string `yaml:"sv,omitempty" json:"sv,omitempty"`
}

// HardwareSignal is one signal of a hardware interface and the KiCad net
// that carries it. OpenDrain marks a signal that needs a pull-up resistor
// (the signals of an I2C interface need one without it).
// TRLC-LINKS: REQ-EMG-314
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type HardwareSignal struct {
	Name      string `yaml:"name" json:"name"`
	Net       string `yaml:"net,omitempty" json:"net,omitempty"`
	OpenDrain bool   `yaml:"openDrain,omitempty" json:"openDrain,omitempty"`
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
