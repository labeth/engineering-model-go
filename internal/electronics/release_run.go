// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The release runner (ADR-EMG-324): engkicad release runs the plan with a
// runner (kicad-cli, or a wrapper that starts it in a container), adds the
// normalized BOM of each variant and writes manifest.json with the sha256
// of every file of the package and of every source. The package is made in
// a staging folder next to the release folder and swapped in only when it is
// complete, so a run that fails before the swap leaves the previous package
// as it was and can be rerun. The swap removes only the files the previous manifest (format
// engkicad-release/1 or /2) of the same board lists, so a release never deletes a file it did
// not write. The model folder and a folder that holds a source of the board
// are never a release folder.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// Runner runs kicad-cli with the arguments in the model folder and
// returns its output; version runs "kicad-cli version".
type Runner interface {
	Run(args []string) error
	Version() (string, error)
}

// ReleaseRequest is one release: the model, the board, the model-relative
// release folder (the board's release.dir when empty) and the commit the
// sources are at.
type ReleaseRequest struct {
	Bundle model.Bundle
	Board  string
	Out    string
	Commit string
}

// Release makes the design package of a board and returns its manifest.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func Release(req ReleaseRequest, run Runner) (*Manifest, error) {
	version, err := run.Version()
	if err != nil {
		return nil, fmt.Errorf("kicad-cli version: %w", err)
	}
	r := &releaser{req: req, root: filepath.Dir(req.Bundle.ManifestPath)}
	if err := r.prepare(); err != nil {
		return nil, err
	}
	m, err := r.build(run, version)
	if err == nil {
		err = r.swap()
	}
	if err != nil {
		_ = removeStage(r.root, r.stage)
		return nil, err
	}
	return m, nil
}

// removeStage removes the staging folder through an os.Root of the model
// folder, so a symlink put in above it cannot lead the removal outside the
// model folder (REQ-EMG-330).
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func removeStage(root, stage string) error {
	model, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer model.Close()
	return model.RemoveAll(filepath.FromSlash(stage))
}

// releaser is the state of one release: the request, the model folder,
// the release folder, the staging folder the package is made in and the
// scan of the board.
type releaser struct {
	req   ReleaseRequest
	root  string
	out   string
	stage string
	scan  BoardScan
	parts map[string]bool
}

// abs is the absolute path of a model-relative path.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) abs(rel string) string {
	return filepath.Join(r.root, filepath.FromSlash(rel))
}

// prepare scans the board, checks the release folder and makes the
// staging folder next to it.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (r *releaser) prepare() error {
	scan, err := scannedBoard(r.req.Bundle, r.req.Board)
	if err != nil {
		return err
	}
	r.scan = scan
	if r.out, err = releaseDir(r.root, releaseFolder(scan.Board, r.req.Out), scan); err != nil {
		return err
	}
	r.stage, err = stagingDir(r.root, r.out)
	return err
}

// stagingDir makes a new, empty staging folder next to the release folder
// and returns its model-relative path.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func stagingDir(root, out string) (string, error) {
	parent := filepath.Join(root, filepath.FromSlash(path.Dir(out)))
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(parent, ".engkicad-release-")
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, dir)
	return filepath.ToSlash(rel), err
}

// build makes the package in the staging folder: the kicad-cli runs, the
// normalized BOMs and the manifest.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) build(run Runner, version string) (*Manifest, error) {
	if err := r.runPlan(run); err != nil {
		return nil, err
	}
	if err := r.writeNormalBOMs(); err != nil {
		return nil, err
	}
	m, err := r.manifest()
	if err != nil {
		return nil, err
	}
	m.KicadVersion = version
	return m, writeFile(r.root, path.Join(r.stage, ManifestName), manifestJSON(m))
}

// swap replaces the previous package with the staged one: it removes the
// files of the previous package through the root of the release folder,
// then removes the emptied folder and moves the staging folder in its place
// through the root of the model folder, which resolves the release folder
// again but never outside the model folder.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (r *releaser) swap() error {
	return inPackage(r.root, r.out, func(model, pkg *os.Root) error {
		if err := clearPackage(pkg, r.out, r.scan.Board.ID); err != nil {
			return err
		}
		out := filepath.FromSlash(r.out)
		if err := model.Remove(out); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: %w", r.out, err)
		}
		return model.Rename(filepath.FromSlash(r.stage), out)
	})
}

// inPackage runs fn with an os.Root of the model folder and one of the
// release folder opened through it (nil when the folder is not there), so
// the folder that is checked is the folder that is emptied and no symlink
// at it or above it leads outside the model folder (REQ-EMG-330).
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func inPackage(root, out string, fn func(model, pkg *os.Root) error) error {
	model, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer model.Close()
	pkg, err := model.OpenRoot(filepath.FromSlash(out))
	if errors.Is(err, fs.ErrNotExist) {
		return fn(model, nil)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", out, err)
	}
	defer pkg.Close()
	return fn(model, pkg)
}

