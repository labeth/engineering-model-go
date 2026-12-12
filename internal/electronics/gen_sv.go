// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The SystemVerilog packages of the hardware contract (engkicad sv,
// ADR-EMG-328): one package per interface, with the section markers, whose
// localparams are the bus speed, the I2C addresses as 7-bit vectors and,
// since a package holds no struct of strings naturally, four string
// localparams per port (connector, pin, signal, net). A file of several
// packages names none of them, and a design uses only some of the
// constants, so the file turns off the two verilator lint warnings that
// say so (DECLFILENAME, UNUSEDPARAM) for itself and back on at its end.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// SVPackage is the SystemVerilog source of the hardware contract at
// electronics.generate.sv.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func SVPackage(b model.Bundle) string {
	c := contractOf(b, "sv")
	var out strings.Builder
	out.WriteString(commentLines("// ", "", c.headerLines()))
	out.WriteString("// Hardware contract constants: the connector pins, bus speeds and I2C\n// addresses of the hardware interfaces of the model, one package each.\n")
	out.WriteString("/* verilator lint_off DECLFILENAME */\n/* verilator lint_off UNUSEDPARAM */\n")
	for _, s := range c.Sections {
		writeSVPackage(&out, s)
	}
	out.WriteString("\n/* verilator lint_on UNUSEDPARAM */\n/* verilator lint_on DECLFILENAME */\n")
	return out.String()
}

// writeSVPackage writes the package of one interface.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func writeSVPackage(out *strings.Builder, s contractSection) {
	fmt.Fprintf(out, "\n// %s: %s\n// ENGMODEL-LINKS: %s\npackage %s_pkg;\n", s.ID, commentText(s.Name), s.Links(), rustIdent(s.ID, false))
	if s.SpeedHz > 0 {
		fmt.Fprintf(out, "  // Bus speed in hertz.\n  localparam longint unsigned SPEED_HZ = %d;\n", s.SpeedHz)
	}
	for _, p := range s.Pins {
		name := rustIdent(p.ID, true)
		fmt.Fprintf(out, "  // %s: signal %s.\n", p.ID, commentText(p.Signal))
		for _, f := range [][2]string{{"CONNECTOR", p.Connector}, {"PIN", p.Pin}, {"SIGNAL", p.Signal}, {"NET", p.Net}} {
			fmt.Fprintf(out, "  localparam string %s_%s = %s;\n", name, f[0], cString(f[1]))
		}
	}
	for _, a := range s.Addrs {
		fmt.Fprintf(out, "  // %s (%s): 7-bit I2C address.\n  localparam logic [6:0] %s_ADDR = 7'h%02X;\n", a.ID, commentText(a.MPN), rustIdent(a.ID, true), a.Address)
	}
	out.WriteString("endpackage\n")
}
