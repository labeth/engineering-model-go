// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The release plan (ADR-EMG-324): the kicad-cli runs that make the design
// package of one board, each writing into its own folder of the release
// folder, so the folder of a file names its output kind (and, for the BOM
// and the positions, its variant). Every argument is a model-relative path
// or a fixed option; the runner starts kicad-cli with no shell, in the
// model folder.

import (
	"path"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The output kinds of the reports a package holds besides its outputs.
const (
	OutputERCReport = "erc_report"
	OutputDRCReport = "drc_report"
)

// ReleaseStep is one kicad-cli run of a release: the kind and variant of
// what it writes and its arguments.
type ReleaseStep struct {
	Kind    string
	Variant string
	Args    []string
}

// BOMExportFields are the fields of the kicad-cli BOM export the checks and
// the normalized BOM read, and BOMExportLabels their column labels.
const (
	BOMExportFields = "Reference,Value,Footprint,MPN,Manufacturer,EM_PART,${DNP}"
	BOMExportLabels = "Reference,Value,Footprint,MPN,Manufacturer,EM_PART,DNP"
)

// fabLayers and assemblyLayers are the layers of the fabrication and
// assembly drawings.
const (
	fabLayers      = "Edge.Cuts,User.Drawings,F.Fab,B.Fab"
	assemblyLayers = "F.Fab,F.Silkscreen,Edge.Cuts"
)

// gerberLayers are the non-copper layers of the Gerber set.
var gerberLayers = []string{"F.Paste", "B.Paste", "F.Silkscreen", "B.Silkscreen", "F.Mask", "B.Mask", "Edge.Cuts"}

// ReleasePlan is the kicad-cli runs of the release of a scanned board into
// the model-relative folder out: the required outputs and the ERC and DRC
// reports.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ReleasePlan(s BoardScan, out string) []ReleaseStep {
	p := planner{s: s, out: out}
	for _, kind := range requiredOutputs(s.Board) {
		p.add(kind)
	}
	p.step(OutputERCReport, "sch", "erc", "--format", "json", "--severity-all", "-o", p.file("reports", "erc.json"), p.sch())
	p.step(OutputDRCReport, "pcb", "drc", "--format", "json", "--schematic-parity", "--severity-all", "-o", p.file("reports", "drc.json"), p.pcb())
	return p.steps
}

// requiredOutputs are the outputs the board's release requires, all of
// them for a board without a release block.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func requiredOutputs(b model.Board) []string {
	if b.Release == nil {
		return model.ReleaseOutputs
	}
	return b.Release.Required()
}

// planner collects the steps of a release.
type planner struct {
	s     BoardScan
	out   string
	steps []ReleaseStep
}

// sch and pcb are the model paths of the root sheet and the board file.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) sch() string { return strings.TrimSpace(p.s.Board.Schematic) }

// pcb is the model path of the board file.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) pcb() string { return strings.TrimSpace(p.s.Board.PCB) }

// file is a model path in a folder of the release.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) file(dir, name string) string {
	return path.Join(p.out, dir, name)
}

// step adds a run of an output kind of the default variant.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) step(kind string, args ...string) {
	p.steps = append(p.steps, ReleaseStep{Kind: kind, Args: args})
}

// add adds the runs of one output kind.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) add(kind string) {
	if perVariant[kind] {
		p.addPerVariant(kind)
		return
	}
	if args := p.boardArgs(kind); args != nil {
		p.step(kind, args...)
	}
}

// boardArgs are the arguments of the one run of an output kind that is
// not per variant.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) boardArgs(kind string) []string {
	id := p.s.Board.ID
	pdf := []string{"pcb", "export", "pdf", "--mode-single", "--ibt", "-l"}
	return map[string][]string{
		model.OutputSchematicPDF:    {"sch", "export", "pdf", "-o", p.file("schematic", id+".pdf"), p.sch()},
		model.OutputGerbers:         {"pcb", "export", "gerbers", "-l", strings.Join(p.gerberLayers(), ","), "-o", p.file("gerbers", "") + "/", p.pcb()},
		model.OutputDrill:           {"pcb", "export", "drill", "--format", "excellon", "--generate-map", "--map-format", "pdf", "-o", p.file("drill", "") + "/", p.pcb()},
		model.OutputSTEP:            {"pcb", "export", "step", "-f", "-o", p.file("step", id+".step"), p.pcb()},
		model.OutputFabDrawing:      append(append([]string(nil), pdf...), fabLayers, "-o", p.file("fab", id+"-fab.pdf"), p.pcb()),
		model.OutputAssemblyDrawing: append(append([]string(nil), pdf...), assemblyLayers, "-o", p.file("assembly", id+"-assembly.pdf"), p.pcb()),
	}[kind]
}

// gerberLayers are the copper layers of the board file and the other
// layers of the Gerber set.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) gerberLayers() []string {
	var layers []string
	if p.s.PCB != nil {
		layers = append(layers, p.s.PCB.CopperLayers...)
	}
	if len(layers) == 0 {
		layers = []string{"F.Cu", "B.Cu"}
	}
	return append(layers, gerberLayers...)
}

// addPerVariant adds the runs of a per-variant output: the positions of
// the fitted footprints or the BOM export of each variant; the default
// variant runs without --variant.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) addPerVariant(kind string) {
	for _, v := range p.s.Board.AllVariants() {
		args := p.variantArgs(kind, path.Join(kind, v.Name))
		if !v.Default {
			args = append(args, "--variant", v.Name)
		}
		args = append(args, p.sourceOf(kind))
		p.steps = append(p.steps, ReleaseStep{Kind: kind, Variant: v.Name, Args: args})
	}
}

// variantArgs are the arguments of the run of a per-variant kind that
// writes into dir, before the variant and the source.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) variantArgs(kind, dir string) []string {
	if kind == model.OutputBOM {
		return []string{"sch", "export", "bom", "--fields", BOMExportFields, "--labels", BOMExportLabels, "-o", p.file(dir, "kicad-bom.csv")}
	}
	return []string{"pcb", "export", "pos", "--format", "csv", "--units", "mm", "--side", "both", "--exclude-dnp", "-o", p.file(dir, "positions.csv")}
}

// sourceOf is the source file of a per-variant kind: the root sheet for
// the BOM, the board file for the positions.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *planner) sourceOf(kind string) string {
	if kind == model.OutputBOM {
		return p.sch()
	}
	return p.pcb()
}