// scannedBoard is the scan of the board of the ID.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func scannedBoard(b model.Bundle, id string) (BoardScan, error) {
	for _, s := range Scan(b).Boards {
		if s.Board.ID == id {
			return withBoardFile(s)
		}
	}
	return BoardScan{}, fmt.Errorf("the model has no readable board %q", id)
}

// withBoardFile is the scan, or an error for a board without a board file
// or whose board file could not be read: the Gerbers take their copper
// layers from it, and without it a package would lack the inner layers.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func withBoardFile(s BoardScan) (BoardScan, error) {
	if strings.TrimSpace(s.Board.PCB) == "" {
		return BoardScan{}, fmt.Errorf("board %q names no board file (pcb)", s.Board.ID)
	}
	if s.PCB == nil {
		return BoardScan{}, fmt.Errorf("the board file %s of board %q could not be read (engkicad check says why), so no package is made", s.Board.PCB, s.Board.ID)
	}
	return s, nil
}

// releaseFolder is the requested folder, else the board's release.dir.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func releaseFolder(b model.Board, out string) string {
	if out = strings.TrimSpace(out); out == "" && b.Release != nil {
		return strings.TrimSpace(b.Release.Dir)
	}
	return out
}

// releaseDir checks the release folder: an existing folder must be empty
// or hold a previous package of the board whose files its manifest lists,
// and it is never the model folder or a folder that holds a source of the
// board. Nothing is removed yet (swap does).
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func releaseDir(root, out string, scan BoardScan) (string, error) {
	abs := filepath.Join(root, filepath.FromSlash(out))
	if out == "" || !kicad.InsideOrNew(root, filepath.Join(abs, ManifestName)) {
		return "", fmt.Errorf("the release folder %q is not a folder inside the model folder", out)
	}
	clean := path.Clean(filepath.ToSlash(out))
	if clean == "." {
		return "", fmt.Errorf("the release folder %q is the model folder; name a folder of its own", out)
	}
	if src := sourceIn(clean, ReleaseSources(scan)); src != "" {
		return "", fmt.Errorf("the release folder %q holds the source %s of board %q; name a folder of its own", out, src, scan.Board.ID)
	}
	return clean, removablePackage(root, clean, scan.Board.ID)
}

// removablePackage reports why the previous package of the board in the
// folder could not be removed whole, or nil when it can or there is none.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func removablePackage(root, out, board string) error {
	return inPackage(root, out, func(_, pkg *os.Root) error {
		m, err := previousPackage(pkg, out, board)
		if m == nil || err != nil {
			return err
		}
		_, err = listedFiles(pkg, out, m)
		return err
	})
}

// sourceIn is the first model-relative source inside the folder dir, or "".
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func sourceIn(dir string, sources []string) string {
	for _, src := range sources {
		if strings.HasPrefix(path.Clean(src), dir+"/") {
			return src
		}
	}
	return ""
}

// clearPackage removes a previous package of the board from the folder: the
// files its manifest lists, the manifest and the folders they leave empty.
// A folder with files but no manifest, with a manifest of another format or
// board, or with files the manifest does not list is an error, and then
// nothing is removed.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func clearPackage(pkg *os.Root, out, board string) error {
	m, err := previousPackage(pkg, out, board)
	if m == nil || err != nil {
		return err
	}
	listed, err := listedFiles(pkg, out, m)
	if err != nil {
		return err
	}
	return removeInside(pkg, listed)
}

// removeInside removes the files, paths relative to the release folder,
// and the folders they leave empty through the os.Root of the folder: a
// path that leaves the folder, also through a symlink put in after the
// files were listed, is an error and removes nothing outside it
// (REQ-EMG-330). The manifest goes last, so a removal that stops part way
// leaves a folder a rerun can still replace.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func removeInside(pkg *os.Root, files []string) error {
	for _, rel := range manifestLast(files) {
		if err := pkg.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return removeEmptyDirs(pkg)
}

// previousPackage is the manifest of the package of the board in the
// folder; nil for a missing or empty folder, an error for files without a
// manifest or a manifest of another format or board.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func previousPackage(pkg *os.Root, out, board string) (*Manifest, error) {
	if empty, err := emptyFolder(pkg); empty || err != nil {
		return nil, err
	}
	if !regularIn(pkg, ManifestName) {
		return nil, fmt.Errorf("%s holds files but no %s; release into an empty folder", out, ManifestName)
	}
	m, err := readManifestIn(pkg)
	if err != nil {
		return nil, fmt.Errorf("%s: the previous package is unreadable, so nothing is removed: %w", out, err)
	}
	if !KnownManifestFormat(m.Format) || m.Board != board {
		return nil, fmt.Errorf("%s holds a package of format %q for board %q, not %q or %q for %q; release into an empty folder", out, m.Format, m.Board, ManifestFormat, ManifestFormatV1, board)
	}
	return m, nil
}

