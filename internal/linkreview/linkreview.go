// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE

// Package linkreview evaluates the requirement links of one model and
// prepares their review: the links that need review (pinned to another
// version than the dependency, broken or claimed) with the child item before
// (at the link's pinned version) and after (at the dependency pin), both
// resolved with the workspace off from the module cache or registry, the
// difference in meaning between them (reqlinks.MeaningChanges, decision
// D23), and the line-preserving edit that records an accepted review in the
// requirement link file. engws review-links writes the edit; the MCP server
// only shows it.
package linkreview

import (
	"bytes"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/reqlinks"
	"github.com/labeth/engineering-model-go/internal/yamledit"
	"gopkg.in/yaml.v3"
)

// ItemView is a contract item as a review shows it: the item and its
// realizing requirements, sorted by ID. A realizer's status is shown, never
// compared.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
type ItemView struct {
	ID                   string         `json:"id"`
	Kind                 string         `json:"kind"`
	Text                 string         `json:"text"`
	VerificationCriteria string         `json:"verificationCriteria,omitempty"`
	Realizers            []RealizerView `json:"realizers"`
}

// RealizerView is one realizing requirement of an ItemView.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
type RealizerView struct {
	ID                   string `json:"id"`
	Text                 string `json:"text"`
	VerificationCriteria string `json:"verificationCriteria,omitempty"`
	Status               string `json:"status,omitempty"`
}

// Review is one link that needs review: its state and review status, the
// parent requirement, the child item at the pinned version (Before, nil
// with BeforeNote when it cannot be resolved) and at the dependency pin
// (After, nil when the item is gone or not resolved), and Changes, the
// difference in meaning between them (empty when both are known and the
// meaning is the same).
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
type Review struct {
	ID         string    `json:"id"`
	Child      string    `json:"child"`
	State      string    `json:"state"`
	Status     string    `json:"status"`
	Parent     string    `json:"parent,omitempty"`
	ParentText string    `json:"parentText,omitempty"`
	Pinned     string    `json:"pinnedVersion"`
	Version    string    `json:"dependencyVersion"`
	Before     *ItemView `json:"before,omitempty"`
	BeforeNote string    `json:"beforeNote,omitempty"`
	After      *ItemView `json:"after,omitempty"`
	Changes    []string  `json:"changes,omitempty"`
	Detail     string    `json:"detail,omitempty"`
}

// NewItemView converts an item; nil stays nil.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func NewItemView(item *reqlinks.Item) *ItemView {
	if item == nil {
		return nil
	}
	view := &ItemView{ID: item.ID, Kind: string(item.Kind), Text: OneLine(item.Text), VerificationCriteria: OneLine(item.VerificationCriteria), Realizers: []RealizerView{}}
	for _, r := range item.Realizers {
		view.Realizers = append(view.Realizers, RealizerView{ID: r.ID, Text: OneLine(r.Text), VerificationCriteria: OneLine(r.VerificationCriteria), Status: strings.TrimSpace(r.Status)})
	}
	sort.SliceStable(view.Realizers, func(i, j int) bool { return view.Realizers[i].ID < view.Realizers[j].ID })
	return view
}

// OneLine collapses whitespace like the meaning serialization.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func OneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Lines renders an item view as one line for the item and one per realizer
// (its meaning: text and verification criteria).
// TRLC-LINKS: REQ-EMG-101
func (v *ItemView) Lines() []string {
	head := fmt.Sprintf("%s %s: %s", v.Kind, v.ID, v.Text)
	if v.VerificationCriteria != "" {
		head += " (verification: " + v.VerificationCriteria + ")"
	}
	out := []string{head}
	for _, r := range v.Realizers {
		line := fmt.Sprintf("%s: %s", r.ID, r.Text)
		if r.VerificationCriteria != "" {
			line += " (verification: " + r.VerificationCriteria + ")"
		}
		out = append(out, line)
	}
	return out
}

// NeedsReview reports whether a link is listed for review: pinned to
// another version than the dependency (version_mismatch, or a stale pin of
// an unresolved dependency), broken, or claimed. A link to a workspace
// checkout (local) is never listed: a checkout has no version to review.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func NeedsReview(s reqlinks.LinkStatus) bool {
	if s.State == reqlinks.StateLocal {
		return false
	}
	return s.NeedsReview() || (s.State == reqlinks.StateUnresolved && s.Pinned != s.Version)
}

// Context is a model with its links evaluated at the current pins.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
type Context struct {
	Manifest string
	Bundle   model.Bundle
	Statuses []reqlinks.LinkStatus
}

