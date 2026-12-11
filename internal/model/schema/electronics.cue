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
//
// The design package fields (ADR-EMG-323): revision (the title block rev of
// the schematic and the board file), pcb (the .kicad_pcb), project (the
// .kicad_pro with the net classes; default the schematic's), rules (the
// generated .kicad_dru of this board, next to the project), bom (the
// kicad-cli BOM export per variant, {variant} in the path), ambientC (the
// ambient temperature of the thermal estimate, default 25), the assembly
// variants and the release package.
#Board: {
	id:            =~"^BRD-"
	name:          #NonEmpty
	layers?:       int & >0
	hardwareItem?: #NonEmpty
	schematic:     #NonEmpty & =~"\\.kicad_sch$"
	netlist?:      #NonEmpty
	groundNets?: [...#NonEmpty]
	revision?: #NonEmpty
	pcb?:      #NonEmpty & =~"\\.kicad_pcb$"
	project?:  #NonEmpty & =~"\\.kicad_pro$"
	rules?:    #NonEmpty & =~"\\.kicad_dru$"
	bom?:      #NonEmpty & =~"\\{variant\\}"
	ambientC?: number
	variants?: [...#BoardVariant]
	release?:     #BoardRelease
	description?: string
}

// #BoardVariant is an assembly variant: the KiCad 10 design variant of its
// name (the one default variant is KiCad's default), the references it does
// not fit and the parts it fits instead of the schematic's
// (electronics.variant_mismatch).
#BoardVariant: {
	name:     #NonEmpty
	default?: bool
	dnp?: [...#NonEmpty]
	substitutions?: [...#PartSubstitution]
	description?: string
}

// #PartSubstitution fits another part at one reference in a variant.
#PartSubstitution: {
	reference: #NonEmpty
	part:      #NonEmpty
}

// #BoardRelease is the design package engkicad release writes to dir with
// its manifest.json; outputs default to all of them. A board whose status
// is released is held to its manifest (electronics.release_*).
#BoardRelease: {
	status: "draft" | "released"
	dir:    #NonEmpty
	outputs?: [..."schematic_pdf" | "gerbers" | "drill" | "positions" | "bom" | "step" | "fab_drawing" | "assembly_drawing"]
}

// #BoardMate joins a connector of one board to a connector of another: pin
// a of one carries what the mated pin b of the other carries, by pinMap or
// pin for pin (electronics.mate_pin_mismatch).
#BoardMate: {
	id:         =~"^MATE-"
	interface?: #NonEmpty
	a: {board: #NonEmpty, connector: #NonEmpty}
	b: {board: #NonEmpty, connector: #NonEmpty}
	pinMap?: [...{a: #NonEmpty, b: #NonEmpty}]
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
	board?:     #NonEmpty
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
//
// supply names the regulator that makes the rail from the rail from; the
// power tree adds its input current to that rail (ADR-EMG-327), and the
// dropout and thermal checks read its part. board limits the rail to one
// board.
#Rail: {
	id:            =~"^RAIL-"
	name?:         #NonEmpty
	net:           #NonEmpty
	nominalV:      number
	tolerancePct?: number & >=0
	maxCurrentA:   number & >0
	marginPct?:    number & >=0
	source?:       #NonEmpty
	board?:        #NonEmpty
	supply?:       #RailSupply
	loads?: [...#RailLoad]
}

// #RailSupply is the regulator of a rail: kind ldo or switching, its part,
// the rail it draws from and the efficiency of a switching one (default
// 85 %).
#RailSupply: {
	kind:           "ldo" | "switching"
	part?:          #NonEmpty
	from:           #NonEmpty
	efficiencyPct?: number & >0 & <=100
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
// or decisions it exists for (a constraint without one is
// electronics.constraint_unreasoned). engkicad rules writes it to the .kicad_dru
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
	reasons?: [...#NonEmpty]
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
//
// The design package fields (ADR-EMG-323): footprint (the KiCad footprint
// library ID the symbols and the board use), value, alternates (second
// sources), lifecycleDecision (the accepted decision that keeps an eol or
// obsolete part, electronics.part_eol), thermal (thetaJA and maxTjC of the
// thermal estimate) and regulator (dropoutV and quiescentA of a regulator).
#Part: {
	id:                 =~"^PART-"
	mpn?:               #NonEmpty
	manufacturer?:      #NonEmpty
	footprint?:         #NonEmpty
	value?:             #NonEmpty
	lifecycle?:         "active" | "nrnd" | "eol" | "obsolete" | "unknown"
	lifecycleDecision?: #NonEmpty
	exportClass?:       #NonEmpty
	alternates?: [...{mpn: #NonEmpty, manufacturer: #NonEmpty}]
	supplyPins?: [...#SupplyPin]
	i2c?: #I2CAddress
	thermal?: {thetaJA: number & >0, maxTjC: number}
	regulator?: {dropoutV?: number & >=0, quiescentA?: number & >=0}
	description?: string
}

// #ElectronicsVerification is a verification of a board: kind erc or drc
// (the evidence is the kicad-cli JSON report; passed without a violation of
// severity error), netlist (passed when the KiCad checks of the board report
// no error), simulation, test or inspection (the evidence is a result file
// of the usual formats). It verifies its requirements like a test does.
//
// Kind release is the design package of its board: passed when the release
// checks report no error (ADR-EMG-324). A simulation with a measure reads
// the .meas value of that name from its ngspice output and passes within
// min..max. waivers accept ERC or DRC violations of a type for a reason.
#ElectronicsVerification: {
	id:        =~"^VER-"
	name?:     #NonEmpty
	kind:      "erc" | "drc" | "netlist" | "simulation" | "test" | "inspection" | "release"
	board?:    #NonEmpty
	command?:  #NonEmpty
	evidence?: #NonEmpty
	measure?: {name: #NonEmpty, min?: number, max?: number, unit?: #NonEmpty}
	waivers?: [...{type: #NonEmpty, match?: #NonEmpty, reason: #NonEmpty}]
	requirements: [#NonEmpty, ...#NonEmpty]
}

// #ElectronicsOutputs names the files the engine generates: kicadRules the
// .kicad_dru of the constraints; rustConstants, c, go, ts, py and sv the
// constants of the hardware interfaces (pins, I2C addresses, bus speeds) in
// Rust, a C header (C++ compatible), Go, TypeScript, Python and a
// SystemVerilog package. ownerUnit is the functional unit each generated
// source names in ENGMODEL-OWNER-UNIT. A file that differs from what the
// engine writes is electronics.generated_stale (ADR-EMG-328).
#ElectronicsOutputs: {
	ownerUnit?:     #NonEmpty & =~"^FU-"
	kicadRules?:    #NonEmpty & =~"\\.kicad_dru$"
	rustConstants?: #NonEmpty & =~"\\.rs$"
	c?:             #NonEmpty & =~"\\.h$"
	go?:            #NonEmpty & =~"\\.go$"
	ts?:            #NonEmpty & =~"\\.ts$"
	py?:            #NonEmpty & =~"\\.py$"
	sv?:            #NonEmpty & =~"\\.sv$"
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
	mates?: [...#BoardMate]
	generate?: #ElectronicsOutputs
}

#ElectronicsDocument: {
	schemaVersion: #SchemaVersion
	electronics:   #ElectronicsModel
}
