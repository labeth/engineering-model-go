// ENGMODEL-OWNER-UNIT: FU-MODEL-CHANGE
package reqdelta

// The files a requirements delta is planned against and written to. The
// requirements document may be split over several files (documents.requirements
// lists paths and globs): an update or a removal edits the file that defines
// the requirement, an addition goes into the delta's file, else into the file
// of its owning unit (model.Bundle.NewEntityFile). The candidate is the merged
// document of every file, the changed ones with their new content, validated
// as one; apply writes every changed file or none.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofrs/flock"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// requirementsSource is one requirements file as read: its path, bytes, mode
// and decoded document.
type requirementsSource struct {
	path     string
	source   []byte
	mode     os.FileMode
	document model.RequirementsDocument
}

// requirementsDeltaPlan is a planned delta: the result and the files it was
// planned against.
type requirementsDeltaPlan struct {
	result  RequirementsDeltaResult
	sources []requirementsSource
}

// PlanRequirementsDelta loads a delta, applies it in memory, and validates the complete candidate.
// It never modifies a requirements file.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-REQUIREMENTS-DELTA, DO-REQUIREMENTS-DOCUMENT
// ENGMODEL-LINKS: EVT-REQUIREMENTS-DELTA-RECEIVED
func PlanRequirementsDelta(root, deltaPath string) (RequirementsDeltaResult, error) {
	rootPath, err := modelRoot(root)
	if err != nil {
		return RequirementsDeltaResult{}, err
	}
	plan, err := planRequirementsDelta(rootPath, deltaPath)
	if err != nil {
		return RequirementsDeltaResult{}, err
	}
	return plan.result, nil
}

// ApplyRequirementsDelta validates and atomically writes a requirements delta.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033, REQ-EMG-185, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-REQUIREMENTS-DELTA, DO-REQUIREMENTS-DOCUMENT, DEP-LOCAL-WORKSPACE
// ENGMODEL-LINKS: EVT-REQUIREMENTS-DELTA-RECEIVED, EVT-REQUIREMENTS-DELTA-APPLY-REQUESTED, TR-DELTA-APPLY, TR-DELTA-REJECT, STATE-DELTA-APPLIED
// ENGMODEL-LINKS: STATE-DELTA-REFUSED, TR-DELTA-CANDIDATE-INVALIDATED, TR-DELTA-SOURCE-CHANGES, TR-DELTA-REFUSE-INVALID, TR-DELTA-REFUSE-CHANGED
func ApplyRequirementsDelta(root, deltaPath string) (result RequirementsDeltaResult, err error) {
	rootPath, err := modelRoot(root)
	if err != nil {
		return RequirementsDeltaResult{}, err
	}
	release, err := acquireRequirementsLock(rootPath)
	if err != nil {
		return RequirementsDeltaResult{}, err
	}
	defer releaseRequirementsLock(release, &err)

	plan, err := planRequirementsDelta(rootPath, deltaPath)
	if err != nil {
		return RequirementsDeltaResult{}, err
	}
	if err := verifyRequirementsPlanApplicable(plan); err != nil {
		return plan.result, err
	}
	return plan.result, writeRequirementsFiles(plan)
}

// releaseRequirementsLock releases the apply lock and reports a failed release when no earlier error is set.
// TRLC-LINKS: REQ-EMG-033, REQ-EMG-185
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DEP-LOCAL-WORKSPACE
func releaseRequirementsLock(release func() error, err *error) {
	if releaseErr := release(); *err == nil && releaseErr != nil {
		*err = fmt.Errorf("requirements applied but lock release failed: %w", releaseErr)
	}
}

// verifyRequirementsPlanApplicable refuses an invalid candidate and a requirements file that changed since planning.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033, REQ-EMG-185
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-VALIDATION-ENGINE, DO-REQUIREMENTS-DELTA, DO-REQUIREMENTS-DOCUMENT
// ENGMODEL-LINKS: STATE-DELTA-REFUSED, TR-DELTA-CANDIDATE-INVALIDATED, TR-DELTA-SOURCE-CHANGES, TR-DELTA-REFUSE-INVALID, TR-DELTA-REFUSE-CHANGED
func verifyRequirementsPlanApplicable(plan requirementsDeltaPlan) error {
	if validate.HasErrors(plan.result.Diagnostics) {
		return fmt.Errorf("requirements delta candidate is invalid")
	}
	for _, src := range plan.sources {
		current, err := os.ReadFile(src.path)
		if err != nil {
			return fmt.Errorf("re-read requirements before apply: %w", err)
		}
		if !bytes.Equal(current, src.source) {
			return fmt.Errorf("requirements changed while delta was being planned")
		}
	}
	return nil
}

