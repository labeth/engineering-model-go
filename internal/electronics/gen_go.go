// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The Go package of the hardware contract (engkicad go, ADR-EMG-328): a Pin
// struct and per interface a const block (bus speed, I2C addresses) and a
// var block (one Pin per port), each with the section markers. The package
// is named after the folder of electronics.generate.go and is gofmt'ed.

import (
	"fmt"
	"go/format"
	"path"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// goPreamble declares the Pin struct after the package clause.
const goPreamble = `
// Pin is a connector pin of a hardware interface port and the net it carries.
type Pin struct {
	// Connector is the reference designator of the connector (or symbol) of the port.
	Connector string
	// Pin is the pin number on the connector.
	Pin string
	// Signal is the interface signal the port carries.
	Signal string
	// Net is the netlist net of the signal.
	Net string
}
`

// GoConstants is the Go source of the hardware contract at
// electronics.generate.go.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func GoConstants(b model.Bundle) string {
	c := contractOf(b, "go")
	pkg := packageIdent(path.Base(path.Dir(strings.TrimSpace(b.Electronics.Electronics.Generate.Go))), "hardware")
	var out strings.Builder
	out.WriteString(commentLines("// ", "", c.headerLines()))
	fmt.Fprintf(&out, "\n// Package %s holds the hardware contract constants: the connector pins, bus\n// speeds and I2C addresses of the hardware interfaces of the model.\npackage %s\n%s", pkg, pkg, goPreamble)
	for _, s := range c.Sections {
		writeGoSection(&out, s)
	}
	formatted, err := format.Source([]byte(out.String()))
	if err != nil {
		return out.String()
	}
	return string(formatted)
}

// writeGoSection writes the const and var blocks of one interface.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-338
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func writeGoSection(out *strings.Builder, s contractSection) {
	prefix := camelIdent(s.ID)
	if s.SpeedHz > 0 || len(s.Addrs) > 0 {
		fmt.Fprintf(out, "\n// The bus speed and I2C addresses of %s: %s.\n// ENGMODEL-LINKS: %s\nconst (\n", s.ID, commentText(s.Name), s.Links())
		if s.SpeedHz > 0 {
			fmt.Fprintf(out, "\t// %sSpeedHz is the bus speed in hertz.\n\t%sSpeedHz = %d\n", prefix, prefix, s.SpeedHz)
		}
		for _, a := range s.Addrs {
			name := prefix + camelIdent(a.ID) + "Addr"
			fmt.Fprintf(out, "\t// %s is the 7-bit I2C address of %s (%s).\n\t%s = 0x%02X\n", name, a.ID, commentText(a.MPN), name, a.Address)
		}
		out.WriteString(")\n")
	}
	if len(s.Pins) == 0 {
		return
	}
	fmt.Fprintf(out, "\n// The ports of %s: %s.\n// ENGMODEL-LINKS: %s\nvar (\n", s.ID, commentText(s.Name), s.Links())
	for _, p := range s.Pins {
		name := prefix + camelIdent(p.ID)
		fmt.Fprintf(out, "\t// %s is %s: signal %s.\n\t%s = Pin{Connector: %s, Pin: %s, Signal: %s, Net: %s}\n",
			name, p.ID, commentText(p.Signal), name, asciiQuote(p.Connector), asciiQuote(p.Pin), asciiQuote(p.Signal), asciiQuote(p.Net))
	}
	out.WriteString(")\n")
}
