// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The C header of the hardware contract (engkicad c, ADR-EMG-328): a struct
// engkicad_pin, per interface an enum of its I2C addresses and port count
// with the section markers, the bus speed and one static const pin per
// port. It has no functions, so it needs no extern "C" and a C99 or C++
// compiler includes it alike.

import (
	"fmt"
	"path"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// cPreamble declares the pin struct after the include guard.
const cPreamble = `
/* A connector pin of a hardware interface port and the net it carries. */
struct engkicad_pin {
    const char *connector; /* the reference designator of the connector (or symbol) of the port */
    const char *pin;       /* the pin number on the connector */
    const char *signal;    /* the interface signal the port carries */
    const char *net;       /* the netlist net of the signal */
};
`

// CHeader is the C header of the hardware contract at electronics.generate.c.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func CHeader(b model.Bundle) string {
	c := contractOf(b, "c")
	guard := "ENGKICAD_" + rustIdent(path.Base(strings.TrimSpace(b.Electronics.Electronics.Generate.C)), true)
	var out strings.Builder
	out.WriteString(commentLines("/* ", " */", c.headerLines()))
	out.WriteString("/* Hardware contract constants: the connector pins, bus speeds and I2C\n * addresses of the hardware interfaces of the model (C99 and C++). */\n")
	fmt.Fprintf(&out, "#ifndef %s\n#define %s\n%s", guard, guard, cPreamble)
	for _, s := range c.Sections {
		writeCSection(&out, s)
	}
	fmt.Fprintf(&out, "\n#endif /* %s */\n", guard)
	return out.String()
}

// writeCSection writes the constants of one interface: the enum carries the
// markers, the speed and the pins follow it.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func writeCSection(out *strings.Builder, s contractSection) {
	prefix := rustIdent(s.ID, true)
	fmt.Fprintf(out, "\n/* %s: %s */\n/* ENGMODEL-LINKS: %s */\nenum %s {\n", s.ID, commentText(s.Name), s.Links(), rustIdent(s.ID, false))
	for _, a := range s.Addrs {
		fmt.Fprintf(out, "    %s_%s_ADDR = 0x%02X, /* %s (%s): 7-bit I2C address */\n", prefix, rustIdent(a.ID, true), a.Address, a.ID, commentText(a.MPN))
	}
	fmt.Fprintf(out, "    %s_PORT_COUNT = %d /* the number of ports */\n};\n", prefix, len(s.Pins))
	if s.SpeedHz > 0 {
		fmt.Fprintf(out, "/* Bus speed in hertz. */\nstatic const unsigned long %s_SPEED_HZ = %dUL;\n", prefix, s.SpeedHz)
	}
	for _, p := range s.Pins {
		fmt.Fprintf(out, "/* %s: signal %s. */\nstatic const struct engkicad_pin %s_%s = {%s, %s, %s, %s};\n",
			p.ID, commentText(p.Signal), prefix, rustIdent(p.ID, true), cString(p.Connector), cString(p.Pin), cString(p.Signal), cString(p.Net))
	}
}
