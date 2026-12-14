// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The release checks (ADR-EMG-324). A board whose release status is
// released has a design package that engkicad release wrote: a folder with
// manifest.json, which lists the sha256 of every output and of every
// source the outputs came from. The checks hold the package to the board:
// the manifest is the board's at its revision, each output is there with
// its hash, each required output kind is there (the BOM and positions for
// each variant), no source changed since (git keeps no file times, so the
// source hashes stand for "the outputs are newer than the sources") and
// ERC and DRC passed, their waived violations excepted.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// ManifestFormat is the format of the manifest this engine writes: format 2
// adds the model records (release_model.go). A new field is a new format
// version, and the readers keep the old one (ManifestFormatV1).
const ManifestFormat = "engkicad-release/2"

// ManifestName is the file name of the manifest in the release folder.
const ManifestName = "manifest.json"

// MaxHashBytes is the largest file a manifest hashes (a STEP model or a
// Gerber of a large board is larger than a KiCad source); MaxManifestFiles
// the most files a manifest lists.
const (
	MaxHashBytes     = 256 << 20
	MaxManifestFiles = 4096
)

// Manifest is the manifest of a design package.
type Manifest struct {
	Format       string         `json:"format"`
	Board        string         `json:"board"`
	Revision     string         `json:"revision"`
	KicadVersion string         `json:"kicadVersion"`
	Commit       string         `json:"commit,omitempty"`
	Elements     []string       `json:"elements"`
	Variants     []string       `json:"variants"`
	Sources      []ManifestFile `json:"sources"`
	Files        []ManifestFile `json:"files"`
	// Model holds the hashes of the variants and parts (format 2).
	Model []ManifestRecord `json:"model,omitempty"`
}

// ManifestFile is one file of a manifest: its path (model relative for a
// source, release-folder relative for an output), kind and variant (for
// an output) and sha256.
type ManifestFile struct {
	Path    string `json:"path"`
	Kind    string `json:"kind,omitempty"`
	Variant string `json:"variant,omitempty"`
	SHA256  string `json:"sha256"`
}

// HashFile is the hex sha256 of a regular file inside tree of at most
// MaxHashBytes.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func HashFile(tree, abs string) (string, error) {
	if !kicad.Inside(tree, abs) {
		return "", fmt.Errorf("%s is outside the model folder", filepath.Base(abs))
	}
	info, err := os.Lstat(abs)
	switch {
	case err != nil:
		return "", fmt.Errorf("%s: %w", filepath.Base(abs), os.ErrNotExist)
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%s is not a regular file", filepath.Base(abs))
	case info.Size() > MaxHashBytes:
		return "", fmt.Errorf("%s is larger than %d bytes", filepath.Base(abs), MaxHashBytes)
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, MaxHashBytes)); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ReadManifest reads the manifest of a release folder inside tree.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ReadManifest(tree, dir string) (*Manifest, error) {
	data, err := kicad.ReadBounded(tree, filepath.Join(tree, filepath.FromSlash(dir), ManifestName))
	if err != nil {
		return nil, err
	}
	return parseManifest(data)
}

// parseManifest decodes a manifest of at most MaxManifestFiles files,
// sources and records.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func parseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", ManifestName, err)
	}
	if err := checkManifestSize(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

// checkManifestSize refuses a manifest of more than MaxManifestFiles files,
// sources and records together: the reader refuses to read one, so the
// writer refuses to write one.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func checkManifestSize(m *Manifest) error {
	if len(m.Files)+len(m.Sources)+len(m.Model) > MaxManifestFiles {
		return fmt.Errorf("%s lists more than %d files and records", ManifestName, MaxManifestFiles)
	}
	return nil
}

// reportStatuses are the results of the ERC and DRC verifications by ID:
// pass when their report has no error outside the waivers, fail with
// one, not-run without a readable report.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-324, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func reportStatuses(b model.Bundle) map[string]string {
	root := filepath.Dir(b.ManifestPath)
	out := map[string]string{}
	for _, v := range b.Electronics.Electronics.Verifications {
		if v.Kind == model.VerificationERC || v.Kind == model.VerificationDRC {
			out[v.ID] = reportStatus(root, v)
		}
	}
	return out
}

