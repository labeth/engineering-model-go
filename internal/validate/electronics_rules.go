// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// electronicsRemedies say how to fix each finding of the electronics rules
// (ADR-EMG-310): the model rules of this package and the KiCad checks of
// internal/electronics, which read them with ElectronicsRemedy.
var electronicsRemedies = map[string]string{
	"electronics.reference_unknown":           "name a record the model defines, of the kind the field takes",
	"electronics.port_signal_mismatch":        "give the port a signal of its interface and that signal's net, or add the signal to the interface",
	"electronics.signal_without_port":         "add a port for the signal on the connector, or remove the signal from the interface",
	"electronics.rail_overloaded":             "raise the rail's maxCurrentA (a larger regulator), lower the loads or move a load to another rail",
	"electronics.rail_out_of_requirement":     "tighten the rail's tolerance or change its nominal voltage, or correct the requirement's quantity",
	"electronics.part_incomplete":             "fill in the part's mpn, manufacturer, lifecycle and exportClass",
	"electronics.i2c_address_duplicate":       "give each part on the bus its own address (address pins), or move one to another bus",
	"electronics.constraint_invalid":          "use a unit the constraint kind takes (mm, mil or in; ps only for length and skew; none for via_count) and a net class pattern without quotes or backslashes",
	"electronics.kicad_unreadable":            "keep the KiCad file a regular file inside the model folder, within the size limit, and let KiCad save it again",
	"electronics.netlist_missing":             "export the netlist (kicad-cli sch export netlist --format kicadxml -o <board>.net.xml <root>.kicad_sch) and name it in the board's netlist",
	"electronics.netlist_stale":               "export the netlist again from the current schematic",
	"electronics.sheet_orphan":                "set the EM_BLOCK property of the sheet to its block",
	"electronics.block_marker_missing":        "set the EM_BLOCK property of the sheet to the block that names it",
	"electronics.symbol_orphan":               "place the symbol on a sheet of a block, or set its EM_BLOCK property",
	"electronics.link_unknown":                "name a record the model defines: EM_BLOCK a BLK-*, EM_IF a HWIF-*, EM_REQ a REQ-*, EM_PART a PART-*",
	"electronics.block_sheet_mismatch":        "make the block's sheet the sheet path that carries its EM_BLOCK",
	"electronics.port_net_mismatch":           "wire the connector pin to the port's net, or correct the port's pin or net in the model",
	"electronics.interface_net_unconnected":   "connect a part with the EM_IF to each signal net of the interface, or correct the EM_IF",
	"electronics.power_pin_unrailed":          "connect the power input to a rail of the model, or model the rail (or list the net in the board's groundNets)",
	"electronics.supply_voltage_out_of_range": "supply the pin from a rail within the part's rated voltage, or correct the rating",
	"electronics.part_mismatch":               "make the symbol's MPN the part's mpn, or link the symbol to the right part",
	"electronics.symbol_part_incomplete":      "add the Manufacturer property next to the MPN",
	"electronics.generated_stale":             "regenerate the file: engkicad rules or engkicad rust",
	"architecture.interface_one_sided":        remedyInterfaceOneSided,
}

// remedyInterfaceOneSided is the remedy of architecture.interface_one_sided,
// which the trace reports.
const remedyInterfaceOneSided = "implement the interface on both sides: link the driver code with // ENGMODEL-LINKS: HWIF-..., or put a port or a symbol with EM_IF on the board; an interface that one side does not need is removed or split"

// ElectronicsRemedy returns the remedy of an electronics code, or "".
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-ELECTRONICS-CHECKS
func ElectronicsRemedy(code string) string {
	return electronicsRemedies[code]
}

// The severities of the electronics rules, which no tier row keys.
const (
	electronicsError   = "error, every tier"
	electronicsWarning = "warning, every tier"
)