// writeRequirementsFiles writes every changed file atomically; when one fails
// the files written before it are put back.
// TRLC-LINKS: REQ-EMG-033, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DEP-LOCAL-WORKSPACE
func writeRequirementsFiles(plan requirementsDeltaPlan) error {
	sources := map[string]requirementsSource{}
	for _, src := range plan.sources {
		sources[src.path] = src
	}
	for i, file := range plan.result.Files {
		if err := writeFileAtomic(file.Path, file.YAML, sources[file.Path].mode); err != nil {
			restoreRequirementsFiles(plan.result.Files[:i], sources)
			return err
		}
	}
	return nil
}

// restoreRequirementsFiles writes the files back as they were read.
// TRLC-LINKS: REQ-EMG-033, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DEP-LOCAL-WORKSPACE
func restoreRequirementsFiles(written []RequirementsFile, sources map[string]requirementsSource) {
	for _, done := range written {
		_ = writeFileAtomic(done.Path, sources[done.Path].source, sources[done.Path].mode)
	}
}

// planRequirementsDelta plans the delta against the requirements files of
// the model at rootPath.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-MODEL-LOADER, FU-VALIDATION-ENGINE
// ENGMODEL-LINKS: STATE-DELTA-PLANNING, TR-DELTA-RECEIVE, TR-DELTA-REJECT, TR-DELTA-VALIDATED, EVT-REQUIREMENTS-CANDIDATE-VALIDATED
// ENGMODEL-LINKS: TR-DELTA-RECEIVE-AFTER-REFUSAL
func planRequirementsDelta(rootPath, deltaPath string) (requirementsDeltaPlan, error) {
	bundle, err := codescan.LoadBundle(filepath.Join(rootPath, "engmod.yml"))
	if err != nil {
		return requirementsDeltaPlan{}, fmt.Errorf("load model bundle: %w", err)
	}
	sources, err := loadRequirementsSources(bundle.Sources.Files("requirements"))
	if err != nil {
		return requirementsDeltaPlan{}, err
	}
	delta, err := loadRequirementsDelta(deltaPath)
	if err != nil {
		return requirementsDeltaPlan{}, err
	}
	changes, err := planWholeDelta(bundle, delta)
	if err != nil {
		return requirementsDeltaPlan{}, err
	}
	routed, err := routeDelta(bundle, rootPath, delta)
	if err != nil {
		return requirementsDeltaPlan{}, err
	}
	files, err := mergeRoutedFiles(sources, routed)
	if err != nil {
		return requirementsDeltaPlan{}, err
	}
	return finishPlan(bundle, plannedFiles{sources: sources, changed: files}, changes)
}

// finishPlan merges the candidate from the files, the changed ones with their
// new content, and validates it.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-VALIDATION-ENGINE
func finishPlan(bundle model.Bundle, files plannedFiles, changes requirementChanges) (requirementsDeltaPlan, error) {
	var candidate model.RequirementsDocument
	if _, err := model.DecodeDocument("requirements", files.parts(), &candidate); err != nil {
		return requirementsDeltaPlan{}, fmt.Errorf("decode merged requirements: %w", err)
	}
	result := RequirementsDeltaResult{
		Candidate: candidate, Files: files.changed, Diff: renderRequirementsDiff(changes),
		Added: sortedRequirementKeys(changes.added), Updated: sortedRequirementKeys(changes.updated),
		Removed: sortedRequirementKeys(changes.removed), Diagnostics: validateRequirementsCandidate(bundle, candidate),
	}
	return requirementsDeltaPlan{result: result, sources: files.sources}, nil
}

// plannedFiles are the requirements files as read and the new content of
// the ones a delta changes.
type plannedFiles struct {
	sources []requirementsSource
	changed []RequirementsFile
}