// Evaluate loads the model of manifest, composes it with options and
// evaluates its links. A model without documents.reqLinks has no statuses
// and is not composed.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-SYSTEM-COMPOSITION
func Evaluate(manifest string, options composition.ResolutionOptions) (Context, error) {
	ctx, _, err := evaluate(manifest, options)
	return ctx, err
}

// evaluate is Evaluate, also returning the composition.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func evaluate(manifest string, options composition.ResolutionOptions) (Context, composition.CompositionResult, error) {
	bundle, err := model.LoadBundle(manifest)
	if err != nil {
		return Context{}, composition.CompositionResult{}, err
	}
	if !bundle.Sources.Has("reqLinks") {
		return Context{Manifest: manifest, Bundle: bundle}, composition.CompositionResult{}, nil
	}
	return EvaluateBundle(manifest, bundle, options)
}

// EvaluateBundle is Evaluate for a loaded bundle (for example one with an
// edited link file in memory), also returning the composition.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106, REQ-EMG-119
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-SYSTEM-COMPOSITION
func EvaluateBundle(manifest string, bundle model.Bundle, options composition.ResolutionOptions) (Context, composition.CompositionResult, error) {
	if len(bundle.Manifest.Dependencies) == 0 {
		return Context{Manifest: manifest, Bundle: bundle}, composition.CompositionResult{}, nil
	}
	comp, err := composition.GenerateCompositionForBundle(bundle, options)
	if err != nil {
		return Context{}, comp, err
	}
	if comp.Root == nil {
		return Context{}, comp, fmt.Errorf("%s does not compose: %s", filepath.Base(manifest), firstError(comp))
	}
	ctx := Context{Manifest: manifest, Bundle: bundle, Statuses: reqlinks.EvaluateLinks(comp.Root.Bundle, composition.LinkDependencies(comp.Root))}
	for i := range ctx.Statuses {
		if s := &ctx.Statuses[i]; s.State == reqlinks.StateUnresolved {
			s.Detail = fmt.Sprintf("%s (links are reviewed against published versions; publish %s or make its registry reachable): %s", s.Detail, s.Alias, firstError(comp))
		}
	}
	return ctx, comp, nil
}

// Published returns options with the workspace off: links are reviewed and
// accepted against the published dependency at its pin, the content every
// user of the pin resolves, never a workspace checkout (decisions D9, D23).
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func Published(options composition.ResolutionOptions) composition.ResolutionOptions {
	options.Workspace = model.WorkspaceOff
	return options
}

// EvaluateForAccept is Evaluate with the workspace off (Published). A
// dependency that does not resolve that way (the version is not published
// or the registry is unreachable) leaves its links unresolved, so Accept
// refuses them; their Detail names the cause.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-SYSTEM-COMPOSITION
func EvaluateForAccept(manifest string, options composition.ResolutionOptions) (Context, error) {
	ctx, _, err := evaluate(manifest, Published(options))
	if err != nil {
		return Context{}, fmt.Errorf("links are reviewed against the published dependency at its pin, composed with the workspace off, and that failed: %w", err)
	}
	return ctx, nil
}

// firstError returns the first error diagnostic of a composition as text,
// or "unknown error"; a composition with more errors says how many.
// TRLC-LINKS: REQ-EMG-101
func firstError(comp composition.CompositionResult) string {
	var first string
	n := 0
	for _, d := range comp.Diagnostics {
		if d.Severity != "error" {
			continue
		}
		if n == 0 {
			first = d.Code + ": " + d.Message
		}
		n++
	}
	switch n {
	case 0:
		return "unknown error"
	case 1:
		return first
	}
	return fmt.Sprintf("%s (and %d more errors)", first, n-1)
}

// Reviews returns every link of ctx that needs review, with the item at the
// pinned version resolved through options with the workspace off (module
// cache, else the registry; never a workspace checkout, whose content is
// not that version's) and the difference in meaning to the item at the
// dependency pin.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func Reviews(ctx Context, options composition.ResolutionOptions) []Review {
	parents := map[string]string{}
	for _, r := range ctx.Bundle.Requirements.Requirements {
		parents[strings.TrimSpace(r.ID)] = OneLine(r.Text)
	}
	rv := reviewer{ctx: ctx, options: options, parents: parents, cache: VersionCache{}}
	reviews := []Review{}
	for _, s := range ctx.Statuses {
		if NeedsReview(s) {
			reviews = append(reviews, rv.review(s))
		}
	}
	return reviews
}

