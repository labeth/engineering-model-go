// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/labeth/engineering-model-go/internal/model"
)

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-035, REQ-EMG-036, REQ-EMG-044
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
func (s *Server) loadContext(params any) error {
	s.applyInitOptions(params)
	if err := s.loadModelBundle(); err != nil {
		return err
	}
	if s.repoRoot != "" {
		s.repoRoot = absPathOrSelf(s.repoRoot)
	}
	// reset file index if context changed
	s.indexOnce = sync.Once{}
	s.repoFiles = nil
	s.indexErr = nil
	s.fingerprint = s.modelFileFingerprint()
	return nil
}

// absPathOrSelf is the absolute form of the path, or the path itself when it
// cannot be made absolute.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-035, REQ-EMG-036, REQ-EMG-044
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
func absPathOrSelf(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// applyInitOptions takes the model path and repo root of the
// initializationOptions of an initialize request over the current ones; a
// server without a model path then takes its default model path. The
// requirements and design documents are the ones the manifest names.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-035, REQ-EMG-036, REQ-EMG-044
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
func (s *Server) applyInitOptions(params any) {
	p, _ := params.(map[string]any)
	init, _ := p["initializationOptions"].(map[string]any)
	if init == nil {
		init = map[string]any{}
	}
	s.modelPath = nonEmptyString(init["modelPath"], s.modelPath)
	if s.modelPath == "" {
		s.modelPath = s.defaultModelPath
	}
	s.repoRoot = nonEmptyString(init["repoRoot"], s.repoRoot)
}

// SetDefaultModelPath names the model an initialize request loads when its
// initializationOptions name no modelPath (engmcp passes ./engmod.yml when
// the working directory has one); "" keeps the server without a model.
// TRLC-LINKS: REQ-EMG-007
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY
func (s *Server) SetDefaultModelPath(path string) {
	s.defaultModelPath = path
}

// loadModelBundle loads the canonical bundle of modelPath, when set, and
// defaults the repo root to the manifest directory.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-035, REQ-EMG-036, REQ-EMG-044
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
func (s *Server) loadModelBundle() error {
	if s.modelPath == "" {
		return nil
	}
	s.modelPath = absPathOrSelf(s.modelPath)
	canonical, err := model.LoadCanonicalBundle(s.modelPath)
	if err != nil {
		return fmt.Errorf("load canonical model bundle: %w", err)
	}
	b := canonical.Documents()
	s.canonical = &canonical
	s.bundle = &b
	s.requirements = &b.Requirements
	s.design = &b.Design
	if s.repoRoot == "" {
		s.repoRoot = filepath.Dir(s.modelPath)
	}
	return nil
}

// fingerprintPaths lists the files of this module's model the fingerprint
// covers.
// TRLC-LINKS: REQ-EMG-089
// ENGMODEL-LINKS: FU-MCP-SERVER
// ENGMODEL-LINKS: TR-MCP-MODEL-FILE-CHANGES, TR-MCP-FILES-LOADABILITY-CHANGES
func (s *Server) fingerprintPaths() []string {
	paths := []string{s.modelPath}
	if s.bundle != nil {
		b := s.bundle
		paths = append(paths, b.ManifestPath)
		paths = append(paths, b.Sources.AllFiles()...)
	}
	if s.modelPath != "" {
		dir := filepath.Dir(s.modelPath)
		paths = append(paths, filepath.Join(dir, "engmod.lock.yml"), filepath.Join(dir, "engmod.lock.local.yml"), filepath.Join(dir, model.WorkspaceFileName))
		paths = append(paths, currentDocumentFiles(s.modelPath)...)
	}
	return paths
}

// currentDocumentFiles are the files the documents of the manifest name now,
// so a file a glob matches since the last load counts as a change; none when
// the manifest cannot be read (its own hash then differs).
// TRLC-LINKS: REQ-EMG-089, REQ-EMG-212
// ENGMODEL-LINKS: FU-MCP-SERVER
func currentDocumentFiles(manifestPath string) []string {
	_, documents, err := readManifestDocuments(manifestPath)
	if err != nil {
		return nil
	}
	var out []string
	for _, rel := range documents.files() {
		out = append(out, filepath.Join(filepath.Dir(manifestPath), filepath.FromSlash(rel)))
	}
	return out
}

// hashModelFile feeds one file into the fingerprint: absent for a missing or
// unreadable file, the mode for a non-regular one, size and modification
// time for one above maxFingerprintFileBytes, else size and content.
// TRLC-LINKS: REQ-EMG-089
// ENGMODEL-LINKS: FU-MCP-SERVER
// ENGMODEL-LINKS: TR-MCP-MODEL-FILE-CHANGES, TR-MCP-FILES-LOADABILITY-CHANGES
func hashModelFile(h io.Writer, p string) {
	info, err := os.Stat(p)
	switch {
	case err != nil:
		fmt.Fprintf(h, "%s\x00absent\x00", p)
		return
	case !info.Mode().IsRegular():
		fmt.Fprintf(h, "%s\x00mode %v\x00", p, info.Mode())
		return
	case info.Size() > maxFingerprintFileBytes:
		fmt.Fprintf(h, "%s\x00large %d %d\x00", p, info.Size(), info.ModTime().UnixNano())
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(h, "%s\x00absent\x00", p)
		return
	}
	fmt.Fprintf(h, "%s\x00%d\x00", p, len(data))
	h.Write(data)
}

// modelFileFingerprint hashes the path and content of every file of this
// module's model: the manifest, each document it names, and the lock and workspace files next to the manifest. It
// does not cover the documents of dependencies resolved from sibling
// checkouts or the module cache; an edit there needs a new initialize. A
// missing file hashes as absent, so creating or deleting one also counts.
// Only regular files up to maxFingerprintFileBytes are read; a larger one
// hashes by size and modification time and a non-regular one (a FIFO or
// device) by its mode, so the fingerprint never blocks or reads unbounded
// input.
// TRLC-LINKS: REQ-EMG-089
// ENGMODEL-LINKS: FU-MCP-SERVER
// ENGMODEL-LINKS: TR-MCP-MODEL-FILE-CHANGES, TR-MCP-FILES-LOADABILITY-CHANGES
func (s *Server) modelFileFingerprint() string {
	seen := map[string]bool{}
	h := sha256.New()
	for _, p := range s.fingerprintPaths() {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		hashModelFile(h, p)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
