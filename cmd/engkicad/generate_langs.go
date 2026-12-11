// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package main

// The constants generators of the hardware contract (ADR-EMG-328): engkicad
// rust, c, go, ts, py and sv write the same data (per interface the bus
// speed, the connector pins and the I2C addresses) to the path of their
// field under electronics.generate.

import (
	"fmt"

	"github.com/labeth/engineering-model-go/internal/electronics"
)

// constantsLanguages names the language each constants subcommand writes.
var constantsLanguages = map[string]string{
	"rust": "Rust constants", "c": "C header (C99 and C++)", "go": "Go package",
	"ts": "TypeScript module", "py": "Python module", "sv": "SystemVerilog packages",
}

// TRLC-LINKS: REQ-EMG-321, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func init() {
	for name, field := range electronics.ConstantsCommands {
		commands[name] = command{
			summary: fmt.Sprintf("write the %s of the hardware interfaces (%s)", constantsLanguages[name], electronics.GenerateField(field)),
			run:     runGenerate(name),
		}
	}
}

// fieldOf is the document field a generator subcommand writes the file of.
// TRLC-LINKS: REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func fieldOf(command string) string {
	if field, ok := electronics.ConstantsCommands[command]; ok {
		return electronics.GenerateField(field)
	}
	return electronics.GenerateField("kicadRules") + " or electronics.boards[i].rules"
}
