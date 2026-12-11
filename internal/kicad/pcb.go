// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

// The board file reader (ADR-EMG-323). kicad-cli exports no machine file
// that lists the footprints with their library IDs and the net of every pad
// (the position file leaves out through-hole and excluded footprints and
// holds no nets), so the .kicad_pcb is read directly as s-expressions with
// the bounded parser of the schematic: the footprints (reference, library
// ID, side, position, attributes, pads and their nets), the copper layers,
// the board outline on Edge.Cuts and the title block revision. Tracks,
// zones and drawings are not read; DRC (its JSON report) judges them.

import (
	"strconv"
	"strings"
)

// Pad is one pad of a footprint and the net it is on ("" for none).
type Pad struct {
	Number string
	Net    string
}

// Footprint is one footprint of the board.
type Footprint struct {
	Reference  string
	Value      string
	LibID      string
	Side       string
	X, Y, Rot  float64
	Attributes map[string]bool
	Pads       []Pad
	Source     string
}

// BoardOnly reports whether the footprint exists on the board only (a
// mounting hole, a logo), with no symbol in the schematic.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (f Footprint) BoardOnly() bool {
	return f.Attributes["board_only"]
}

// Outline is the extent of the Edge.Cuts shapes of the board.
type Outline struct {
	Shapes                 int
	MinX, MinY, MaxX, MaxY float64
	points                 int
}

// PCB is a read board file.
type PCB struct {
	File         string
	Revision     string
	CopperLayers []string
	Outline      Outline
	Footprints   []Footprint
}

// ReadPCB reads the board file at abs inside tree within the limits of
// ReadBounded and the parser.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE, DO-KICAD-DESIGN
func ReadPCB(tree, abs string) (*PCB, error) {
	doc, err := ReadExprFile(tree, abs)
	if err != nil {
		return nil, err
	}
	rel := relPath(tree, abs)
	p := &PCB{File: rel, Revision: doc.First("title_block").Value("rev"), CopperLayers: copperLayers(doc)}
	nets := netTable(doc)
	for _, fp := range doc.All("footprint") {
		p.Footprints = append(p.Footprints, readFootprint(fp, rel, nets))
	}
	p.Outline = readOutline(doc)
	return p, nil
}

// relPath is abs relative to tree with forward slashes.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func relPath(tree, abs string) string {
	r := &reader{tree: tree}
	return r.rel(abs)
}

// copperLayers are the names of the copper layers of the layer table.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func copperLayers(doc *Expr) []string {
	var out []string
	layers := doc.First("layers")
	if layers == nil {
		return nil
	}
	for _, l := range layers.List[1:] {
		if name := l.Arg(1); l.IsList && strings.HasSuffix(name, ".Cu") {
			out = append(out, name)
		}
	}
	return out
}

// netTable maps the net numbers of the top-level (net N "name") entries of
// a board file that numbers its nets to their names.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func netTable(doc *Expr) map[string]string {
	out := map[string]string{}
	for _, n := range doc.All("net") {
		if len(n.List) >= 3 {
			out[n.Arg(1)] = n.Arg(2)
		}
	}
	return out
}

// readFootprint reads one footprint.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func readFootprint(fp *Expr, file string, nets map[string]string) Footprint {
	props := fp.Properties()
	f := Footprint{LibID: fp.Arg(1), Reference: firstOf(props, "Reference"), Value: firstOf(props, "Value"),
		Side: sideOf(fp.Value("layer")), Attributes: attributes(fp), Source: file + ":" + strconv.Itoa(fp.Line)}
	if f.Reference == "" {
		f.Reference, f.Value = legacyText(fp, "reference"), legacyText(fp, "value")
	}
	f.X, f.Y, f.Rot = position(fp.First("at"))
	for _, pad := range fp.All("pad") {
		f.Pads = append(f.Pads, Pad{Number: pad.Arg(1), Net: padNet(pad.First("net"), nets)})
	}
	return f
}