// emptyFolder reports whether the folder is missing (nil) or holds
// nothing.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func emptyFolder(pkg *os.Root) (bool, error) {
	if pkg == nil {
		return true, nil
	}
	entries, err := fs.ReadDir(pkg.FS(), ".")
	return err == nil && len(entries) == 0, err
}

// regularIn reports whether a regular file is at name in the root.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func regularIn(root *os.Root, name string) bool {
	info, err := root.Lstat(name)
	return err == nil && info.Mode().IsRegular()
}

// readManifestIn reads the manifest of the release folder through its
// os.Root, at most kicad.MaxFileBytes.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func readManifestIn(pkg *os.Root) (*Manifest, error) {
	f, err := pkg.Open(ManifestName)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, kicad.MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > kicad.MaxFileBytes {
		return nil, fmt.Errorf("%s is larger than %d bytes", ManifestName, kicad.MaxFileBytes)
	}
	return parseManifest(data)
}

// listedFiles are the files of the folder the manifest lists, with the
// manifest, as paths relative to the folder; a file it does not list, a
// symlink or a listed path that leaves the folder (an absolute path or one
// with ..) is an error.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func listedFiles(pkg *os.Root, out string, m *Manifest) ([]string, error) {
	listed := map[string]bool{ManifestName: true}
	for _, f := range m.Files {
		rel := path.Clean(f.Path)
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			return nil, fmt.Errorf("%s: the manifest lists %q outside the folder, so nothing is removed", out, f.Path)
		}
		listed[rel] = true
	}
	var files []string
	err := fs.WalkDir(pkg.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !listed[p] || !d.Type().IsRegular() {
			return fmt.Errorf("%s holds %s, which the manifest does not list; nothing is removed", out, p)
		}
		files = append(files, filepath.FromSlash(p))
		return nil
	})
	return files, err
}

// manifestLast is the files with the manifest moved to the end.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func manifestLast(files []string) []string {
	out := make([]string, 0, len(files))
	var manifest []string
	for _, f := range files {
		if f == ManifestName {
			manifest = append(manifest, f)
		} else {
			out = append(out, f)
		}
	}
	return append(out, manifest...)
}

// removeEmptyDirs removes the folders of the root that hold no file,
// deepest first; Remove leaves a folder that still holds something, and
// the root folder itself is left to the swap.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func removeEmptyDirs(root *os.Root) error {
	var dirs []string
	err := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != "." {
			dirs = append(dirs, p)
		}
		return err
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = root.Remove(dirs[i])
	}
	return err
}

// runPlan makes the output folder of each step and runs it.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) runPlan(run Runner) error {
	for _, st := range ReleasePlan(r.scan, r.stage) {
		if err := os.MkdirAll(filepath.Join(r.root, filepath.FromSlash(outArg(st.Args))), 0o755); err != nil {
			return err
		}
		if err := run.Run(st.Args); err != nil {
			return fmt.Errorf("%s: kicad-cli %s: %w", st.Kind, strings.Join(st.Args[:3], " "), err)
		}
	}
	return nil
}

// outArg is the folder of the -o argument of a step: the argument when it
// ends in a slash, else its folder.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func outArg(args []string) string {
	o := "."
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-o" {
			o = args[i+1]
		}
	}
	if strings.HasSuffix(o, "/") {
		return o
	}
	return path.Dir(o)
}

// writeNormalBOMs writes the normalized BOM of each variant next to its
// kicad-cli export.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) writeNormalBOMs() error {
	if !contains(requiredOutputs(r.scan.Board), model.OutputBOM) {
		return nil
	}
	for _, v := range r.scan.Board.AllVariants() {
		if err := r.writeNormalBOM(v.Name); err != nil {
			return err
		}
	}
	return nil
}

// writeNormalBOM writes the normalized BOM of one variant as JSON and CSV.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) writeNormalBOM(variant string) error {
	dir := path.Join(r.stage, model.OutputBOM, variant)
	rows, err := kicad.ReadBOM(r.root, filepath.Join(r.root, filepath.FromSlash(path.Join(dir, "kicad-bom.csv"))))
	if err != nil {
		return err
	}
	r.addParts(rows)
	n := NormalizeBOM(r.scan.Board, BOMInput{Variant: variant, Rows: rows, Parts: r.req.Bundle.Electronics.Electronics.Parts})
	if err := writeFile(r.root, path.Join(dir, "bom.json"), n.JSON()); err != nil {
		return err
	}
	return writeFile(r.root, path.Join(dir, "bom.csv"), n.CSV())
}

