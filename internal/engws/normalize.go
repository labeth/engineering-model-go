// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

// engws normalize proves that splitting the documents of a model over files
// loses nothing (ADR-EMG-212). It prints the canonical form of the model
// (model.CanonicalModel: the manifest without its documents entry and every
// document merged from its files, as plain data with the lists the files
// share sorted by id), or compares it with the canonical form of another
// model: the model as committed at a git ref (the revision before the split)
// or another manifest (a merged copy). The forms are equal exactly when the
// two models hold the same content, whatever files it is spread over.
// --merged-out writes the merged one-file-per-document copy of the model.

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/gitmodel"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/yamledit"
)

// normalizeRequest is a parsed engws normalize command line.
type normalizeRequest struct {
	repo, against, ref, mergedOut string
}

// runNormalizeCommand is engws normalize [--repo DIR] [--ref REF | --against
// <engmod.yml>] [--merged-out DIR]. It returns the exit code: 0 (printed,
// equal or written), 1 when the canonical forms differ, 2 for a usage, git,
// IO or model error.
// TRLC-LINKS: REQ-EMG-217
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-MODEL-LOADER
func runNormalizeCommand(args []string, stdout, stderr io.Writer) int {
	req, err := parseNormalizeArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, commandUsage("normalize"))
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "engws normalize: %v\n%s", err, Usage)
		return 2
	}
	code, err := runNormalize(req, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "engws normalize: %v\n", err)
	}
	return code
}

// parseNormalizeArgs reads the flags of engws normalize; --ref and --against
// exclude each other and no positional argument is taken.
// TRLC-LINKS: REQ-EMG-217
func parseNormalizeArgs(args []string) (normalizeRequest, error) {
	sub := flag.NewFlagSet("engws normalize", flag.ContinueOnError)
	sub.SetOutput(io.Discard)
	var req normalizeRequest
	sub.StringVar(&req.repo, "repo", ".", "")
	sub.StringVar(&req.against, "against", "", "")
	sub.StringVar(&req.ref, "ref", "", "")
	sub.StringVar(&req.mergedOut, "merged-out", "", "")
	positional, err := parseInterspersed(sub, args)
	switch {
	case err != nil:
		return normalizeRequest{}, err
	case len(positional) != 0:
		return normalizeRequest{}, fmt.Errorf("expected no argument, got %d", len(positional))
	case req.ref != "" && req.against != "":
		return normalizeRequest{}, fmt.Errorf("--ref and --against exclude each other")
	}
	return req, nil
}

// runNormalize runs one parsed engws normalize.
// TRLC-LINKS: REQ-EMG-217
func runNormalize(req normalizeRequest, w io.Writer) (int, error) {
	manifest := filepath.Join(req.repo, "engmod.yml")
	if req.mergedOut != "" {
		if err := model.WriteMergedModel(manifest, req.mergedOut); err != nil {
			return 2, err
		}
		fmt.Fprintf(w, "wrote the merged model to %s\n", req.mergedOut)
	}
	here, err := model.CanonicalModel(manifest)
	if err != nil {
		return 2, err
	}
	other, label, err := otherCanonicalModel(req)
	if err != nil {
		return 2, err
	}
	if label != "" {
		return compareCanonical(w, canonicalPair{label: label, other: other, here: here})
	}
	if req.mergedOut == "" {
		_, err = w.Write(here)
	}
	return 0, err
}

// otherCanonicalModel returns the canonical form the model is compared with
// and its label, or no label when there is none to compare with.
// TRLC-LINKS: REQ-EMG-217, REQ-EMG-216
func otherCanonicalModel(req normalizeRequest) ([]byte, string, error) {
	switch {
	case req.ref != "":
		data, err := canonicalModelAtRef(req.repo, req.ref)
		return data, req.ref, err
	case req.against != "":
		data, err := model.CanonicalModel(req.against)
		return data, req.against, err
	}
	return nil, "", nil
}

// canonicalModelAtRef is the canonical form of the model in repo as
// committed at ref, read from a private temporary copy.
// TRLC-LINKS: REQ-EMG-217, REQ-EMG-216
func canonicalModelAtRef(repo, ref string) ([]byte, error) {
	if err := gitmodel.CheckRef(repo, ref); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "engws-normalize-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := gitmodel.WriteModelAtRef(repo, ref, dir); err != nil {
		return nil, err
	}
	return model.CanonicalModel(filepath.Join(dir, "engmod.yml"))
}

// canonicalPair is the canonical form of the model (here) and of the model
// it is compared with (other, named label).
type canonicalPair struct {
	label       string
	other, here []byte
}

// compareCanonical prints whether the two canonical forms are equal, with
// their unified diff when they are not, and returns 0 or 1.
// TRLC-LINKS: REQ-EMG-217
func compareCanonical(w io.Writer, p canonicalPair) (int, error) {
	if bytes.Equal(p.other, p.here) {
		fmt.Fprintf(w, "normalized model equals %s\n", p.label)
		return 0, nil
	}
	fmt.Fprintf(w, "normalized model differs from %s:\n", p.label)
	diff := yamledit.UnifiedDiff("normalized", p.other, p.here)
	fmt.Fprint(w, strings.TrimLeft(diff, "\n"))
	return 1, nil
}
