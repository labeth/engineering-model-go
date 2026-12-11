// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

// The netlist reader. Connectivity in a .kicad_sch file is geometric (wires
// join pins and labels by coordinates), so the nets come from the XML
// netlist kicad-cli writes from the schematic (kicad-cli sch export netlist
// --format kicadxml): each net with the reference, pin number, pin name and
// electrical type of the pins on it. The pin name and type come from the
// netlist's library parts: KiCad 10 writes pinfunction as name_number.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"
)

// NetPin is one pin on a net.
type NetPin struct {
	Ref  string
	Pin  string
	Name string
	Type string
}

// Net is one net of the netlist and its pins.
type Net struct {
	Name string
	Pins []NetPin
}

// Component is one component of the netlist: its reference, value,
// footprint, sheet path and fields, and whether the default variant does
// not fit it (DNP).
type Component struct {
	Ref       string
	Value     string
	Footprint string
	Sheet     string
	Fields    map[string]string
	DNP       bool
}

// PinOnNet is a pin of a reference and the net it is on.
type PinOnNet struct {
	NetPin
	Net string
}

// Netlist is a read netlist: its components and nets, the net of each pin
// by reference and pin number and the pins of each reference.
type Netlist struct {
	Components []Component
	Nets       []Net
	pinNet     map[string]string
	byRef      map[string][]PinOnNet
}

// xmlNetlist is the XML form of the netlist (export version E).
type xmlNetlist struct {
	Components []struct {
		Ref       string `xml:"ref,attr"`
		Value     string `xml:"value"`
		Footprint string `xml:"footprint"`
		Props     []struct {
			Name string `xml:"name,attr"`
		} `xml:"property"`
		Fields []struct {
			Name  string `xml:"name,attr"`
			Value string `xml:",chardata"`
		} `xml:"fields>field"`
		Lib struct {
			Lib  string `xml:"lib,attr"`
			Part string `xml:"part,attr"`
		} `xml:"libsource"`
		Sheet struct {
			Names string `xml:"names,attr"`
		} `xml:"sheetpath"`
	} `xml:"components>comp"`
	LibParts []struct {
		Lib  string `xml:"lib,attr"`
		Part string `xml:"part,attr"`
		Pins []struct {
			Num  string `xml:"num,attr"`
			Name string `xml:"name,attr"`
			Type string `xml:"type,attr"`
		} `xml:"pins>pin"`
	} `xml:"libparts>libpart"`
	Nets []struct {
		Name  string `xml:"name,attr"`
		Nodes []struct {
			Ref      string `xml:"ref,attr"`
			Pin      string `xml:"pin,attr"`
			Function string `xml:"pinfunction,attr"`
			Type     string `xml:"pintype,attr"`
		} `xml:"node"`
	} `xml:"nets>net"`
}

// ReadNetlist reads the XML netlist at abs inside tree, within the limits
// of ReadBounded. The decoder reads no external entities.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadNetlist(tree, abs string) (*Netlist, error) {
	data, err := ReadBounded(tree, abs)
	if err != nil {
		return nil, err
	}
	return ParseNetlist(data)
}

// ParseNetlist parses an XML netlist.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ParseNetlist(data []byte) (*Netlist, error) {
	var x xmlNetlist
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	if err := dec.Decode(&x); err != nil {
		return nil, fmt.Errorf("netlist: %w", err)
	}
	n := &Netlist{pinNet: map[string]string{}, byRef: map[string][]PinOnNet{}}
	compLib := map[string]string{}
	for _, c := range x.Components {
		compLib[c.Ref] = c.Lib.Lib + ":" + c.Lib.Part
		n.Components = append(n.Components, Component{Ref: c.Ref, Value: c.Value, Footprint: strings.TrimSpace(c.Footprint),
			Sheet: c.Sheet.Names, Fields: fieldMap(c.Fields), DNP: hasDNP(c.Props)})
	}
	libPins := x.libPins()
	for _, net := range x.Nets {
		out := Net{Name: net.Name}
		for _, node := range net.Nodes {
			pin := libPins[compLib[node.Ref]+"|"+node.Pin]
			np := NetPin{Ref: node.Ref, Pin: node.Pin, Name: strings.TrimSpace(orElse(pin.Name, node.Function)), Type: orElse(node.Type, pin.Type)}
			out.Pins = append(out.Pins, np)
			n.pinNet[node.Ref+"|"+node.Pin] = net.Name
			n.byRef[node.Ref] = append(n.byRef[node.Ref], PinOnNet{NetPin: np, Net: net.Name})
		}
		n.Nets = append(n.Nets, out)
	}
	return n, nil
}

// hasDNP reports whether a component's properties hold the dnp property
// KiCad writes for a part the default variant does not fit.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func hasDNP(props []struct {
	Name string `xml:"name,attr"`
}) bool {
	for _, p := range props {
		if p.Name == "dnp" {
			return true
		}
	}
	return false
}

// libPins indexes the library part pins by lib:part|number.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (x xmlNetlist) libPins() map[string]LibPin {
	out := map[string]LibPin{}
	for _, lp := range x.LibParts {
		for _, p := range lp.Pins {
			out[lp.Lib+":"+lp.Part+"|"+p.Num] = LibPin{Number: p.Num, Name: p.Name, Type: p.Type}
		}
	}
	return out
}

// fieldMap is the fields of a component by name.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func fieldMap(fields []struct {
	Name  string `xml:"name,attr"`
	Value string `xml:",chardata"`
}) map[string]string {
	out := map[string]string{}
	for _, f := range fields {
		out[f.Name] = strings.TrimSpace(f.Value)
	}
	return out
}

// orElse is a, or b when a is empty.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func orElse(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// PinNet is the net of a pin, by reference and pin number.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) PinNet(ref, pin string) (string, bool) {
	net, ok := n.pinNet[ref+"|"+pin]
	return net, ok
}

// PinsOf are the pins of a reference that are on a net, in netlist order.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) PinsOf(ref string) []PinOnNet {
	return n.byRef[ref]
}

// NetsOf is the set of the nets a reference has a pin on.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) NetsOf(ref string) map[string]bool {
	out := map[string]bool{}
	for _, p := range n.byRef[ref] {
		out[p.Net] = true
	}
	return out
}

// Component is the component of a reference.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) Component(ref string) (Component, bool) {
	for _, c := range n.Components {
		if c.Ref == ref {
			return c, true
		}
	}
	return Component{}, false
}

// NetPins are the pins on a net, in netlist order.
// TRLC-LINKS: REQ-EMG-332
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) NetPins(name string) []NetPin {
	for _, net := range n.Nets {
		if net.Name == name {
			return net.Pins
		}
	}
	return nil
}

// References are the sorted references of the components.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (n *Netlist) References() []string {
	var refs []string
	for _, c := range n.Components {
		refs = append(refs, c.Ref)
	}
	sort.Strings(refs)
	return refs
}
