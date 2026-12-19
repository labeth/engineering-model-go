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
	// CodeDesignatorBlockMismatch is a designator a block states that the
	// schematic lacks or puts in another block (ADR-EMG-333).
	CodeDesignatorBlockMismatch = "electronics.designator_block_mismatch"
	// CodeDatasheetMismatch is a symbol whose Datasheet property is not its
	// part's datasheet record (ADR-EMG-337).
	CodeDatasheetMismatch = "electronics.datasheet_mismatch"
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

// The codes of the board simulator checks (ADR-EMG-329 to ADR-EMG-331).
const (
	CodeSimulatorMissing          = "electronics.simulator_missing"
	CodeSimulatorPartUncovered    = "electronics.simulator_part_uncovered"
	CodeSimulatorExternalUnpinned = "electronics.simulator_external_unpinned"
	CodeSimulatorConfigMissing    = "electronics.simulator_config_missing"
	CodeSimulatorMarkerUnknown    = "electronics.simulator_marker_unknown"
	CodeSimulatorUnitMissing      = "electronics.simulator_unit_missing"
)

// warningCodes are the codes the checks report as warnings; the tier policy
// may raise a tier-keyed one (validate.TierPolicy).
var warningCodes = map[string]bool{
	CodeNetlistMissing: true, CodeSymbolPartIncomplete: true, CodeDRCReportMissing: true,
	CodeDRCWarning: true, CodeConnectorPinUnmapped: true,
	CodeSimulatorMissing: true, CodeSimulatorPartUncovered: true, CodeSimulatorExternalUnpinned: true,
	CodeDatasheetMismatch: true,
}

// severityOf is the severity of a code: the missing netlist and DRC
// report, an incomplete symbol part, a DRC warning, an unmapped connector
// pin, a board without a simulator, a part no simulator covers and an
// unpinned simulator tool and a symbol datasheet other than its part's are
// warnings, every other finding an error; the tier policy keys the
// simulator codes (ADR-EMG-330).
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-324, REQ-EMG-341, REQ-EMG-342, REQ-EMG-377
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func severityOf(code string) validate.Severity {
	if warningCodes[code] {
		return validate.SeverityWarning
	}
	return validate.SeverityError
}