// reviewer holds what Reviews shares between the links it lists.
type reviewer struct {
	ctx     Context
	options composition.ResolutionOptions
	parents map[string]string
	cache   VersionCache
}

// review builds the Review of one link status.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func (rv reviewer) review(s reqlinks.LinkStatus) Review {
	review := Review{
		ID: s.ID, Child: s.Child, State: string(s.State), Status: s.Status, Parent: s.Parent, ParentText: rv.parents[s.Parent],
		Pinned: s.Pinned, Version: s.Version, After: NewItemView(s.Item), Detail: s.Detail,
	}
	before, note := s.Item, ""
	if s.Pinned != s.Version || s.Item == nil {
		ref := ItemRef{Alias: s.Alias, ID: s.ItemID, Version: s.Pinned}
		before, note = rv.cache.Item(rv.ctx.Bundle, ref, rv.options)
	}
	review.Before, review.BeforeNote = NewItemView(before), note
	if before != nil && s.Item != nil {
		review.Changes = reqlinks.MeaningChanges(*before, *s.Item)
	}
	return review
}

// VersionCache resolves the published contract items of a dependency at a
// version once per alias and version.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-101
type VersionCache map[string]versionItems

// versionItems is one resolution: the items, or the note why it failed.
type versionItems struct {
	items map[string]reqlinks.Item
	note  string
}

// ItemRef names a contract item of a dependency at a version.
type ItemRef struct {
	Alias   string
	ID      string
	Version string
}

// DepVersion names a dependency alias at a version.
type DepVersion struct {
	Alias   string
	Version string
}

// Item returns the item ref of its dependency of system at its version
// (workspace off), or nil and a note: "before: version vX not available
// offline (...)" when the version does not resolve, "before: alias::ID does
// not exist at vX" when the item is not published there.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-101
func (c VersionCache) Item(system model.Bundle, ref ItemRef, options composition.ResolutionOptions) (*reqlinks.Item, string) {
	if ref.Version == "" {
		return nil, "before: the link names no pinned version"
	}
	key := ref.Alias + "@" + ref.Version
	got, done := c[key]
	if !done {
		got.items, got.note = ItemsAtVersion(system, DepVersion{Alias: ref.Alias, Version: ref.Version}, options)
		c[key] = got
	}
	if got.items == nil {
		return nil, got.note
	}
	if item, ok := got.items[ref.ID]; ok {
		return &item, ""
	}
	return nil, fmt.Sprintf("before: %s::%s does not exist at %s", ref.Alias, ref.ID, ref.Version)
}

// ItemsAtVersion resolves dependency dep of system at its version with the
// workspace off (options otherwise; use lock check so no lock is written)
// and returns its published contract items, or a note naming the first
// composition error when the version cannot be resolved.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-101, REQ-EMG-106
func ItemsAtVersion(system model.Bundle, dep DepVersion, options composition.ResolutionOptions) (map[string]reqlinks.Item, string) {
	moved := system
	moved.Manifest.Dependencies = append([]model.ManifestDependency(nil), system.Manifest.Dependencies...)
	for i := range moved.Manifest.Dependencies {
		if moved.Manifest.Dependencies[i].Alias == dep.Alias {
			moved.Manifest.Dependencies[i].Version = dep.Version
		}
	}
	unavailable := fmt.Sprintf("before: version %s not available offline", dep.Version)
	comp, err := composition.GenerateCompositionForBundle(moved, Published(options))
	if err != nil {
		return nil, unavailable + " (" + err.Error() + ")"
	}
	if items, ok := publishedAt(comp, dep); ok {
		return items, ""
	}
	return nil, unavailable + " (" + firstError(comp) + ")"
}

// publishedAt returns the published items of dep in a composition.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-101, REQ-EMG-106
func publishedAt(comp composition.CompositionResult, dep DepVersion) (map[string]reqlinks.Item, bool) {
	if comp.Root == nil {
		return nil, false
	}
	for _, d := range composition.LinkDependencies(comp.Root) {
		if d.Alias == dep.Alias && d.Version == dep.Version {
			return reqlinks.PublishedItems(d.Bundle, d.Publications...), true
		}
	}
	return nil, false
}

