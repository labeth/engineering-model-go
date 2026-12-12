// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The Python module of the hardware contract (engkicad py, ADR-EMG-328): a
// frozen dataclass Pin and per interface one class of Final constants with
// the section markers: SPEED_HZ, a Pin per port and an <PART>_ADDR per I2C
// part, the names of the Rust constants.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// pyPreamble imports the typing helpers and declares Pin.
const pyPreamble = `"""Hardware contract constants: the connector pins, bus speeds and I2C
addresses of the hardware interfaces of the model."""

from dataclasses import dataclass
from typing import Final


@dataclass(frozen=True)
class Pin:
    """A connector pin of a hardware interface port and the net it carries."""

    connector: str
    """The reference designator of the connector (or symbol) of the port."""
    pin: str
    """The pin number on the connector."""
    signal: str
    """The interface signal the port carries."""
    net: str
    """The netlist net of the signal."""
`

// PyConstants is the Python module of the hardware contract at
// electronics.generate.py.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func PyConstants(b model.Bundle) string {
	c := contractOf(b, "py")
	var out strings.Builder
	out.WriteString(commentLines("# ", "", c.headerLines()))
	out.WriteString(pyPreamble)
	for _, s := range c.Sections {
		writePySection(&out, s)
	}
	return out.String()
}

// writePySection writes the class of one interface.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func writePySection(out *strings.Builder, s contractSection) {
	fmt.Fprintf(out, "\n\n# ENGMODEL-LINKS: %s\nclass %s:\n    \"\"\"%s: %s.\"\"\"\n", s.Links(), camelIdent(s.ID), s.ID, pyDoc(s.Name))
	if s.SpeedHz > 0 {
		fmt.Fprintf(out, "\n    SPEED_HZ: Final = %d\n    \"\"\"Bus speed in hertz.\"\"\"\n", s.SpeedHz)
	}
	for _, p := range s.Pins {
		fmt.Fprintf(out, "\n    %s: Final = Pin(connector=%s, pin=%s, signal=%s, net=%s)\n    \"\"\"%s: signal %s.\"\"\"\n",
			rustIdent(p.ID, true), asciiQuote(p.Connector), asciiQuote(p.Pin), asciiQuote(p.Signal), asciiQuote(p.Net), p.ID, pyDoc(p.Signal))
	}
	for _, a := range s.Addrs {
		fmt.Fprintf(out, "\n    %s_ADDR: Final = 0x%02X\n    \"\"\"%s (%s): 7-bit I2C address.\"\"\"\n", rustIdent(a.ID, true), a.Address, a.ID, pyDoc(a.MPN))
	}
}

// pyDoc is model text inside a one-line docstring.
// TRLC-LINKS: REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func pyDoc(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `'`).Replace(commentText(s))
}
