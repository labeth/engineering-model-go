// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

// The ENGMODEL-SIMULATES markers of the code of a board simulator in the
// project (ADR-EMG-331): // ENGMODEL-SIMULATES: <BRD-ID>: <part>, <part>
// names the board and each part (reference designator or PART-* ID) the
// file simulates. Any comment syntax the scan reads holds it, on any line
// of a source file; a file may carry several. The scan reads them with the
// owner unit of their file and internal/electronics checks them against
// the simulators of the model.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// simulatesLine is one ENGMODEL-SIMULATES marker of a file: its line and
// the value after the marker.
type simulatesLine struct {
	line  int
	value string
}

// ParseSimulates splits the value of an ENGMODEL-SIMULATES marker into the
// board and the parts it names: "BRD-NODE: U2, PART-EEPROM" is BRD-NODE
// and U2, PART-EEPROM; a value without a colon names the board alone.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func ParseSimulates(value string) (string, []string) {
	board, parts, _ := strings.Cut(strings.TrimSpace(value), ":")
	var out []string
	for _, p := range strings.Split(parts, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.TrimSpace(board), out
}

// markerSet collects the markers of the scanned roots by their source, so
// a file two roots hold counts once.
type markerSet map[string]electronics.SimulatorMarker

// add adds the markers of one scanned root, with the owner unit of their
// file and a source relative to the model folder.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (s markerSet) add(modelDir string, rs rootScan) {
	for rel, lines := range rs.simulates {
		path := filepath.Join(rs.base, filepath.FromSlash(rel))
		if r, err := filepath.Rel(modelDir, path); err == nil {
			path = r
		}
		for _, l := range lines {
			source := fmt.Sprintf("%s:%d", filepath.ToSlash(path), l.line)
			board, parts := ParseSimulates(l.value)
			s[source] = electronics.SimulatorMarker{Board: board, Parts: parts, Unit: rs.owners[rel], Source: source}
		}
	}
}

// list is the markers sorted by source.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (s markerSet) list() []electronics.SimulatorMarker {
	out := make([]electronics.SimulatorMarker, 0, len(s))
	for _, m := range s {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out
}

// SimulatorMarkers are the ENGMODEL-SIMULATES markers of the source files
// under the default code roots of the bundle, sorted by source.
// TRLC-LINKS: REQ-EMG-340
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func SimulatorMarkers(bundle model.Bundle) []electronics.SimulatorMarker {
	set := markerSet{}
	skip := codeScanSkipper(bundle)
	for _, root := range WithDefaultCodeRoot(bundle, nil) {
		abs, _ := filepath.Abs(root)
		rs := rootScan{base: sourceRootDir(abs), owners: map[string]string{}, simulates: map[string][]simulatesLine{}}
		for rel, m := range scanCodeMetadata(abs, skip) {
			rs.owners[rel], rs.simulates[rel] = m.Owner, m.Simulates
		}
		set.add(ModelRootDir(bundle), rs)
	}
	return set.list()
}

// SimulatorDiagnostics are the board simulator findings of a bundle with
// the KiCad scan of its boards and the markers of its code (engkicad
// check); none without the electronics document.
// TRLC-LINKS: REQ-EMG-340, REQ-EMG-341, REQ-EMG-342
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func SimulatorDiagnostics(bundle model.Bundle, scan electronics.Result) []validate.Diagnostic {
	if !bundle.Sources.Has("electronics") {
		return nil
	}
	diags, _ := electronics.CheckSimulators(bundle, scan, SimulatorMarkers(bundle))
	return diags
}
