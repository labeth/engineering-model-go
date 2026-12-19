// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The qualification matrix of a model (ADR-EMG-338): a row per
// qualification item with its runs and the state it has on the current
// configuration. A run is current when nothing in the item's scope changed
// since it ran: the product revision, a firmware version and the enclosure
// against the baseline of the basis, and each board's revision and release
// manifest sha256 against the board now (an item of one board compares that
// board only). The item takes the status of its last current run, carried
// over when the configuration changed outside its scope; without one, its
// last result is carried over by a delta a person accepted, or the item is
// suspect; an item with neither is planned. The engine derives suspect and
// carried over and never writes them. The matrix also gives the derived
// temperature envelope of each basis (qualification_parts.go). It reads the
// model and the release manifests, nothing else.

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// QualificationMatrix is the qualification matrix of a model: its rows in
// model order and the derived temperature envelope of each basis.
type QualificationMatrix struct {
	Rows       []QualificationRow      `json:"rows"`
	Envelopes  []QualificationEnvelope `json:"envelopes,omitempty"`
	conditions map[string]conditionAt
}

// QualificationRow is one qualification item: what it closes, how, its
// scope and family, its state on the current configuration and why, the
// proposals of the sensitivity table for a suspect item and its runs.
type QualificationRow struct {
	Item         string   `json:"item"`
	Path         string   `json:"path"`
	Basis        string   `json:"basis,omitempty"`
	Product      string   `json:"product,omitempty"`
	Condition    string   `json:"condition,omitempty"`
	Clause       string   `json:"clause,omitempty"`
	Requirements []string `json:"requirements"`
	Method       string   `json:"method"`
	Board        string   `json:"board,omitempty"`
	Port         string   `json:"port,omitempty"`
	Family       string   `json:"family,omitempty"`
	// State is planned, claimed, passed, passed_with_deviation, failed or
	// suspect; CarriedOver marks a result of a run on an earlier
	// configuration that still holds (outside the item's scope, or by the
	// delta CarriedBy); Changes are what changed since the last result of a
	// suspect item.
	State       string                  `json:"state"`
	CarriedOver bool                    `json:"carriedOver,omitempty"`
	CarriedBy   string                  `json:"carriedBy,omitempty"`
	Changes     []QualificationChange   `json:"changes,omitempty"`
	Proposals   []QualificationProposal `json:"proposals,omitempty"`
	Runs        []QualificationRunView  `json:"runs,omitempty"`
}

// QualificationRunView is one run of a row: its status, who ran it, its
// configuration, whether it is current and what changed since, its
// evidence and who accepted its result.
type QualificationRunView struct {
	Path          string                        `json:"path"`
	Status        string                        `json:"status"`
	By            model.RunBy                   `json:"by"`
	Date          string                        `json:"date,omitempty"`
	Configuration *model.QualifiedConfiguration `json:"configuration,omitempty"`
	Current       bool                          `json:"current"`
	Changes       []QualificationChange         `json:"changes,omitempty"`
	Evidence      []QualificationEvidence       `json:"evidence,omitempty"`
	ToolResult    string                        `json:"toolResult,omitempty"`
	AcceptedBy    string                        `json:"acceptedBy,omitempty"`
}

// QualificationChange is one way a configuration differs from the current
// one: its kind (product_revision, board_revision, firmware or enclosure)
// and what changed.
type QualificationChange struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// QualificationProposal is the disposition an accepted row of the
// sensitivity table proposes for a suspect item.
type QualificationProposal struct {
	Sensitivity string `json:"sensitivity"`
	Change      string `json:"change"`
	Qualifier   string `json:"qualifier,omitempty"`
	Disposition string `json:"disposition"`
}

// QualificationEvidence is a piece of evidence of a run: what it is, its
// reference, whether it is pinned (a version or a sha256) and whether it is
// restricted (an xref, existence only: open it in its environment).
type QualificationEvidence struct {
	What       string `json:"what,omitempty"`
	Ref        string `json:"ref"`
	Pinned     bool   `json:"pinned"`
	Restricted bool   `json:"restricted"`
}

// conditionAt is a condition with its profile and its path.
type conditionAt struct {
	profile model.EnvironmentProfile
	cond    model.Condition
	path    string
}