// checkRelease checks the design package of a released board.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkRelease(reports map[string]string) {
	board := c.scan.Board
	if !board.Released() {
		return
	}
	at := c.path + ".release"
	errorsBefore := c.scan.Errors
	defer func() { c.scan.Release.Errors = c.scan.Errors - errorsBefore }()
	m, err := ReadManifest(c.x.root, board.Release.Dir)
	if err != nil {
		c.report(CodeReleaseIncomplete, at, fmt.Sprintf("board %q is released but its package has no readable manifest: %v", board.ID, err))
		return
	}
	c.scan.Release.Manifest = m
	c.checkManifestHead(at, m)
	c.checkOutputs(at, m)
	c.checkPlacements(at, m)
	c.checkSources(at, m)
	c.checkModelRecords(at, m)
	c.checkClean(at, reports)
}

// checkManifestHead reports a manifest of another format, board or
// revision.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkManifestHead(at string, m *Manifest) {
	board := c.scan.Board
	switch {
	case !KnownManifestFormat(m.Format):
		c.report(CodeReleaseIncomplete, at, fmt.Sprintf("the manifest of board %q has format %q, not %q or %q", board.ID, m.Format, ManifestFormat, ManifestFormatV1))
	case m.Board != board.ID:
		c.report(CodeReleaseIncomplete, at, fmt.Sprintf("the manifest in %s is of board %q, not %q", board.Release.Dir, m.Board, board.ID))
	case strings.TrimSpace(m.Revision) != strings.TrimSpace(board.Revision):
		c.report(CodeRevisionMismatch, at, fmt.Sprintf("the package of board %q is of revision %q, the board is at %q", board.ID, m.Revision, board.Revision))
	}
}

// checkOutputs reports each output whose file is missing or differs from
// its hash, and each required output kind (per variant for the BOM and
// the positions) the manifest lacks.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkOutputs(at string, m *Manifest) {
	have := map[string]bool{}
	var changed []string
	for _, f := range m.Files {
		have[f.Kind+"|"+f.Variant] = true
		if c.hashOf(path.Join(c.scan.Board.Release.Dir, f.Path)) != f.SHA256 {
			changed = append(changed, f.Path)
		}
	}
	if len(changed) > 0 {
		c.report(CodeReleaseStale, at, fmt.Sprintf("outputs of the package of board %q are missing or not the ones the manifest hashed: %s", c.scan.Board.ID, bounded(changed)))
	}
	if missing := c.missingOutputs(have); len(missing) > 0 {
		c.report(CodeReleaseIncomplete, at, fmt.Sprintf("the package of board %q lacks %s", c.scan.Board.ID, strings.Join(missing, ", ")))
	}
}

// checkPlacements reports each position file of the package that places
// a reference its variant leaves out: kicad-cli takes the DNP of a variant
// from the board file, which may not carry the variants of the schematic.
// TRLC-LINKS: REQ-EMG-328, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPlacements(at string, m *Manifest) {
	positions := c.positionFiles(m)
	for _, v := range c.scan.Board.AllVariants() {
		if rel, ok := positions[v.Name]; ok {
			c.checkPlacement(at, rel, v)
		}
	}
}

// positionFiles are the model paths of the position files of the package
// by variant.
// TRLC-LINKS: REQ-EMG-328, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) positionFiles(m *Manifest) map[string]string {
	out := map[string]string{}
	for _, f := range m.Files {
		if f.Kind == model.OutputPositions {
			out[f.Variant] = path.Join(c.scan.Board.Release.Dir, f.Path)
		}
	}
	return out
}

// checkPlacement reports the references of one position file that its
// variant leaves out.
// TRLC-LINKS: REQ-EMG-328, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkPlacement(at, rel string, v model.BoardVariant) {
	refs, err := c.positionReferences(rel)
	if err != nil {
		c.report(CodeReleaseIncomplete, at, fmt.Sprintf("the position file %s of variant %q is unreadable, so its placements are unchecked: %v", rel, v.Name, err))
		return
	}
	dnp := c.variantDNP(v)
	var placed []string
	for _, ref := range refs {
		if dnp[ref] {
			placed = append(placed, ref)
		}
	}
	if len(placed) > 0 {
		c.report(CodeVariantMismatch, at, fmt.Sprintf("the position file %s of variant %q places %s, which the variant leaves out; mark them DNP in the variant on the board file (Update PCB from Schematic)", rel, v.Name, bounded(placed)))
	}
}

