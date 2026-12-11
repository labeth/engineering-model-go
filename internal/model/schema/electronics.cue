// electronics.cue validates the optional electronics document,
// documents.electronics in engmod.yml (#ElectronicsDocument, ADR-EMG-310).
// The model holds the architecture of a board at the level it holds code:
// the board, its blocks, the ports of the hardware interfaces
// (architecture.hardwareInterfaces, with their signals), the power rails
// with their budgets, net classes, layout constraints, the parts that
// matter and the verifications. KiCad holds the symbols, the wiring inside a
// block, the footprints and the layout. Paths are relative to the folder of
// engmod.yml and stay inside it.
//
// The KiCad files carry the trace markers as properties: EM_BLOCK on each
// hierarchical sheet (inherited by the sheets below it; on a symbol it
// overrides its sheet), EM_IF (HWIF-*, comma separated), EM_REQ (REQ-*,
// comma separated) and EM_PART (PART-*) on symbols, with MPN and
// Manufacturer. internal/kicad reads the .kicad_sch files and the netlist;
// internal/electronics checks them (the electronics.* codes of
// docs/reference.md).
package model

// #Board is a printed circuit board: its root schematic sheet and the XML
// netlist kicad-cli exports from it (kicad-cli sch export netlist --format
// kicadxml), the only source of nets. Without a netlist the net checks do
// not run (electronics.netlist_missing). groundNets count as ground for the
// power pin check (default GND).
#Board: {
	id:            =~"^BRD-"
	name:          #NonEmpty
	layers?:       int & >0
	hardwareItem?: #NonEmpty
	schematic:     #NonEmpty & =~"\\.kicad_sch$"
	netlist?:      #NonEmpty
	groundNets?: [...#NonEmpty]
	description?: string
}

// #Block is a functional block: one hierarchical sheet, by its sheet path
// of sheet names from the root (/power/; / is the root sheet), the
// functional units (FU-*) or hardware items (HW-*) it realizes and the
// requirements allocated to it. A requirement allocated to a block (here or
// by its appliesTo) is implemented in hardware once the block's sheet has a
// part.
#Block: {
	id:        =~"^BLK-"
	name:      #NonEmpty
	board:     #NonEmpty
	sheet:     #NonEmpty
	realizes?: [...#NonEmpty]
	requirements?: [...#NonEmpty]
	description?: string
}

// #Port places a signal of a hardware interface on a connector pin: the
// connector reference designator, the pin number, the signal (one of the
// interface's signals) and the net, which must be the signal's net and the
// net the netlist puts the pin on (electronics.port_net_mismatch).
#Port: {
	id:         =~"^PORT-"
	interface:  #NonEmpty
	connector:  #NonEmpty
	pin:        #NonEmpty
	signal:     #NonEmpty
	net:        #NonEmpty
	direction?: "in" | "out" | "bidirectional" | "power" | "passive"
	voltage?:   number
}

// #RailLoad is the current one block draws from a rail, in amperes.
#RailLoad: {
	block:    #NonEmpty
	currentA: number & >=0
}

// #Rail is a power rail: its net, nominal voltage and tolerance, the
// current it delivers and its loads. The loads times 1 + marginPct/100
// (default 20) must not exceed maxCurrentA (electronics.rail_overloaded);
// every power input pin must sit on a rail or ground net
// (electronics.power_pin_unrailed).
#Rail: {
	id:            =~"^RAIL-"
	name?:         #NonEmpty
	net:           #NonEmpty
	nominalV:      number
	tolerancePct?: number & >=0
	maxCurrentA:   number & >0
	marginPct?:    number & >=0
	source?:       #NonEmpty
	loads?: [...#RailLoad]
}

// #NetClass is a class of nets by a KiCad wildcard pattern over net names
// (* and ?) and its voltage class.
#NetClass: {
	id:            =~"^NC-"
	name?:         #NonEmpty
	pattern:       #NonEmpty
	voltageClass?: #NonEmpty
}

// #LayoutConstraint is a layout rule on a net class, with the requirements
// or decisions it exists for. engkicad rules writes it to the .kicad_dru
// file of generate.kicadRules as a rule on A.NetName matching the class
// pattern; bound defaults to min (max for length, skew and via_count). The
// units are those KiCad 10 rules accept: mm, mil, in, and ps for a length
// or skew in time; via_count takes none (electronics.constraint_invalid).
#LayoutConstraint: {
	id:       =~"^CON-"
	kind:     "track_width" | "clearance" | "diff_pair_gap" | "length" | "skew" | "via_count" | "hole_size" | "creepage"
	value:    number & >=0
	unit?:    "mm" | "mil" | "in" | "ps"
	bound?:   "min" | "opt" | "max"
	netClass: #NonEmpty
	reasons: [#NonEmpty, ...#NonEmpty]
}

// #SupplyPin is the rated supply voltage of the pins of a part with one pin
// name of its KiCad library symbol.
#SupplyPin: {
	pin:   #NonEmpty
	minV?: number
	maxV:  number
}

// #I2CAddress is the 7-bit address of an I2C part on a hardware interface.
#I2CAddress: {
	interface: #NonEmpty
	address:   int & >=0 & <=127
}

// #Part is a part that matters: its identity (mpn, manufacturer), life
// cycle, export class, rated supply voltage per pin name and I2C address.
// The four identity fields are asked by electronics.part_incomplete, so a
// part can be listed before they are known.
#Part: {
	id:            =~"^PART-"
	mpn?:          #NonEmpty
	manufacturer?: #NonEmpty
	lifecycle?:    "active" | "nrnd" | "eol" | "obsolete" | "unknown"
	exportClass?:  #NonEmpty
	supplyPins?: [...#SupplyPin]
	i2c?:         #I2CAddress
	description?: string
}

// #ElectronicsVerification is a verification of a board: kind erc or drc
// (the evidence is the kicad-cli JSON report; passed without a violation of
// severity error), netlist (passed when the KiCad checks of the board report
// no error), simulation, test or inspection (the evidence is a result file
// of the usual formats). It verifies its requirements like a test does.
#ElectronicsVerification: {
	id:        =~"^VER-"
	name?:     #NonEmpty
	kind:      "erc" | "drc" | "netlist" | "simulation" | "test" | "inspection"
	board?:    #NonEmpty
	command?:  #NonEmpty
	evidence?: #NonEmpty
	requirements: [#NonEmpty, ...#NonEmpty]
}

// #ElectronicsOutputs names the files the engine generates: kicadRules the
// .kicad_dru of the constraints, rustConstants the Rust constants of the
// hardware interfaces (pins, I2C addresses, bus speeds). A file that differs
// from what the engine writes is electronics.generated_stale.
#ElectronicsOutputs: {
	kicadRules?:    #NonEmpty & =~"\\.kicad_dru$"
	rustConstants?: #NonEmpty & =~"\\.rs$"
}

#ElectronicsModel: {
	boards?: [...#Board]
	blocks?: [...#Block]
	ports?: [...#Port]
	rails?: [...#Rail]
	netClasses?: [...#NetClass]
	constraints?: [...#LayoutConstraint]
	parts?: [...#Part]
	verifications?: [...#ElectronicsVerification]
	generate?: #ElectronicsOutputs
}

#ElectronicsDocument: {
	schemaVersion: #SchemaVersion
	electronics:   #ElectronicsModel
}
