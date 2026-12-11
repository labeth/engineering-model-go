// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

import (
	"strings"
	"testing"
)

// The declarations the generated contract files mark carry ENGMODEL-LINKS
// in every language: a grouped Go var block (specs inside var_spec_list),
// a Rust module, an exported TypeScript const and a SystemVerilog package.
// An unexported TypeScript const is no declaration, so its marker is
// unattached.
// Mutation: reading only the direct specs of a var block leaves the Go
// marker unattached.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
func TestContractDeclarationsTakeMarkers(t *testing.T) {
	for name, src := range map[string]string{
		"board.go": "package board\n\n// ENGMODEL-LINKS: HWIF-BUS\nvar (\n\t// A is a pin.\n\tA = 1\n)\n",
		"board.rs": "// ENGMODEL-LINKS: HWIF-BUS\npub mod hwif_bus {\n    pub const A: u32 = 1;\n}\n",
		"board.ts": "// ENGMODEL-LINKS: HWIF-BUS\nexport const HwifBus = { A: 1 } as const;\n",
		"board.sv": "// ENGMODEL-LINKS: HWIF-BUS\npackage hwif_bus_pkg;\n  localparam int A = 1;\nendpackage\n",
	} {
		symbols, diags := scanSource(t, name, src)
		requireNoDiags(t, diags)
		found := false
		for _, s := range symbols {
			found = found || strings.Join(s.ModelLinks, ",") == "HWIF-BUS"
		}
		if !found {
			t.Errorf("%s: no declaration carries the marker: %+v", name, symbols)
		}
	}
	_, diags := scanSource(t, "local.ts", "// ENGMODEL-LINKS: HWIF-BUS\nconst local = 1;\nexport function use(): number { return local; }\n")
	requireDiag(t, diags, "code.trace_unattached")
}
