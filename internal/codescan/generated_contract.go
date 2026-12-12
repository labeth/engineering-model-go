// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

import (
	"path/filepath"

	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/model"
)

// GeneratedContracts maps the absolute path of each generated file of the
// electronics document to the generator that writes it (engkicad c); it is
// empty without the document. The trace compares the ENGMODEL-GENERATED
// marker of each file with it.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ELECTRONICS-CHECKS
func GeneratedContracts(bundle model.Bundle) map[string]string {
	want := map[string]string{}
	if !bundle.Sources.Has("electronics") {
		return want
	}
	root := filepath.Dir(bundle.ManifestPath)
	for _, g := range electronics.GeneratedFiles(bundle) {
		want[filepath.Clean(filepath.Join(root, filepath.FromSlash(g.Path)))] = electronics.GeneratorName(g.Command)
	}
	return want
}
