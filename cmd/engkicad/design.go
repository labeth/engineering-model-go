// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package main

// The design package commands (ADR-EMG-324, ADR-EMG-325): `engkicad bom`
// writes the normalized BOM of each variant of a board from its kicad-cli
// BOM export, and `engkicad release` runs the kicad-cli exports of a board
// into its release folder and writes the manifest.

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// TRLC-LINKS: REQ-EMG-327, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func init() {
	commands["bom"] = command{summary: "write the normalized BOM (engkicad-bom/1, JSON and CSV) of each variant of a board", run: runBOM}
	commands["release"] = command{summary: "run the kicad-cli exports of a board into its release folder and write manifest.json", run: runRelease}
}

// boardFlags are the flags of the design package commands.
type boardFlags struct {
	model, board, out, kicadCLI, commit *string
}

// parseBoardFlags parses the flags of a design package command.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD
func parseBoardFlags(name string, args []string, s streams) (boardFlags, bool) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(s.err)
	f := boardFlags{
		model:    fs.String("model", "", "path to engmod.yml manifest"),
		board:    fs.String("board", "", "the board ID (BRD-*)"),
		out:      fs.String("out", "", "model-relative output folder (bom: the folder of the BOM exports; release: the board's release.dir)"),
		kicadCLI: fs.String("kicad-cli", "kicad-cli", "release: the kicad-cli program, or a wrapper that runs it (no shell)"),
		commit:   fs.String("commit", "", "release: the commit of the sources, recorded in the manifest"),
	}
	if fs.Parse(args) != nil || strings.TrimSpace(*f.board) == "" {
		if strings.TrimSpace(*f.board) == "" {
			fmt.Fprintln(s.err, "engkicad: --board is required")
		}
		return f, false
	}
	return f, true
}

// runBOM runs engkicad bom.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD, FLOW-ELECTRONICS-OUTPUTS
func runBOM(args []string, s streams) int {
	f, ok := parseBoardFlags("bom", args, s)
	if !ok {
		return exitUsage
	}
	b, ok := loadModel(*f.model, s)
	if !ok {
		return exitUsage
	}
	board, ok := findBoard(b, *f.board)
	if !ok || strings.TrimSpace(board.BOM) == "" {
		fmt.Fprintf(s.err, "engkicad: board %q is not in the model or names no bom export\n", *f.board)
		return exitUsage
	}
	return writeBOMs(b, bomRequest{board: board, out: *f.out}, s)
}

// findBoard is the board of the ID.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func findBoard(b model.Bundle, id string) (model.Board, bool) {
	for _, board := range b.Electronics.Electronics.Boards {
		if board.ID == id {
			return board, true
		}
	}
	return model.Board{}, false
}

// writeBOMs writes the normalized BOM of each variant into out, or next
// to its export.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func writeBOMs(b model.Bundle, req bomRequest, s streams) int {
	for _, v := range req.board.AllVariants() {
		req.variant = v.Name
		if code := writeBOM(b, req, s); code != exitOK {
			return code
		}
	}
	return exitOK
}

// bomRequest is the board and output folder of engkicad bom, and the
// variant one write is of.
type bomRequest struct {
	board   model.Board
	out     string
	variant string
}

// writeBOM writes the normalized BOM of one variant as JSON and CSV.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func writeBOM(b model.Bundle, req bomRequest, s streams) int {
	variant := req.variant
	root := filepath.Dir(b.ManifestPath)
	export := req.board.BOMFile(variant)
	rows, err := kicad.ReadBOM(root, filepath.Join(root, filepath.FromSlash(export)))
	if err != nil {
		fmt.Fprintln(s.err, "error:", err)
		return exitFail
	}
	n := electronics.NormalizeBOM(req.board, electronics.BOMInput{Variant: variant, Rows: rows, Parts: b.Electronics.Electronics.Parts})
	dir := orDir(req.out, path.Dir(export))
	if code := writeGenerated(electronics.Generated{Path: path.Join(dir, variant+".bom.json"), Content: string(n.JSON())}, root, s); code != exitOK {
		return code
	}
	return writeGenerated(electronics.Generated{Path: path.Join(dir, variant+".bom.csv"), Content: string(n.CSV())}, root, s)
}

// orDir is the folder, or the fallback when it is empty.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func orDir(dir, fallback string) string {
	if strings.TrimSpace(dir) == "" {
		return fallback
	}
	return strings.TrimSpace(dir)
}

// runRelease runs engkicad release.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, IF-CLI-ENGKICAD, FLOW-ELECTRONICS-OUTPUTS
func runRelease(args []string, s streams) int {
	f, ok := parseBoardFlags("release", args, s)
	if !ok {
		return exitUsage
	}
	b, ok := loadModel(*f.model, s)
	if !ok {
		return exitUsage
	}
	run := execRunner{program: *f.kicadCLI, dir: filepath.Dir(b.ManifestPath)}
	m, err := electronics.Release(electronics.ReleaseRequest{Bundle: b, Board: *f.board, Out: *f.out, Commit: *f.commit}, run)
	if err != nil {
		fmt.Fprintln(s.err, "error:", err)
		return exitFail
	}
	fmt.Fprintf(s.out, "released %s revision %s: %d files, %d sources (kicad-cli %s)\n", m.Board, m.Revision, len(m.Files), len(m.Sources), m.KicadVersion)
	return exitOK
}

// execRunner runs kicad-cli as a process in the model folder, with no
// shell; its output goes to the error stream only on a failure.
type execRunner struct {
	program, dir string
}

// Run runs kicad-cli with the arguments.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (r execRunner) Run(args []string) error {
	cmd := exec.Command(r.program, args...)
	cmd.Dir = r.dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		os.Stderr.Write(tail(out.Bytes(), 4096))
		return err
	}
	return nil
}

// Version is the version kicad-cli prints.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (r execRunner) Version() (string, error) {
	cmd := exec.Command(r.program, "version")
	cmd.Dir = r.dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// tail is the last n bytes of data.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func tail(data []byte, n int) []byte {
	if len(data) > n {
		return data[len(data)-n:]
	}
	return data
}