// matrixBuilder builds the matrix of one model; digests caches the release
// manifest digest of each board.
type matrixBuilder struct {
	b       model.Bundle
	q       model.QualificationModel
	refs    AcceptanceRefs
	conds   map[string]conditionAt
	digests map[string]string
}

// BuildQualificationMatrix is the qualification matrix of b; a model
// without a qualification document has an empty one.
// TRLC-LINKS: REQ-EMG-393, REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func BuildQualificationMatrix(b model.Bundle) QualificationMatrix {
	q := b.Qualification.Qualification
	m := &matrixBuilder{b: b, q: q, refs: NewAcceptanceRefs(b), conds: indexConditions(q), digests: map[string]string{}}
	out := QualificationMatrix{conditions: m.conds}
	for i, it := range q.Items {
		out.Rows = append(out.Rows, m.row(indexedPath("qualification.items", i), it))
	}
	out.Envelopes = qualificationEnvelopes(b)
	return out
}

// indexConditions maps ENV-ID/CONDITION-ID to its condition.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-395
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func indexConditions(q model.QualificationModel) map[string]conditionAt {
	out := map[string]conditionAt{}
	for i, p := range q.Profiles {
		for j, cond := range p.Conditions {
			out[profileConditionKey(p, cond)] = conditionAt{profile: p, cond: cond, path: indexedPath(indexedPath("qualification.profiles", i)+".conditions", j)}
		}
	}
	return out
}

// profileConditionKey is ENV-ID/CONDITION-ID.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-395
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func profileConditionKey(p model.EnvironmentProfile, c model.Condition) string {
	return strings.TrimSpace(p.ID) + "/" + strings.TrimSpace(c.ID)
}

// condition is the condition of a reference ENV-ID/CONDITION-ID, or nil.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m QualificationMatrix) condition(ref string) *conditionAt {
	if c, ok := m.conditions[strings.TrimSpace(ref)]; ok {
		return &c
	}
	return nil
}

// row is the matrix row of one item.
// TRLC-LINKS: REQ-EMG-393, REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) row(at string, it model.QualificationItem) QualificationRow {
	r := QualificationRow{Item: strings.TrimSpace(it.ID), Path: at, Condition: strings.TrimSpace(it.Condition), Clause: strings.TrimSpace(it.Clause),
		Requirements: trimmedList(it.Requirements), Method: it.Method, Board: strings.TrimSpace(it.Board), Port: strings.TrimSpace(it.Port)}
	cond, hasCond := m.conds[r.Condition]
	if hasCond && r.Clause == "" && len(cond.cond.Clauses) > 0 {
		r.Clause = strings.TrimSpace(cond.cond.Clauses[0])
	}
	r.Family = orText(strings.TrimSpace(it.Family), clauseFamily(m.b, r.Clause))
	basis := m.basisOf(it, cond, hasCond)
	if basis != nil {
		r.Basis, r.Product = strings.TrimSpace(basis.ID), strings.TrimSpace(basis.Product)
	}
	scope := itemScope{board: r.Board, basis: basis}
	for k, run := range it.Runs {
		r.Runs = append(r.Runs, m.runView(indexedPath(at+".runs", k), scope, run))
	}
	m.deriveState(&r, it)
	return r
}

// itemScope is what the runs of an item are compared in: its board (none
// for the whole product) and its basis.
type itemScope struct {
	board string
	basis *model.CertificationBasis
}

// runView is the view of one run: its changes in the item's scope.
// TRLC-LINKS: REQ-EMG-393, REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) runView(at string, scope itemScope, run model.QualificationRun) QualificationRunView {
	v := QualificationRunView{Path: at, Status: strings.TrimSpace(run.Status), By: run.By, Date: run.Date, Configuration: run.Configuration, ToolResult: run.ToolResult}
	if run.Configuration != nil {
		v.Changes = m.scopedChanges(run.Configuration, scope.basis, scope.board)
	}
	v.Current = len(v.Changes) == 0
	for _, e := range run.Evidence {
		v.Evidence = append(v.Evidence, evidenceOf(e))
	}
	if run.AcceptedBy != nil {
		v.AcceptedBy = strings.TrimSpace(run.AcceptedBy.Actor)
	}
	return v
}

