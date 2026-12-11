// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import "github.com/labeth/engineering-model-go/internal/validate"

// The codes of the KiCad checks. Each fires only on a model with the opt-in
// electronics document, so none needs a rollout (ADR-EMG-310).
const (
	CodeUnreadable           = "electronics.kicad_unreadable"
	CodeNetlistMissing       = "electronics.netlist_missing"
	CodeNetlistStale         = "electronics.netlist_stale"
	CodeSheetOrphan          = "electronics.sheet_orphan"
	CodeSymbolOrphan         = "electronics.symbol_orphan"
	CodeBlockMarkerMissing   = "electronics.block_marker_missing"
	CodeLinkUnknown          = "electronics.link_unknown"
	CodeBlockSheetMismatch   = "electronics.block_sheet_mismatch"
	CodePortNetMismatch      = "electronics.port_net_mismatch"
	CodeInterfaceUnconnected = "electronics.interface_net_unconnected"
	CodePowerPinUnrailed     = "electronics.power_pin_unrailed"
	CodeSupplyVoltage        = "electronics.supply_voltage_out_of_range"
	CodeI2CAddressDuplicate  = "electronics.i2c_address_duplicate"
	CodePartMismatch         = "electronics.part_mismatch"
	CodeSymbolPartIncomplete = "electronics.symbol_part_incomplete"
	CodeGeneratedStale       = "electronics.generated_stale"
)

// severityOf is the severity of a code: the missing netlist and an
// incomplete symbol part are warnings, every other finding an error.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func severityOf(code string) validate.Severity {
	if code == CodeNetlistMissing || code == CodeSymbolPartIncomplete {
		return validate.SeverityWarning
	}
	return validate.SeverityError
}