// DiffLines marks lines only in before with "- ", only in after with "+ "
// and common lines with "  ", in document order (a longest common
// subsequence walk). With no before, every after line is shown unmarked.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func DiffLines(before, after []string, haveBefore bool) []string {
	var out []string
	if !haveBefore {
		for _, l := range after {
			out = append(out, "  "+l)
		}
		return out
	}
	w := diffWalk{before: before, after: after, lcs: lcsTable(before, after)}
	for w.i < len(before) || w.j < len(after) {
		out = append(out, w.step())
	}
	return out
}

// diffWalk is the position of the longest-common-subsequence walk of
// DiffLines.
type diffWalk struct {
	before, after []string
	lcs           [][]int
	i, j          int
}

// matches reports whether both walks stand on the same line.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func (w *diffWalk) matches() bool {
	return w.i < len(w.before) && w.j < len(w.after) && w.before[w.i] == w.after[w.j]
}

// takesBefore reports whether the walk emits a removed line: the after
// lines are used up, or dropping the before line keeps at least as long a
// common subsequence.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func (w *diffWalk) takesBefore() bool {
	return w.j == len(w.after) || (w.i < len(w.before) && w.lcs[w.i+1][w.j] >= w.lcs[w.i][w.j+1])
}

// step emits the next diff line and advances the walk.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func (w *diffWalk) step() string {
	switch {
	case w.matches():
		line := "  " + w.after[w.j]
		w.i++
		w.j++
		return line
	case w.takesBefore():
		line := "- " + w.before[w.i]
		w.i++
		return line
	}
	line := "+ " + w.after[w.j]
	w.j++
	return line
}

// lcsTable returns the longest-common-subsequence lengths of the suffixes of
// before and after.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func lcsTable(before, after []string) [][]int {
	lcs := make([][]int, len(before)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(after)+1)
	}
	grid := lcsGrid{before: before, after: after, cells: lcs}
	for i := len(before) - 1; i >= 0; i-- {
		grid.fillRow(i)
	}
	return lcs
}

// lcsGrid is the table of an LCS computation with the lines it compares.
type lcsGrid struct {
	before, after []string
	cells         [][]int
}

// fillRow fills row i of the table for the line at before[i].
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
func (g lcsGrid) fillRow(i int) {
	for j := len(g.after) - 1; j >= 0; j-- {
		if g.before[i] == g.after[j] {
			g.cells[i][j] = g.cells[i+1][j+1] + 1
		} else {
			g.cells[i][j] = max(g.cells[i+1][j], g.cells[i][j+1])
		}
	}
}

// Acceptance is the edit that records the review of one link: the link
// status it accepts and the requirement link file content before and after.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
type Acceptance struct {
	Status reqlinks.LinkStatus
	Path   string
	Before []byte
	After  []byte
}

// AcceptRequest is the review to record: link ID, the actor By, the
// Rationale and the review Date (YYYY-MM-DD).
type AcceptRequest struct {
	ID        string
	By        string
	Rationale string
	Date      string
}

// AcceptReview prepares the review of link req.ID in ctx: pinned.version set
// to the dependency pin (the version reviewed), reviewedBy, reviewedOn
// (date, YYYY-MM-DD), the rationale and status accepted, editing only the
// touched lines of data (the requirement link file that defines the link). It
// refuses an actor the model does not define, an unknown link, a broken
// link and one whose item is not resolved at the dependency pin. Nothing is
// written.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-106
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func AcceptReview(ctx Context, data []byte, req AcceptRequest) (Acceptance, error) {
	if !ctx.Bundle.Sources.Has("reqLinks") {
		return Acceptance{}, fmt.Errorf("%s names no documents.reqLinks", filepath.Base(ctx.Manifest))
	}
	if !isActor(ctx, req.By) {
		return Acceptance{}, fmt.Errorf("--by %s is not an actor of the model (architecture.actors)", req.By)
	}
	status, err := acceptableStatus(ctx, req.ID)
	if err != nil {
		if status == nil {
			return Acceptance{}, err
		}
		return Acceptance{Status: *status}, err
	}
	path := LinkFile(ctx.Bundle, req.ID)
	edited, err := applyAcceptEdits(data, *status, req)
	if err != nil {
		return Acceptance{Status: *status}, fmt.Errorf("%s: link %s: %w", filepath.Base(path), req.ID, err)
	}
	var check model.ReqLinksDocument
	dec := yaml.NewDecoder(bytes.NewReader(edited))
	dec.KnownFields(true)
	if err := dec.Decode(&check); err != nil {
		return Acceptance{Status: *status}, fmt.Errorf("%s: edit produced invalid YAML (nothing written): %w", filepath.Base(path), err)
	}
	return Acceptance{Status: *status, Path: path, Before: data, After: edited}, nil
}