// parts are the files of the candidate, the changed ones with their new
// content, in load order.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE
func (f plannedFiles) parts() []model.DocumentPart {
	changed := map[string][]byte{}
	for _, c := range f.changed {
		changed[c.Path] = c.YAML
	}
	parts := make([]model.DocumentPart, 0, len(f.sources))
	for _, src := range f.sources {
		data, ok := changed[src.path]
		if !ok {
			data = src.source
		}
		parts = append(parts, model.DocumentPart{Path: src.path, Data: data})
	}
	return parts
}

// planWholeDelta checks the operations against the whole requirements
// document: a duplicate operation, an added requirement that exists in any
// file and an updated or removed one that none defines are refused.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DO-REQUIREMENTS-DELTA
func planWholeDelta(bundle model.Bundle, delta RequirementsDelta) (requirementChanges, error) {
	operations, err := validateRequirementsDeltaOperations(delta.Requirements)
	if err != nil {
		return requirementChanges{}, err
	}
	currentByID, err := indexCurrentRequirements(bundle.Requirements)
	if err != nil {
		return requirementChanges{}, err
	}
	return planRequirementChanges(operations, currentByID)
}

// routeDelta splits the delta into one delta per requirements file: updates
// and removals to the file that defines the requirement, additions to the
// delta's file or the file of their owning unit.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DO-REQUIREMENTS-DELTA
func routeDelta(bundle model.Bundle, rootPath string, delta RequirementsDelta) (map[string]*RequirementsDelta, error) {
	routed := map[string]*RequirementsDelta{}
	at := func(file string) *RequirementsDelta {
		if routed[file] == nil {
			routed[file] = &RequirementsDelta{Version: delta.Version}
		}
		return routed[file]
	}
	for _, r := range delta.Requirements.Update {
		file, _ := bundle.Sources.EntityFile("requirements", r.ID)
		at(file).Requirements.Update = append(at(file).Requirements.Update, r)
	}
	for _, id := range delta.Requirements.Remove {
		file, _ := bundle.Sources.EntityFile("requirements", id)
		at(file).Requirements.Remove = append(at(file).Requirements.Remove, id)
	}
	for _, r := range delta.Requirements.Add {
		file, err := addedRequirementFile(bundle, newDeltaFile(rootPath, delta.File), r)
		if err != nil {
			return nil, err
		}
		at(file).Requirements.Add = append(at(file).Requirements.Add, r)
	}
	return routed, nil
}

// addedRequirementFile is the file an added requirement goes into: the file
// the delta names, which must be one of the requirements files, else the file
// of the requirement's owning unit.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DO-REQUIREMENTS-DELTA
func addedRequirementFile(bundle model.Bundle, named deltaFile, r model.Requirement) (string, error) {
	if named.rel != "" {
		return namedRequirementsFile(bundle, named)
	}
	file, err := bundle.NewEntityFile("requirements", model.RequirementUnit(r))
	if err != nil {
		return "", fmt.Errorf("add %s: %w (file: in the delta)", strings.TrimSpace(r.ID), err)
	}
	return file, nil
}

// namedRequirementsFile is the file a delta names in file:, absolute, when
// it is one of the requirements files.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DO-REQUIREMENTS-DELTA
func namedRequirementsFile(bundle model.Bundle, named deltaFile) (string, error) {
	if slices.Contains(bundle.Sources.Files("requirements"), named.abs) {
		return named.abs, nil
	}
	return "", fmt.Errorf("delta file %q is not a file of documents.requirements", named.rel)
}

// deltaFile is the file: of a delta, as written and absolute.
type deltaFile struct{ rel, abs string }

// newDeltaFile resolves the file: of a delta against the model root; an
// empty one names no file.
// TRLC-LINKS: REQ-EMG-215
func newDeltaFile(rootPath, rel string) deltaFile {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return deltaFile{}
	}
	return deltaFile{rel: rel, abs: filepath.Join(rootPath, filepath.FromSlash(rel))}
}