// positionReferences are the references of a position file of the
// package; a missing file has none (checkOutputs reports it), and a file
// that cannot be read or parsed is an error.
// TRLC-LINKS: REQ-EMG-328, REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) positionReferences(rel string) ([]string, error) {
	data, err := kicad.ReadBounded(c.x.root, c.abs(rel))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return kicad.PositionReferences(data)
}

// perVariant are the output kinds the package holds once per variant.
var perVariant = map[string]bool{model.OutputBOM: true, model.OutputPositions: true}

// missingOutputs are the required outputs the manifest lacks.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) missingOutputs(have map[string]bool) []string {
	var out []string
	for _, kind := range c.scan.Board.Release.Required() {
		out = append(out, c.missingOfKind(kind, have)...)
	}
	return out
}

// missingOfKind are the outputs of one kind the manifest lacks: the kind,
// or its variants for a per-variant kind.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) missingOfKind(kind string, have map[string]bool) []string {
	switch {
	case perVariant[kind]:
		return c.missingVariants(kind, have)
	case have[kind+"|"]:
		return nil
	}
	return []string{kind}
}

// missingVariants are the variants of a per-variant kind the manifest
// lacks.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) missingVariants(kind string, have map[string]bool) []string {
	var out []string
	for _, v := range c.scan.Board.AllVariants() {
		if !have[kind+"|"+v.Name] {
			out = append(out, kind+" of variant "+v.Name)
		}
	}
	return out
}

// hashOf is the hash of a model path, or "" when it cannot be hashed.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) hashOf(rel string) string {
	sum, err := HashFile(c.x.root, c.abs(rel))
	if err != nil {
		return ""
	}
	return sum
}

// checkSources reports the sources that changed since the release, and a
// manifest without the sources of the board.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkSources(at string, m *Manifest) {
	changed := c.changedSources(m)
	if len(changed) > 0 {
		c.report(CodeReleaseStale, at, fmt.Sprintf("the sources of board %q changed since its package was made: %s", c.scan.Board.ID, bounded(changed)))
	}
}

// changedSources are the manifest's sources whose hash changed and the
// sources of the board it does not list.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) changedSources(m *Manifest) []string {
	listed := map[string]bool{}
	var changed []string
	for _, s := range m.Sources {
		listed[s.Path] = true
		if c.hashOf(s.Path) != s.SHA256 {
			changed = append(changed, s.Path)
		}
	}
	return append(changed, c.unlistedSources(listed)...)
}

// unlistedSources are the sources of the board the manifest lacks.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) unlistedSources(listed map[string]bool) []string {
	var out []string
	for _, s := range ReleaseSources(c.scan) {
		if !listed[s] {
			out = append(out, s+" (not in the manifest)")
		}
	}
	return out
}

// ReleaseSources are the model paths a package is made from: the sheet
// files, the board file, the project file and the rules.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ReleaseSources(s BoardScan) []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p = strings.TrimSpace(p); p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, sh := range s.Schematic.Sheets {
		add(sh.File)
	}
	add(s.Board.PCB)
	if s.Project != nil {
		add(s.Board.ProjectFile())
	}
	add(s.Board.Rules)
	return out
}

// checkClean reports a released board whose ERC or DRC did not pass.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkClean(at string, reports map[string]string) {
	for _, kind := range []string{model.VerificationERC, model.VerificationDRC} {
		v, ok := c.verificationOf(kind)
		status := reports[v.ID]
		if !ok || status != "pass" {
			c.report(CodeReleaseUnclean, at, fmt.Sprintf("board %q is released, but its %s is %s; a waiver with a reason accepts a violation", c.scan.Board.ID, strings.ToUpper(kind), orElse(status, "missing")))
		}
	}
}