// LinkFile is the requirement link file that defines link id: the file to
// read and edit for it. It is the first link file when no file defines it
// (AcceptReview then refuses the unknown link), and "" without a link file.
// TRLC-LINKS: REQ-EMG-101, REQ-EMG-215
func LinkFile(b model.Bundle, id string) string {
	if file, ok := b.Sources.EntityFile("reqLinks", id); ok {
		return file
	}
	if files := b.Sources.Files("reqLinks"); len(files) > 0 {
		return files[0]
	}
	return ""
}

// isActor reports whether the model defines actor id.
// TRLC-LINKS: REQ-EMG-101
func isActor(ctx Context, id string) bool {
	for _, a := range ctx.Bundle.Architecture.AuthoredArchitecture.Actors {
		if strings.TrimSpace(a.ID) == id {
			return true
		}
	}
	return false
}

// acceptableStatus returns the status of link id, with an error (and the
// status when the link exists) when it cannot be accepted.
// TRLC-LINKS: REQ-EMG-101
func acceptableStatus(ctx Context, id string) (*reqlinks.LinkStatus, error) {
	var status *reqlinks.LinkStatus
	for i := range ctx.Statuses {
		if ctx.Statuses[i].ID == id {
			status = &ctx.Statuses[i]
		}
	}
	switch {
	case status == nil:
		return nil, fmt.Errorf("no requirement link %s in documents.reqLinks", id)
	case status.State == reqlinks.StateBroken:
		return status, fmt.Errorf("link %s is broken: %s does not exist at %s; remove the link or link another contract item", id, status.Child, status.Version)
	case status.Item == nil:
		return status, fmt.Errorf("link %s cannot be accepted: %s (%s)", id, status.State, status.Detail)
	}
	return status, nil
}

// applyAcceptEdits sets the touched keys of link req.ID in data, skipping
// the keys that already hold the value.
// TRLC-LINKS: REQ-EMG-101
func applyAcceptEdits(data []byte, status reqlinks.LinkStatus, req AcceptRequest) ([]byte, error) {
	item := yamledit.ListItem{Keys: []string{"reqLinks"}, IDKey: "id", ID: req.ID}
	link := yamledit.FindListItem(item)
	item.Sub = []string{"pinned"}
	pinned := yamledit.FindListItem(item)
	edits := []struct {
		at    yamledit.KeyAt
		value string
	}{
		{yamledit.KeyAt{Find: pinned, Key: "version"}, status.Version},
		{yamledit.KeyAt{Find: link, Key: "status"}, model.ReqLinkAccepted},
		{yamledit.KeyAt{Find: link, Key: "rationale"}, OneLine(req.Rationale)},
		{yamledit.KeyAt{Find: link, Key: "reviewedBy"}, req.By},
		{yamledit.KeyAt{Find: link, Key: "reviewedOn"}, req.Date},
	}
	edited := data
	var err error
	for _, e := range edits {
		if current, ok := scalarAt(edited, e.at); ok && current == e.value {
			continue
		}
		if edited, err = yamledit.SetKey(edited, e.at, yamledit.Scalar(e.value)); err != nil {
			return nil, err
		}
	}
	return edited, nil
}

// Patch renders the acceptance as a unified-style line diff of the link
// file under name: "--- a/name", "+++ b/name", then the changed lines
// marked "-" and "+" with the unchanged lines around them omitted.
// TRLC-LINKS: REQ-EMG-106
func (a Acceptance) Patch(name string) string {
	before := strings.Split(strings.TrimSuffix(string(a.Before), "\n"), "\n")
	after := strings.Split(strings.TrimSuffix(string(a.After), "\n"), "\n")
	var b strings.Builder
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n", name, name)
	for _, line := range DiffLines(before, after, true) {
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "+ ") {
			b.WriteString(line[:1] + line[2:] + "\n")
		}
	}
	return b.String()
}

// scalarAt returns the scalar value of key in the mapping found by find.
// TRLC-LINKS: REQ-EMG-101
func scalarAt(data []byte, at yamledit.KeyAt) (string, bool) {
	root, err := yamledit.Parse(data)
	if err != nil {
		return "", false
	}
	mapping, err := at.Find(root)
	if err != nil {
		return "", false
	}
	value := yamledit.MappingValue(mapping, at.Key)
	if value == nil || value.Kind != yaml.ScalarNode {
		return "", false
	}
	return value.Value, true
}