// addParts records the parts the BOM rows name, whose model data the
// normalized BOM takes, for the model records of the manifest.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) addParts(rows []kicad.BOMRow) {
	if r.parts == nil {
		r.parts = map[string]bool{}
	}
	for _, row := range rows {
		if id := strings.TrimSpace(row.Part); id != "" {
			r.parts[id] = true
		}
	}
}

// contains reports whether a list holds a value.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// writeFile writes a model-relative file inside the model folder, through an
// os.Root so that a symlinked target that leads out of it is refused.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func writeFile(root, rel string, data []byte) error {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	if !kicad.Inside(root, abs) {
		return fmt.Errorf("%s is outside the model folder", rel)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	return r.WriteFile(filepath.FromSlash(rel), data, 0o644)
}

// manifest hashes the files of the package, the sources and the model
// records, and refuses a manifest larger than the release checks read.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r *releaser) manifest() (*Manifest, error) {
	b := r.scan.Board
	m := &Manifest{Format: ManifestFormat, Board: b.ID, Revision: b.Revision, Commit: strings.TrimSpace(r.req.Commit),
		Elements: releaseElements(r.req.Bundle, b.ID)}
	for _, v := range b.AllVariants() {
		m.Variants = append(m.Variants, v.Name)
	}
	files, err := packageFiles(r.root, r.stage)
	if err != nil {
		return nil, err
	}
	m.Files = files
	if m.Model, err = modelRecords(r.req.Bundle.Electronics.Electronics, b, r.parts); err != nil {
		return nil, err
	}
	if m.Sources, err = hashSources(r.root, ReleaseSources(r.scan)); err != nil {
		return nil, err
	}
	return m, checkManifestSize(m)
}

// hashSources hashes the model-relative sources.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func hashSources(root string, sources []string) ([]ManifestFile, error) {
	var out []ManifestFile
	for _, src := range sources {
		sum, err := HashFile(root, filepath.Join(root, filepath.FromSlash(src)))
		if err != nil {
			return nil, err
		}
		out = append(out, ManifestFile{Path: src, SHA256: sum})
	}
	return out, nil
}

// packageFiles are the files of the release folder, hashed, with the kind
// and variant their folder names; a folder of more than MaxManifestFiles
// files is refused instead of listed in part.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func packageFiles(root, out string) ([]ManifestFile, error) {
	base := filepath.Join(root, filepath.FromSlash(out))
	var files []ManifestFile
	err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if len(files) >= MaxManifestFiles {
			return fmt.Errorf("the package has more than %d files, more than %s may list", MaxManifestFiles, ManifestName)
		}
		sum, err := HashFile(root, p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(base, p)
		if err != nil {
			return err
		}
		files = append(files, manifestFile(filepath.ToSlash(rel), sum))
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, err
}

// folderKinds are the output kinds of the folders of a package.
var folderKinds = map[string]string{
	"schematic": model.OutputSchematicPDF, "gerbers": model.OutputGerbers, "drill": model.OutputDrill,
	model.OutputPositions: model.OutputPositions, model.OutputBOM: model.OutputBOM, "step": model.OutputSTEP,
	"fab": model.OutputFabDrawing, "assembly": model.OutputAssemblyDrawing, "reports": "report",
}

// manifestFile is the manifest entry of a package file.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func manifestFile(rel, sum string) ManifestFile {
	parts := strings.Split(rel, "/")
	f := ManifestFile{Path: rel, Kind: folderKinds[parts[0]], SHA256: sum}
	if perVariant[f.Kind] && len(parts) > 2 {
		f.Variant = parts[1]
	}
	return f
}

// releaseElements are the model elements a package is of: the board, its
// blocks and its verifications.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func releaseElements(b model.Bundle, board string) []string {
	e := b.Electronics.Electronics
	out := []string{board}
	for _, x := range e.Blocks {
		if x.Board == board {
			out = append(out, x.ID)
		}
	}
	return uniqueSorted(append(out, boardVerifications(e, board)...))
}

// boardVerifications are the IDs of the verifications of a board.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func boardVerifications(e model.ElectronicsModel, board string) []string {
	var out []string
	for _, v := range e.Verifications {
		if verifies(v, board, len(e.Boards)) {
			out = append(out, v.ID)
		}
	}
	return out
}

// verifies reports whether a verification is of the board: its board, or
// none in a model of one board.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func verifies(v model.ElectronicsVerification, board string, boards int) bool {
	id := strings.TrimSpace(v.Board)
	return id == board || id == "" && boards == 1
}

// manifestJSON is a manifest as indented JSON with a final newline.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func manifestJSON(m *Manifest) []byte {
	data, _ := json.MarshalIndent(m, "", "  ")
	return append(data, '\n')
}
