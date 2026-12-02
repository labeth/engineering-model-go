// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package kani

// Crates and their content hash (ADR-EMG-252). A crate is a directory with a
// Cargo.toml that has a [package] table; a Rust file belongs to the deepest
// such directory above it. The hash of a crate is the sha256 of the sorted
// list of its Cargo.toml, Cargo.lock and .rs files with the sha256 of each,
// read below the crate directory without target/, dot-directories and nested
// crates: a change of a harness or of any code of the crate makes every
// recorded row of the crate stale. Code of other crates it depends on is not
// part of the hash.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	packageTableRe = regexp.MustCompile(`(?m)^\s*\[package\]\s*$`)
	tableRe        = regexp.MustCompile(`(?m)^\s*\[`)
	packageNameRe  = regexp.MustCompile(`(?m)^\s*name\s*=\s*"([^"]+)"`)
)

// maxCargoBytes caps what is read of a Cargo.toml.
const maxCargoBytes = 1 << 20

// PackageName is the [package] name of a Cargo.toml; ok is false when the file
// cannot be read or has no [package] table.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func PackageName(cargoToml string) (name string, ok bool) {
	data, ok := readCargo(cargoToml)
	if !ok {
		return "", false
	}
	return packageNameOf(data)
}

// readCargo reads a Cargo.toml that is a regular file within the size cap.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func readCargo(path string) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxCargoBytes {
		return nil, false
	}
	data, err := os.ReadFile(path)
	return data, err == nil
}

// packageNameOf is the name of the [package] table of a Cargo.toml.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func packageNameOf(data []byte) (string, bool) {
	loc := packageTableRe.FindIndex(data)
	if loc == nil {
		return "", false
	}
	table := data[loc[1]:]
	if next := tableRe.FindIndex(table); next != nil {
		table = table[:next[0]]
	}
	if m := packageNameRe.FindSubmatch(table); m != nil {
		return string(m[1]), true
	}
	return "", true
}

// CrateCache finds the crate of a file once per directory.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type CrateCache map[string]string

// CrateDir is the directory of the crate that holds file: the deepest
// directory above it with a Cargo.toml that has a [package] table; "" when
// there is none.
// TRLC-LINKS: REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (c CrateCache) CrateDir(file string) string {
	dir := filepath.Dir(file)
	var walked []string
	found := ""
	for {
		if cached, ok := c[dir]; ok {
			found = cached
			break
		}
		walked = append(walked, dir)
		if _, ok := PackageName(filepath.Join(dir, "Cargo.toml")); ok {
			found = dir
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	for _, d := range walked {
		c[d] = found
	}
	return found
}

// SourceHash is the content hash of a crate directory (see the package
// comment).
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func SourceHash(crateDir string) (string, error) {
	files, err := crateSources(crateDir)
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(crateDir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		fileSum := sha256.Sum256(data)
		fmt.Fprintf(sum, "%s\x00%s\n", rel, hex.EncodeToString(fileSum[:]))
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// crateSources lists the hashed files of a crate, relative and sorted.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func crateSources(crateDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(crateDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return skipCrateDir(crateDir, path, d.Name())
		}
		if !d.Type().IsRegular() || !hashedFile(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(crateDir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

// skipCrateDir skips target/, dot-directories and nested crates.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func skipCrateDir(crateDir, path, name string) error {
	if path == crateDir {
		return nil
	}
	if name == "target" || strings.HasPrefix(name, ".") {
		return filepath.SkipDir
	}
	if _, ok := PackageName(filepath.Join(path, "Cargo.toml")); ok {
		return filepath.SkipDir
	}
	return nil
}

// hashedFile reports whether a file of a crate is part of its hash.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
func hashedFile(name string) bool {
	return name == "Cargo.toml" || name == "Cargo.lock" || strings.HasSuffix(name, ".rs")
}

// FileModule is the module path a Rust file gives its items within its crate:
// "" for src/lib.rs, src/main.rs and files outside src/, a::b for
// src/a/b.rs or src/a/b/mod.rs.
// TRLC-LINKS: REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func FileModule(crateDir, file string) string {
	rel, err := filepath.Rel(filepath.Join(crateDir, "src"), file)
	if err != nil || strings.HasPrefix(filepath.ToSlash(rel), "../") {
		return ""
	}
	parts := strings.Split(strings.TrimSuffix(filepath.ToSlash(rel), ".rs"), "/")
	if crateRootFile(parts) {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, "::")
}

// crateRootFile reports whether the last part names no module of its own:
// mod.rs, or lib.rs or main.rs directly in src/.
// TRLC-LINKS: REQ-EMG-255
func crateRootFile(parts []string) bool {
	last := parts[len(parts)-1]
	if last == "mod" {
		return true
	}
	return len(parts) == 1 && (last == "lib" || last == "main")
}

// HarnessPath joins the module of a file and the inline module of a harness
// with its name, as Kani prints the harness.
// TRLC-LINKS: REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func HarnessPath(fileModule, inlineModule, name string) string {
	var parts []string
	for _, p := range []string{fileModule, inlineModule, name} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "::")
}