// sideOf is top for a footprint on F.Cu and bottom for one on B.Cu.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func sideOf(layer string) string {
	if strings.HasPrefix(layer, "B.") {
		return "bottom"
	}
	return "top"
}

// attributes are the words of the (attr ...) list of a footprint.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func attributes(fp *Expr) map[string]bool {
	out := map[string]bool{}
	attr := fp.First("attr")
	if attr == nil {
		return out
	}
	for _, a := range attr.List[1:] {
		if !a.IsList {
			out[a.Atom] = true
		}
	}
	return out
}

// legacyText is the (fp_text kind "text") of a footprint of an older file.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func legacyText(fp *Expr, kind string) string {
	for _, t := range fp.All("fp_text") {
		if t.Arg(1) == kind {
			return strings.TrimSpace(t.Arg(2))
		}
	}
	return ""
}

// position reads (at x y [angle]).
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func position(at *Expr) (x, y, rot float64) {
	x, _ = strconv.ParseFloat(at.Arg(1), 64)
	y, _ = strconv.ParseFloat(at.Arg(2), 64)
	rot, _ = strconv.ParseFloat(at.Arg(3), 64)
	return x, y, rot
}

// padNet is the net name of a pad: (net "name"), or (net N "name"), or
// (net N) through the net table.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func padNet(net *Expr, nets map[string]string) string {
	switch {
	case net == nil:
		return ""
	case len(net.List) >= 3:
		return UnescapeNet(net.Arg(2))
	}
	if name, ok := nets[net.Arg(1)]; ok {
		return UnescapeNet(name)
	}
	return UnescapeNet(net.Arg(1))
}

// netEscapes are the escapes KiCad writes in the net names of a board file
// for the characters a net name may hold; the netlist writes them plain.
var netEscapes = strings.NewReplacer("{slash}", "/", "{backslash}", `\`, "{colon}", ":", "{dblquote}", `"`,
	"{quote}", "'", "{lt}", "<", "{gt}", ">", "{bar}", "|", "{comma}", ",", "{space}", " ", "{tab}", "\t", "{return}", "\n")

// UnescapeNet is the net name of a board file as the netlist writes it.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func UnescapeNet(name string) string {
	return netEscapes.Replace(name)
}

// outlineShapes are the heads of the drawings that can form an outline.
var outlineShapes = map[string]bool{"gr_line": true, "gr_rect": true, "gr_arc": true, "gr_circle": true, "gr_poly": true, "gr_curve": true}

// readOutline is the extent of the points of the top-level Edge.Cuts
// shapes.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func readOutline(doc *Expr) Outline {
	var o Outline
	for _, e := range doc.List {
		if outlineShapes[e.Head()] && e.Value("layer") == "Edge.Cuts" {
			o.Shapes++
			o.addPoints(e)
		}
	}
	return o
}

// addPoints widens the extent by the start, end, center, mid and xy points
// of a shape.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (o *Outline) addPoints(shape *Expr) {
	var points []*Expr
	for _, name := range []string{"start", "end", "center", "mid"} {
		points = append(points, shape.All(name)...)
	}
	points = append(points, shape.First("pts").All("xy")...)
	for _, p := range points {
		x, y, _ := position(p)
		o.add(x, y)
	}
}

// add widens the extent by one point.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (o *Outline) add(x, y float64) {
	o.points++
	if o.points == 1 {
		o.MinX, o.MaxX, o.MinY, o.MaxY = x, x, y, y
		return
	}
	o.MinX, o.MaxX = min(o.MinX, x), max(o.MaxX, x)
	o.MinY, o.MaxY = min(o.MinY, y), max(o.MaxY, y)
}

// Size is the width and height of the outline in millimetres.
// TRLC-LINKS: REQ-EMG-323
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (o Outline) Size() (w, h float64) {
	return o.MaxX - o.MinX, o.MaxY - o.MinY
}
