// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The TypeScript module of the hardware contract (engkicad ts,
// ADR-EMG-328): a Pin interface and per interface one exported const
// object, as const, with the section markers: SPEED_HZ, a Pin per port and
// an <PART>_ADDR per I2C part, the names of the Rust constants.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// tsPreamble declares the Pin interface.
const tsPreamble = `
/** A connector pin of a hardware interface port and the net it carries. */
export interface Pin {
  /** The reference designator of the connector (or symbol) of the port. */
  readonly connector: string;
  /** The pin number on the connector. */
  readonly pin: string;
  /** The interface signal the port carries. */
  readonly signal: string;
  /** The netlist net of the signal. */
  readonly net: string;
}
`

// TSConstants is the TypeScript module of the hardware contract at
// electronics.generate.ts.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func TSConstants(b model.Bundle) string {
	c := contractOf(b, "ts")
	var out strings.Builder
	out.WriteString(commentLines("// ", "", c.headerLines()))
	out.WriteString("// Hardware contract constants: the connector pins, bus speeds and I2C\n// addresses of the hardware interfaces of the model.\n")
	out.WriteString(tsPreamble)
	for _, s := range c.Sections {
		writeTSSection(&out, s)
	}
	return out.String()
}

// writeTSSection writes the const object of one interface.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func writeTSSection(out *strings.Builder, s contractSection) {
	fmt.Fprintf(out, "\n/** %s: %s */\n// ENGMODEL-LINKS: %s\nexport const %s = {\n", s.ID, commentText(s.Name), s.Links(), camelIdent(s.ID))
	if s.SpeedHz > 0 {
		fmt.Fprintf(out, "  /** Bus speed in hertz. */\n  SPEED_HZ: %d,\n", s.SpeedHz)
	}
	for _, p := range s.Pins {
		fmt.Fprintf(out, "  /** %s: signal %s. */\n  %s: { connector: %s, pin: %s, signal: %s, net: %s },\n",
			p.ID, commentText(p.Signal), rustIdent(p.ID, true), asciiQuote(p.Connector), asciiQuote(p.Pin), asciiQuote(p.Signal), asciiQuote(p.Net))
	}
	for _, a := range s.Addrs {
		fmt.Fprintf(out, "  /** %s (%s): 7-bit I2C address. */\n  %s_ADDR: 0x%02X,\n", a.ID, commentText(a.MPN), rustIdent(a.ID, true), a.Address)
	}
	out.WriteString("} as const satisfies Readonly<Record<string, number | Pin>>;\n")
}
