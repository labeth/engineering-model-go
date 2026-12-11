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

// The codes of the design package checks (ADR-EMG-323 to ADR-EMG-327).
const (
	CodeFootprintMissing     = "electronics.footprint_missing"
	CodeFootprintExtra       = "electronics.footprint_extra"
	CodeFootprintMismatch    = "electronics.footprint_mismatch"
	CodePCBNetMismatch       = "electronics.pcb_net_mismatch"
	CodePCBStackupMismatch   = "electronics.pcb_stackup_mismatch"
	CodeDRCReportMissing     = "electronics.drc_report_missing"
	CodeDRCViolation         = "electronics.drc_violation"
	CodeDRCUnrouted          = "electronics.drc_unrouted"
	CodeDRCParity            = "electronics.drc_parity"
	CodeDRCWarning           = "electronics.drc_warning"
	CodeNetClassDrift        = "electronics.netclass_drift"
	CodeBOMIncomplete        = "electronics.bom_incomplete"
	CodeBOMInconsistent      = "electronics.bom_inconsistent"
	CodeVariantMismatch      = "electronics.variant_mismatch"
	CodeRevisionMismatch     = "electronics.revision_mismatch"
	CodeReleaseIncomplete    = "electronics.release_incomplete"
	CodeReleaseStale         = "electronics.release_stale"
	CodeReleaseUnclean       = "electronics.release_unclean"
	CodePullupMissing        = "electronics.pullup_missing"
	CodeDecouplingMissing    = "electronics.decoupling_missing"
	CodeConnectorPinUnmapped = "electronics.connector_pin_unmapped"
)

// warningCodes are the codes the checks report as warnings; the tier policy
// may raise a tier-keyed one (validate.TierPolicy).
var warningCodes = map[string]bool{
	CodeNetlistMissing: true, CodeSymbolPartIncomplete: true, CodeDRCReportMissing: true,
	CodeDRCWarning: true, CodeConnectorPinUnmapped: true,
}

// severityOf is the severity of a code: the missing netlist and DRC
// report, an incomplete symbol part, a DRC warning and an unmapped
// connector pin are warnings, every other finding an error.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-324
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func severityOf(code string) validate.Severity {
	if warningCodes[code] {
		return validate.SeverityWarning
	}
	return validate.SeverityError
}