// electronicsRuleDocs describe the electronics rules for the reference.
var electronicsRuleDocs = []RuleDoc{
	{Code: "electronics.reference_unknown", Severity: electronicsError, At: "`electronics.<list>[i].<field>`",
		Rule: "a field of the electronics document that names no record, or a record of a kind the field does not take: a block's `board` (BRD-*), `realizes` (FU-* or HW-*) and `requirements`; a port's `interface` (HWIF-*); a rail's `source` and the `block` of its loads; a constraint's `netClass` and `reasons` (REQ-* or a decision); a part's `i2c.interface`; a verification's `requirements` and `board`. Asked only of a model with `documents.electronics` (ADR-EMG-310)"},
	{Code: "electronics.port_signal_mismatch", Severity: electronicsError, At: "`electronics.ports[i].signal`, `.net`",
		Rule: "a port whose `signal` is not a signal of its interface, or whose `net` is not that signal's `net`"},
	{Code: "electronics.signal_without_port", Severity: electronicsWarning, At: "`authoredArchitecture.hardwareInterfaces[i].signals[j]`",
		Rule: "a signal of an interface that has ports for other signals but none for it"},
	{Code: "electronics.rail_overloaded", Severity: electronicsError, At: "`electronics.rails[i]`",
		Rule: "a rail whose loads, with the margin, exceed its maximum current: sum(`loads[].currentA`) × (1 + `marginPct`/100) > `maxCurrentA`; `marginPct` defaults to 20"},
	{Code: "electronics.rail_out_of_requirement", Severity: electronicsError, At: "`requirements[i].quantity`",
		Rule: "a `kind: parametric` requirement with `quantity.unit: V` that applies to a rail whose band (`nominalV` ± `tolerancePct`) leaves `quantity.min`..`quantity.max`"},
	{Code: "electronics.part_incomplete", Severity: electronicsError, At: "`electronics.parts[i]`",
		Rule: "a part without `mpn`, `manufacturer`, `lifecycle` or `exportClass`"},
	{Code: "electronics.i2c_address_duplicate", Severity: electronicsError, At: "`electronics.parts[i].i2c.address`, a symbol of the schematic",
		Rule: "two parts with one 7-bit I2C address on one interface (model), or two symbols whose parts have one address on one SDA net of the netlist (KiCad)"},
	{Code: "electronics.constraint_invalid", Severity: electronicsError, At: "`electronics.constraints[i].unit`, `electronics.netClasses[i].pattern`",
		Rule: "a layout constraint whose unit does not fit its kind (`via_count` takes none, `length` and `skew` a length or `ps`, every other kind `mm`, `mil` or `in`), or a net class pattern with a quote, backslash or newline, which a KiCad rule condition cannot hold"},
	{Code: "electronics.kicad_unreadable", Severity: electronicsError, At: "the KiCad file",
		Rule: "a schematic sheet or netlist that cannot be read: missing, not a regular file, a symlink or behind a symlinked folder, outside the model folder, larger than 8 MiB, more than 512 sheet files or 32 levels, a sheet cycle, unbalanced s-expressions, more than 256 nested lists or 4 Mi nodes, or XML that does not parse"},
	{Code: "electronics.netlist_missing", Severity: electronicsWarning, At: "`electronics.boards[i].netlist`",
		Rule: "a board without a netlist: the port, interface net, power pin, supply voltage and I2C bus checks need the connectivity of the XML netlist and do not run"},
	{Code: "electronics.netlist_stale", Severity: electronicsError, At: "`electronics.boards[i].netlist`",
		Rule: "a netlist whose component references are not the schematic's"},
	{Code: "electronics.sheet_orphan", Severity: electronicsError, At: "a sheet of the schematic",
		Rule: "a sheet below the root with no `EM_BLOCK`, no block that names it and no parent sheet below the root with an `EM_BLOCK`"},
	{Code: "electronics.block_marker_missing", Severity: electronicsError, At: "a sheet of the schematic",
		Rule: "a sheet below the root that a block names in `sheet` but that has no `EM_BLOCK` of its own or from a parent sheet below the root: the schematic must carry the link"},
	{Code: "electronics.symbol_orphan", Severity: electronicsError, At: "a symbol of the schematic",
		Rule: "a symbol that is in no block: no `EM_BLOCK` of its own and its sheet is in none. Power symbols (reference starting with `#`) are left out"},
	{Code: "electronics.link_unknown", Severity: electronicsError, At: "a sheet or symbol of the schematic",
		Rule: "an `EM_BLOCK`, `EM_IF`, `EM_REQ` or `EM_PART` value that names no BLK-*, HWIF-*, REQ-* or PART-* record of the model"},
	{Code: "electronics.block_sheet_mismatch", Severity: electronicsError, At: "a sheet, `electronics.blocks[i].sheet`",
		Rule: "a sheet whose `EM_BLOCK` names a block of another sheet, or a block whose `sheet` the schematic of its board does not have"},
	{Code: "electronics.port_net_mismatch", Severity: electronicsError, At: "`electronics.ports[i]`",
		Rule: "a port whose connector pin is on another net in the netlist (swapped or misrouted pins), or whose connector or pin the netlist does not have"},
	{Code: "electronics.interface_net_unconnected", Severity: electronicsError, At: "a symbol of the schematic, `electronics.boards[i]`",
		Rule: "a symbol with `EM_IF` that has no pin on any signal net of the interface, or a signal net of an interface that no symbol with its `EM_IF` has a pin on; a pull-up or a test point on one signal may carry `EM_IF`"},
	{Code: "electronics.power_pin_unrailed", Severity: electronicsError, At: "a symbol of the schematic",
		Rule: "a `power_in` pin on a net that is no rail of the model and no ground net of the board (`groundNets`, default `GND`)"},
	{Code: "electronics.supply_voltage_out_of_range", Severity: electronicsError, At: "a symbol of the schematic",
		Rule: "a supply pin of a symbol's part (`EM_PART`, `supplyPins` by pin name) on a rail whose band leaves `minV`..`maxV`"},
	{Code: "electronics.part_mismatch", Severity: electronicsError, At: "a symbol of the schematic",
		Rule: "a symbol whose `MPN` is not the `mpn` of its `EM_PART`"},
	{Code: "electronics.symbol_part_incomplete", Severity: electronicsWarning, At: "a symbol of the schematic",
		Rule: "a symbol with an `MPN` but no `Manufacturer`"},
	{Code: "electronics.generated_stale", Severity: electronicsError, At: "`electronics.generate.kicadRules`, `.rustConstants`",
		Rule: "a generated file (the KiCad custom rules or the Rust constants) that differs from what the model generates"},
	{Code: "architecture.interface_one_sided", At: "`authoredArchitecture.hardwareInterfaces[i]`",
		Rule: "in a model with `documents.electronics`, a hardware interface that only one side implements: a port or a symbol with `EM_IF` and no code with `ENGMODEL-LINKS` to it or to its `softwareInterfaceRef`, or such code and nothing on a board. Reported by the trace"},
}
