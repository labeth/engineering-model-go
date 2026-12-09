// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
// Command enggemara renders the engineering model into OpenSSF Gemara documents
// (L1 Vector/Principle/Guidance, L2 Capability/Threat/Control, L3 Risk/Policy,
// L5 Evaluation Log, L6 Enforcement Log, L7 Audit Log) using the official
// go-gemara SDK types, with an optional OSCAL catalog and assessment-results bridge.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/cliflags"
)

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func main() {
	args := parseArgs()
	if strings.TrimSpace(args.modelPath) == "" || strings.TrimSpace(args.outDir) == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// gemaraGuide says what enggemara writes and how to check it.
const gemaraGuide = `enggemara renders the model as OpenSSF Gemara documents with the go-gemara SDK
types: the vector, principle, guidance, capability, threat, control and risk
catalogs, the policy, the evaluation, enforcement and audit logs, the mapping
document and the lexicon. A document whose data the model lacks (guidance,
policy, mapping, audit, enforcement) is left out. --oscal-catalog-out and
--oscal-ar-out also write the OSCAL catalog and assessment results the SDK
derives; the SSP, assessment results and POA&M of engoscal stay the full OSCAL
set. The field mapping is the package documentation of
internal/export/gemara (go doc ./internal/export/gemara).

Check the written documents with scripts/validate-gemara.sh, which runs cue vet
against the official schemas (GEMARA_SCHEMA_DIR=<checkout of gemaraproj/gemara>),
and the MCP tool gemara.validate for the cross references. In this repository,
go test -run TestGemara ./... loads the documents with the go-gemara SDK loader
and its type discriminator.
`

// gemaraArgs holds the parsed enggemara command line.
type gemaraArgs struct {
	modelPath       string
	codeRoot        string
	outDir          string
	author          string
	authorID        string
	version         string
	date            string
	oscalCatalogOut string
	oscalAROut      string
	oscalAPHref     string
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func parseArgs() *gemaraArgs {
	a := &gemaraArgs{}
	flag.StringVar(&a.modelPath, "model", "", "path to engmod.yml manifest")
	flag.StringVar(&a.codeRoot, "code-root", "", "code root for inferred verification (for the evaluation log), relative to the current directory")
	flag.StringVar(&a.outDir, "out-dir", "", "output directory for Gemara YAML documents")
	flag.StringVar(&a.author, "author", "", "metadata.author.name")
	flag.StringVar(&a.authorID, "author-id", "", "metadata.author.id")
	flag.StringVar(&a.version, "version", "", "metadata.version")
	flag.StringVar(&a.date, "date", "", "metadata.date (ISO 8601)")
	flag.StringVar(&a.oscalCatalogOut, "oscal-catalog-out", "", "also emit an OSCAL Catalog (JSON) derived from the Gemara control catalog")
	flag.StringVar(&a.oscalAROut, "oscal-ar-out", "", "also emit OSCAL Assessment Results (JSON) derived from the Gemara evaluation log")
	flag.StringVar(&a.oscalAPHref, "oscal-ap-href", "", "assessment-plan href imported by the optional OSCAL Assessment Results")
	modelEnv := cliflags.Register(nil)
	flag.Usage = cliflags.Usage(flag.CommandLine, "enggemara --model <engmod.yml> --out-dir <dir> [--code-root <dir>] [--author <name>] [--version <v>]", gemaraGuide)
	flag.Parse()
	modelEnv.MustApply()
	return a
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func (a *gemaraArgs) exportOptions() engmodel.GemaraExportOptions {
	return engmodel.GemaraExportOptions{
		AuthorID:           strings.TrimSpace(a.authorID),
		AuthorName:         strings.TrimSpace(a.author),
		Version:            strings.TrimSpace(a.version),
		Date:               strings.TrimSpace(a.date),
		AssessmentPlanHref: strings.TrimSpace(a.oscalAPHref),
	}
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func run(a *gemaraArgs) error {
	opts := a.exportOptions()
	res, err := engmodel.GenerateGemaraFromFile(a.modelPath, opts)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	// The evaluation log reads the model's requirements and the code root.
	evalYAML, err := evaluationLog(a, opts)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(a.outDir, 0o755); err != nil {
		return fmt.Errorf("error creating out-dir: %w", err)
	}
	if err := writeArtifacts(a.outDir, artifactFiles(res.YAML, evalYAML)); err != nil {
		return err
	}
	return writeOSCALOutputs(a, opts)
}

// artifactFiles names every produced artifact (catalogs, logs, mapping
// document, lexicon) by its file name.
//
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func artifactFiles(documents map[string]string, evalYAML string) map[string]string {
	files := map[string]string{}
	for name, content := range documents {
		files[name+".yaml"] = content
	}
	if evalYAML != "" {
		files["evaluation-log.yaml"] = evalYAML
	}
	return files
}

// writeArtifacts writes every file into dir.
//
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func writeArtifacts(dir string, files map[string]string) error {
	for name, content := range files {
		if err := writeArtifact(filepath.Join(dir, name), content); err != nil {
			return err
		}
	}
	return nil
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func evaluationLog(a *gemaraArgs, opts engmodel.GemaraExportOptions) (string, error) {
	evalRes, err := engmodel.GenerateGemaraEvaluationLogFromFiles(engmodel.GemaraFiles{ArchitecturePath: a.modelPath, CodeRoot: cliflags.MustCodeRoot(a.codeRoot)}, opts)
	if err != nil {
		return "", fmt.Errorf("error generating evaluation log: %w", err)
	}
	return evalRes.YAML, nil
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
func writeArtifact(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("error writing %s : %w", path, err)
	}
	fmt.Fprintf(os.Stdout, "wrote %s\n", path)
	return nil
}

// TRLC-LINKS: REQ-EMG-015, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-GEMARA-EXPORTER, IF-CLI-ENGGEMARA, FLOW-ARTIFACT-EXPORT
// writeOSCALOutputs writes the optional Gemara -> OSCAL bridge outputs.
func writeOSCALOutputs(a *gemaraArgs, opts engmodel.GemaraExportOptions) error {
	if out := strings.TrimSpace(a.oscalCatalogOut); out != "" {
		js, err := engmodel.GenerateGemaraOSCALCatalogFromFile(a.modelPath, opts)
		if err != nil {
			return fmt.Errorf("error generating OSCAL catalog: %w", err)
		}
		if err := writeArtifact(out, js); err != nil {
			return err
		}
	}
	out := strings.TrimSpace(a.oscalAROut)
	if out == "" {
		return nil
	}
	js, err := engmodel.GenerateGemaraOSCALAssessmentResultsFromFiles(engmodel.GemaraFiles{ArchitecturePath: a.modelPath, CodeRoot: cliflags.MustCodeRoot(a.codeRoot)}, opts)
	if err != nil {
		return fmt.Errorf("error generating OSCAL assessment results: %w", err)
	}
	if js == "" {
		fmt.Fprintln(os.Stderr, "no controls to evaluate; skipping OSCAL assessment results")
		return nil
	}
	return writeArtifact(out, js)
}
