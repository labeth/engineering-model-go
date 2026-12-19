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
	// ambientMinC is the cold end of the board's ambient and internalRiseC
	// the rise of the air inside the enclosure over the outside, which the
	// part temperature check adds to the hot end of a profile
	// (ADR-EMG-338).
	ambientMinC?:   number
	internalRiseC?: number & >=0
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
//
// designators are the reference designators of the parts the block owns
// on its board (U1, J4, R1), so a reader of the model finds the block, and
// what it realizes, of the connector a port names without reading KiCad
// (ADR-EMG-333). A block may own several. Each is unique on its board
// (electronics.designator_duplicate); a connector one (J, P or CN) that no
// port of the board names is electronics.designator_unused; once a block of
// a board states designators, a port of that board whose connector no
// block states is electronics.port_designator_unowned (tier row WWWEE);
// and the schematic must have each as a symbol of the block
// (electronics.designator_block_mismatch).
#Block: {
	id:        =~"^BLK-"
	name:      #NonEmpty
	board:     #NonEmpty
	sheet:     #NonEmpty
	realizes?: [...#NonEmpty]
	requirements?: [...#NonEmpty]
	designators?: [...#NonEmpty]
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
// name of its KiCad library symbol, and where the rating was read.
#SupplyPin: {
	pin:     #NonEmpty
	minV?:   number
	maxV:    number
	source?: #ValueSource
}

// #I2CAddress is the 7-bit address of an I2C part on a hardware interface,
// and where the address was read.
#I2CAddress: {
	interface: #NonEmpty
	address:   int & >=0 & <=127
	source?:   #ValueSource
}

// #Datasheet is a document the values of parts come from (ADR-EMG-337): a
// datasheet, an errata sheet, a reference manual, an application note, a
// standard or a tool export, by its id (DS-*), with the title, maker,
// document number and revision as printed and the date of that revision
// (YYYY-MM-DD). url is where it is published (http or https), file the path
// of a pinned copy relative to the folder of engmod.yml (inside it; a local
// path is not checked for a file) and sha256 the hash of that copy; a
// datasheet has a url or a file. covers lists the MPNs or ordering-code
// patterns (* and ? wildcards, compared without case) it covers; a part
// whose datasheet covers another MPN is electronics.datasheet_mismatch.
#Datasheet: {
	id:            =~"^DS-"
	kind:          "datasheet" | "errata" | "reference_manual" | "app_note" | "standard" | "tool_export"
	title:         #NonEmpty
	manufacturer?: #NonEmpty
	number?:       #NonEmpty
	revision:      #NonEmpty
	date?:         #CalendarDate
	url?:          #NonEmpty & =~"^https?://[^\\s]+$"
	file?:         #ModelFilePath
	sha256?:       =~"^[0-9a-f]{64}$"
	covers?: [...#NonEmpty]
	description?: string
	if url == _|_ {
		file!: #ModelFilePath
	}
}

// #CalendarDate is a YYYY-MM-DD date.
#CalendarDate: #NonEmpty & =~"^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])$"

// #ModelFilePath is a path relative to the folder of engmod.yml that stays
// inside it: no leading slash, no .. segment, no backslash or colon.
#ModelFilePath: #NonEmpty & !~"^/" & !~"[\\\\:]" & !~"(^|/)\\.\\.(/|$)"

// #ValueSource says where the values of a group were read (ADR-EMG-337):
// doc (a datasheet record DS-*; the part's datasheet when absent), page (the
// 1-based page index of the PDF, as #page= of RFC 8118 opens it, not the
// printed page number, which label holds when it differs), ref (the table or
// figure, "Table 7.5 Electrical Characteristics"), row (the row label as
// printed), quote (the row text as printed, verbatim) and fromGraph (read
// off a curve). by is who extracted the values: a person (human), an AI agent
// (ai) or a tool (tool); agent names the model or tool and its version.
// page is required unless a tool extracted the values. verified is the
// person who checked the values against the page, and when; only a person
// sets it, never an agent or the engine (electronics.source_verified_not_person).
// A source an AI agent extracted from text, not from a graph, without a
// quote is electronics.source_quote_missing.
#ValueSource: {
	doc?:       #NonEmpty
	page?:      int & >=1
	label?:     #NonEmpty
	ref?:       #NonEmpty
	row?:       #NonEmpty
	quote?:     string
	fromGraph?: bool
	by:         "human" | "ai" | "tool"
	agent?:     #NonEmpty
	verified?: {by: #NonEmpty, on: #CalendarDate}
	if by != "tool" {
		page!: int & >=1
	}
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
//
// The datasheet fields (ADR-EMG-337): datasheet (the datasheet record DS-*
// of the part) and docs (the other records its values come from, such as
// errata and application notes); each supply pin entry, thermal, regulator
// and i2c has an optional source (#ValueSource) that says where its values
// were read. A part with supply pin, thermal or regulator values but no
// datasheet, other than values whose source names a doc, is
// electronics.datasheet_missing; a value group of a part with a datasheet
// without a source is electronics.value_unsourced.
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
	datasheet?: #NonEmpty
	docs?: [...#NonEmpty]
	supplyPins?: [...#SupplyPin]
	i2c?: #I2CAddress
	thermal?: {thetaJA: number & >0, maxTjC: number, source?: #ValueSource}
	regulator?: {dropoutV?: number & >=0, quiescentA?: number & >=0, source?: #ValueSource}
	// firmwareVisible says whether the firmware sees the part, so a
	// simulator of its board must cover it (ADR-EMG-331); without it the
	// checks decide from the board.
	firmwareVisible?: bool
	// tempRangeC, qualification and export are the qualification fields
	// of a part (ADR-EMG-338): the operating temperature range (ambient,
	// or junction) with where it was read, the temperature grade, the
	// qualification standard and screening, the approval against the
	// approved parts list, the source channel, the termination finish and
	// the export classification as a structured value.
	tempRangeC?:    #PartTempRange
	qualification?: #PartQualification
	export?:        #ExportDetermination
	description?:   string
}

// #PartTempRange is the operating temperature range of a part in degrees
// Celsius: of the ambient (tamb, the default), the junction (tj) or the
// case (tcase), and where each bound was read (source for both, or
// minSource and maxSource when the bounds come from two places: a datasheet
// and its page, or the DS-* record of ADR-EMG-337). It moves onto the
// datasheet operating values once they exist.
#PartTempRange: {
	param?:     "tamb" | "tj" | "tcase"
	min:        number
	max:        number
	source?:    #NonEmpty
	minSource?: #NonEmpty
	maxSource?: #NonEmpty
}

// #PartQualification is how a part is qualified and bought: its
// temperature grade, the qualification standard (AEC-Q100 grade 1,
// MIL-PRF-38535 QML-Q), the screening, the approval against the approved
// parts list (a decision for a nonstandard part), the source channel and
// the termination finish.
#PartQualification: {
	grade?:     "commercial" | "industrial" | "extended" | "automotive" | "military" | "space" | "uprated"
	standard?:  #NonEmpty
	screening?: #NonEmpty
	approval?:  #PartApproval
	channel?:   "manufacturer" | "authorised" | "franchised" | "broker"
	finish?:    #NonEmpty
}

// #PartApproval is the status of a part against the approved parts list,
// the list entry and the decision that approves a nonstandard or broker
// part.
#PartApproval: {
	status:    "preferred" | "approved" | "restricted" | "nonstandard" | "prohibited" | "pending"
	list?:     #ExtRef
	decision?: #ModelRef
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

// #BoardSimulator is a simulator of a board (ADR-EMG-329 to ADR-EMG-331).
// kind is its level: firmware_emulator runs the real firmware binary on an
// emulated MCU with simulated peripherals (Renode, QEMU), host_model runs
// the application on the host against simulated devices behind the HAL.
// source project is code of the functional unit unit: its source files
// carry the marker ENGMODEL-SIMULATES: <BRD-ID>: <part>, <part> naming the
// board and each part (reference designator or PART-*) they simulate.
// source external is a tool pinned to an exact version (and the digest of
// its release or image where it publishes one), with its platform or
// configuration file in the repository (config) and the parts it covers.
// A board without a simulator is electronics.simulator_missing and a part
// the firmware sees that no simulator covers simulator_part_uncovered
// (tier row DDWEE).
#BoardSimulator: {
	id:           =~"^SIM-"
	name?:        #NonEmpty
	board:        #NonEmpty
	kind:         "firmware_emulator" | "host_model"
	source:       "project" | "external"
	unit?:        #NonEmpty
	tool?:        #SimulatorTool
	config?:      #NonEmpty
	covers?:      [...#NonEmpty]
	command?:     #NonEmpty
	description?: string
	if source == "project" {
		unit:    #NonEmpty
		tool?:   error("an in-project simulator (source: project) has no tool: its code is the simulator")
		covers?: error("an in-project simulator (source: project) has no covers: the ENGMODEL-SIMULATES markers of its code name the parts")
	}
	if source == "external" {
		tool:   #SimulatorTool
		config: #NonEmpty
		unit?:  error("an external simulator (source: external) has no unit: name its tool, config and covers")
	}
}

// #SimulatorTool is the external tool of a simulator: its name, the exact
// version (a release such as 1.15.3; latest, a range or a wildcard is
// electronics.simulator_external_unpinned) and the digest of its release or
// image (sha256:<64 hex>) where the tool publishes one.
#SimulatorTool: {
	name:     #NonEmpty
	version?: #NonEmpty
	digest?:  #NonEmpty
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
	simulators?: [...#BoardSimulator]
	datasheets?: [...#Datasheet]
	generate?: #ElectronicsOutputs
}

#ElectronicsDocument: {
	schemaVersion: #SchemaVersion
	electronics:   #ElectronicsModel
}
