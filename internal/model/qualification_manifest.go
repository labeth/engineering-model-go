// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ReleaseManifestName is the file name of the manifest of a board's design
// package in its release folder (engkicad release).
const ReleaseManifestName = "manifest.json"

// maxReleaseManifestBytes is the largest manifest ReleaseManifestDigest
// hashes.
const maxReleaseManifestBytes = 16 << 20

// ErrReleaseManifest is the error of a release manifest that cannot be read.
var ErrReleaseManifest = errors.New("release manifest")

// ReleaseManifestDigest is the sha256 (sha256:<64 hex>) of the manifest.json
// of the release folder dir, relative to the folder of the manifest at
// manifestPath: the digest a qualified configuration pins a board's
// release by (ADR-EMG-338). The folder must stay inside the model folder
// and the manifest be a regular file of at most 16 MiB.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, TB-REPO-WORKSPACE
func ReleaseManifestDigest(manifestPath, dir string) (string, error) {
	full, err := releaseManifestPath(manifestPath, dir)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(full)
	switch {
	case err == nil && !resolvesInside(filepath.Dir(manifestPath), full):
		return "", fmt.Errorf("%w: %s/%s resolves outside the model folder", ErrReleaseManifest, dir, ReleaseManifestName)
	case err != nil:
		return "", fmt.Errorf("%w: %s/%s cannot be read", ErrReleaseManifest, dir, ReleaseManifestName)
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%w: %s/%s is not a regular file", ErrReleaseManifest, dir, ReleaseManifestName)
	case info.Size() > maxReleaseManifestBytes:
		return "", fmt.Errorf("%w: %s/%s is larger than %d bytes", ErrReleaseManifest, dir, ReleaseManifestName, maxReleaseManifestBytes)
	}
	return hashReleaseManifest(full)
}

// releaseManifestPath is the manifest of the release folder dir below the
// folder of manifestPath, or why dir does not name one inside it.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, TB-REPO-WORKSPACE
func releaseManifestPath(manifestPath, dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if problem := releaseFolderProblem(dir); problem != "" {
		return "", fmt.Errorf("%w: the release folder %q %s", ErrReleaseManifest, dir, problem)
	}
	return filepath.Join(filepath.Dir(manifestPath), filepath.FromSlash(path.Clean(dir)), ReleaseManifestName), nil
}

// releaseFolderProblem says why a release folder is not a relative path
// inside the model folder, or "".
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, TB-REPO-WORKSPACE
func releaseFolderProblem(dir string) string {
	clean := path.Clean(dir)
	switch {
	case dir == "":
		return "is empty"
	case strings.ContainsAny(dir, "\\:") || strings.HasPrefix(dir, "/") || filepath.IsAbs(dir):
		return "is not a relative path"
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return "leaves the model folder"
	}
	return ""
}

// resolvesInside reports whether full, with its links resolved, is inside
// the folder root.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, TB-REPO-WORKSPACE
func resolvesInside(root, full string) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, real)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// hashReleaseManifest is the sha256 of the file at full.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER
func hashReleaseManifest(full string) (string, error) {
	f, err := os.Open(full)
	if err != nil {
		return "", fmt.Errorf("%w: %s cannot be read", ErrReleaseManifest, filepath.Base(full))
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxReleaseManifestBytes)); err != nil {
		return "", fmt.Errorf("%w: %s cannot be read", ErrReleaseManifest, filepath.Base(full))
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