// deriveState sets the state of a row from its runs: the status of the last
// current run; else the last result carried over by an accepted delta, or
// suspect; else planned.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) deriveState(r *QualificationRow, it model.QualificationItem) {
	r.State = model.QualPlanned
	if k := lastRun(r.Runs, func(v QualificationRunView) bool { return v.Current }); k >= 0 {
		r.State = r.Runs[k].Status
		if cfg := it.Runs[k].Configuration; cfg != nil {
			r.CarriedOver = len(m.scopedChanges(cfg, m.basisByID(r.Basis), "")) > 0
		}
		return
	}
	k := lastRun(r.Runs, func(v QualificationRunView) bool { return model.IsResult(v.Status) })
	if k < 0 {
		return
	}
	if delta := m.carryingDelta(r.Item, r.Board, r.Basis); delta != "" {
		r.State, r.CarriedOver, r.CarriedBy = r.Runs[k].Status, true, delta
		return
	}
	r.State, r.Changes = model.QualSuspect, r.Runs[k].Changes
	r.Proposals = m.proposals(r.Family, r.Changes)
}

// lastRun is the index of the last run that matches, or -1.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func lastRun(runs []QualificationRunView, match func(QualificationRunView) bool) int {
	for k := len(runs) - 1; k >= 0; k-- {
		if match(runs[k]) {
			return k
		}
	}
	return -1
}

// basisOf is the basis of an item: that of the profile of its condition,
// else the basis whose product a run's configuration names.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) basisOf(it model.QualificationItem, cond conditionAt, hasCond bool) *model.CertificationBasis {
	if hasCond {
		return m.basisByID(strings.TrimSpace(cond.profile.Basis))
	}
	for _, run := range it.Runs {
		if run.Configuration == nil {
			continue
		}
		if basis := m.basisOfProduct(strings.TrimSpace(run.Configuration.Item)); basis != nil {
			return basis
		}
	}
	return nil
}

// basisOfProduct is the basis of the product, or nil.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) basisOfProduct(product string) *model.CertificationBasis {
	for i, x := range m.q.Bases {
		if strings.TrimSpace(x.Product) == product {
			return &m.q.Bases[i]
		}
	}
	return nil
}

// basisByID is the basis with the ID, or nil.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) basisByID(id string) *model.CertificationBasis {
	for i, x := range m.q.Bases {
		if id != "" && strings.TrimSpace(x.ID) == id {
			return &m.q.Bases[i]
		}
	}
	return nil
}

// clauseFamily is the sensitivity family of a clause (STD-X/CLAUSE, or
// alias::STD-X/CLAUSE of a standard the bundle holds), or "".
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func clauseFamily(b model.Bundle, ref string) string {
	std, id, ok := strings.Cut(ref, "/")
	if !ok {
		return ""
	}
	for _, s := range b.Process.Process.Standards {
		if namesStandard(std, strings.TrimSpace(s.ID)) {
			return familyOf(s, id)
		}
	}
	return ""
}

// namesStandard reports whether a standard reference, local or alias::,
// names the standard with the ID.
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func namesStandard(ref, id string) bool {
	_, local, aliased := strings.Cut(ref, "::")
	return ref == id || (aliased && local == id)
}

// familyOf is the family of a clause of the standard, or "".
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func familyOf(s model.Standard, id string) string {
	for _, cl := range s.Clauses {
		if strings.TrimSpace(cl.ID) == id {
			return strings.TrimSpace(cl.Family)
		}
	}
	return ""
}

// evidenceOf is the reference of a piece of evidence, whether it is pinned
// and whether it is restricted.
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func evidenceOf(e model.QualEvidence) QualificationEvidence {
	out := QualificationEvidence{What: strings.TrimSpace(e.What)}
	switch {
	case e.ExtRef != nil:
		out.Ref = e.ExtRef.System + ":" + e.ExtRef.Kind + ":" + e.ExtRef.Ref
		if v := strings.TrimSpace(e.ExtRef.Version); v != "" {
			out.Ref += "@" + v
		}
		out.Pinned = strings.TrimSpace(e.ExtRef.Version) != "" || e.SHA256 != ""
	case e.Path != "":
		out.Ref, out.Pinned = e.Path, e.SHA256 != ""
	case e.XRef != nil:
		out.Ref, out.Restricted = "xref:"+e.XRef.Env+"/"+e.XRef.ID, true
	}
	return out
}

// trimmedList is the list with each entry trimmed and the empty ones left
// out.
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func trimmedList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