// mergeRoutedFiles applies each file's delta to its file, in load order.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DO-REQUIREMENTS-DELTA, DO-REQUIREMENTS-DOCUMENT
func mergeRoutedFiles(sources []requirementsSource, routed map[string]*RequirementsDelta) ([]RequirementsFile, error) {
	var files []RequirementsFile
	for _, src := range sources {
		delta, ok := routed[src.path]
		if !ok {
			continue
		}
		merged, _, err := mergeRequirementsYAML(src.source, src.document, *delta)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.path, err)
		}
		files = append(files, RequirementsFile{Path: src.path, YAML: merged})
	}
	return files, nil
}

// loadRequirementsSources reads and strictly decodes each requirements file;
// a file that is a symbolic link or not a regular file is refused.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-MODEL-LOADER, FU-VALIDATION-ENGINE
// ENGMODEL-LINKS: STATE-DELTA-PLANNING, TR-DELTA-RECEIVE, TR-DELTA-REJECT, TR-DELTA-VALIDATED, EVT-REQUIREMENTS-CANDIDATE-VALIDATED
// ENGMODEL-LINKS: TR-DELTA-RECEIVE-AFTER-REFUSAL
func loadRequirementsSources(files []string) ([]requirementsSource, error) {
	sources := make([]requirementsSource, 0, len(files))
	for _, path := range files {
		src, err := loadRequirementsSource(path)
		if err != nil {
			return nil, err
		}
		sources = append(sources, src)
	}
	return sources, nil
}

// loadRequirementsSource reads and strictly decodes one requirements file.
// TRLC-LINKS: REQ-EMG-031, REQ-EMG-032, REQ-EMG-033
// ENGMODEL-LINKS: FU-MODEL-CHANGE, FU-MODEL-LOADER, FU-VALIDATION-ENGINE
func loadRequirementsSource(path string) (requirementsSource, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return requirementsSource{}, fmt.Errorf("inspect requirements: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return requirementsSource{}, fmt.Errorf("requirements path must not be a symbolic link: %s", path)
	}
	if !info.Mode().IsRegular() {
		return requirementsSource{}, fmt.Errorf("requirements path must be a regular file: %s", path)
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return requirementsSource{}, fmt.Errorf("read requirements: %w", err)
	}
	var document model.RequirementsDocument
	if err := decodeStrictYAML(source, &document); err != nil {
		return requirementsSource{}, fmt.Errorf("decode requirements %s: %w", path, err)
	}
	return requirementsSource{path: path, source: source, mode: info.Mode(), document: document}, nil
}

// modelRoot is the model root made absolute with its symlinks resolved, so
// two paths to one model share the apply lock.
// TRLC-LINKS: REQ-EMG-033
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DEP-LOCAL-WORKSPACE
func modelRoot(root string) (string, error) {
	rootPath, err := filepath.Abs(strings.TrimSpace(root))
	if err != nil {
		return "", fmt.Errorf("resolve model root: %w", err)
	}
	rootPath, err = filepath.EvalSymlinks(rootPath)
	if err != nil {
		return "", fmt.Errorf("resolve canonical model root: %w", err)
	}
	return rootPath, nil
}

// acquireRequirementsLock takes the apply lock of the model at rootPath.
// TRLC-LINKS: REQ-EMG-033, REQ-EMG-185
// ENGMODEL-LINKS: FU-MODEL-CHANGE, DEP-LOCAL-WORKSPACE
// ENGMODEL-LINKS: STATE-DELTA-LOCKED, TR-DELTA-LOCK, TR-DELTA-LOCK-BUSY, TR-DELTA-OTHER-RUN-LOCKS, TR-DELTA-OTHER-RUN-UNLOCKS
// ENGMODEL-LINKS: EVT-REQUIREMENTS-LOCK-CHANGED-BY-OTHER-RUN
func acquireRequirementsLock(rootPath string) (func() error, error) {
	lock := flock.New(filepath.Join(rootPath, ".requirements.engchange.lock"))
	locked, err := lock.TryLock()
	if err != nil {
		return nil, fmt.Errorf("acquire requirements change lock: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("requirements change already in progress: %s", rootPath)
	}
	return func() error {
		if err := lock.Unlock(); err != nil {
			return fmt.Errorf("release requirements change lock: %w", err)
		}
		return nil
	}, nil
}
