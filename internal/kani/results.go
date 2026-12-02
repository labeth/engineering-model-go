// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package kani

// The run record generated/kani/results.json (ADR-EMG-252): one row per
// harness of each recorded crate, written by `engkani record` from the output
// of `cargo kani` and read by the trace. A row counts as evidence only while
// the sha256 of its crate's sources (SourceHash) is the one recorded: any
// change of the crate makes it stale.
//
// Trust model: like the formal evidence of engquint, the record is unsigned;
// anyone who can edit the repository can write a passing row. The hash keeps
// stale rows out, it does not prove that Kani ran, so CI must run cargo kani
// and engkani record again and compare.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Schema names the layout of results.json.
const Schema = "engmod-kani-results/1"

// ResultsPath is the run record, relative to the model root, with slashes.
const ResultsPath = "generated/kani/results.json"

// maxResultsBytes caps what is read of a run record.
const maxResultsBytes = 16 << 20

// Unwind sources: where the recorded bound of a harness comes from.
const (
	// UnwindAttribute is the harness's own #[kani::unwind(N)].
	UnwindAttribute = "attribute"
	// UnwindDefault is the --default-unwind the run was recorded with.
	UnwindDefault = "default"
)

// Row is one harness of the run record.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type Row struct {
	// Crate is the package name of the crate's Cargo.toml.
	Crate string `json:"crate"`
	// CrateDir is the crate directory relative to the model root, with slashes.
	CrateDir string `json:"crateDir"`
	// Harness is the harness path as Kani prints it (verification::check_x).
	Harness string `json:"harness"`
	// File and Line locate the harness function, relative to the model root;
	// empty when the record could not find it in the crate.
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	// Verdict is successful, failed or error.
	Verdict           string `json:"verdict"`
	Checks            int    `json:"checks"`
	FailedChecks      int    `json:"failedChecks"`
	UnreachableChecks int    `json:"unreachableChecks"`
	Covers            Covers `json:"covers"`
	// Unwind is the loop bound the run used, 0 when none was stated;
	// UnwindSource says where it came from (attribute or default).
	Unwind       int    `json:"unwind,omitempty"`
	UnwindSource string `json:"unwindSource,omitempty"`
	// Failures are the descriptions of the failed checks.
	Failures []string `json:"failures,omitempty"`
	// VacuousChecks name the unreachable assertions or covers of the harness
	// and the unsatisfiable covers.
	VacuousChecks []string `json:"vacuousChecks,omitempty"`
	// SourceSha256 is SourceHash of the crate directory when the run was
	// recorded.
	SourceSha256 string `json:"sourceSha256"`
}

// Results is the run record.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, DO-KANI-RUN-RECORD
type Results struct {
	Schema      string `json:"schema"`
	KaniVersion string `json:"kaniVersion,omitempty"`
	CBMCVersion string `json:"cbmcVersion,omitempty"`
	Harnesses   []Row  `json:"harnesses"`
}

// ErrNoResults is returned by ReadResults when the file does not exist.
var ErrNoResults = errors.New("no Kani run record")

// ReadResults reads a run record. A missing file is ErrNoResults; a file that
// is not the record (too large, not JSON, another schema) is an error that
// says why.
// TRLC-LINKS: REQ-EMG-254, REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func ReadResults(path string) (Results, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Results{}, ErrNoResults
	}
	if err != nil {
		return Results{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxResultsBytes+1))
	if err != nil {
		return Results{}, err
	}
	if len(data) > maxResultsBytes {
		return Results{}, fmt.Errorf("%s is larger than %d bytes", filepath.Base(path), maxResultsBytes)
	}
	var out Results
	if err := json.Unmarshal(data, &out); err != nil {
		return Results{}, fmt.Errorf("%s is not valid JSON: %w", filepath.Base(path), err)
	}
	if out.Schema != Schema {
		return Results{}, fmt.Errorf("%s has schema %q, want %q", filepath.Base(path), out.Schema, Schema)
	}
	return out, nil
}

// Merge replaces the rows of the crate directory of rows (every row of one
// record names the same crate) and returns the record sorted by crate
// directory and harness; the versions are those of the new run.
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (r Results) Merge(run Run, rows []Row) Results {
	out := Results{Schema: Schema, KaniVersion: run.KaniVersion, CBMCVersion: run.CBMCVersion}
	dirs := map[string]bool{}
	for _, row := range rows {
		dirs[row.CrateDir] = true
	}
	for _, row := range r.Harnesses {
		if !dirs[row.CrateDir] {
			out.Harnesses = append(out.Harnesses, row)
		}
	}
	out.Harnesses = append(out.Harnesses, rows...)
	sort.SliceStable(out.Harnesses, func(i, j int) bool {
		a, b := out.Harnesses[i], out.Harnesses[j]
		if a.CrateDir != b.CrateDir {
			return a.CrateDir < b.CrateDir
		}
		return a.Harness < b.Harness
	})
	return out
}

// Write writes the record as indented JSON with a final newline, creating its
// directory.
// TRLC-LINKS: REQ-EMG-254
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (r Results) Write(path string) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// Find returns the row of a harness of a crate: the row whose harness path is
// module::name (name alone at the top level), else the one row of the crate
// whose last path segment is name when exactly one is. ok is false when no row
// matches.
// TRLC-LINKS: REQ-EMG-255
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (r Results) Find(crateDir, module, name string) (Row, bool) {
	want := HarnessPath("", module, name)
	var byName []Row
	for _, row := range r.Harnesses {
		switch {
		case row.CrateDir != crateDir:
		case row.Harness == want:
			return row, true
		case lastName(row.Harness) == name:
			byName = append(byName, row)
		}
	}
	if len(byName) == 1 {
		return byName[0], true
	}
	return Row{}, false
}

// lastName is the last segment of a harness path.
// TRLC-LINKS: REQ-EMG-255
func lastName(harness string) string {
	return harness[strings.LastIndex(harness, ":")+1:]
}
