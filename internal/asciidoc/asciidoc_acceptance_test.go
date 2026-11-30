// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package asciidoc

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// acceptanceFixture is a complete acceptance record with every field set.
func acceptanceFixture() *model.AcceptanceRecord {
	return &model.AcceptanceRecord{Actor: "@owner", Date: "2026-11-27", Statement: "tier answered at init", Role: "decide", Independence: "author", Revision: strings.Repeat("ab", 20)}
}

// The decision records show who accepted a decision with an acceptedBy, on
// one Accepted by line with date, role, independence and revision, and its
// statement; a decision without one renders as before.
// Mutation: not calling writeDecisionAcceptance drops both lines.
// TRLC-LINKS: REQ-EMG-236
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
func TestDecisionRecordsShowAcceptedBy(t *testing.T) {
	doc := renderDecisionsDocument(buildDecisionSections([]model.Decision{
		{ID: "DEC-TIER-MVP", Title: "Tier", Status: "accepted", Date: "2026-11-27", Context: "c", Decision: "Tier: MVP", AcceptedBy: acceptanceFixture()},
		{ID: "DEC-TIER-POC", Title: "Old tier", Status: "superseded", Date: "2026-11-01", Context: "c", Decision: "Tier: PoC"},
	}))
	want := "Date:: 2026-11-27\nAccepted by:: @owner, on 2026-11-27, role decide, independence author, revision " + strings.Repeat("ab", 20) + "\nAcceptance statement:: tier answered at init\n\n=== Context"
	if !strings.Contains(doc, want) {
		t.Fatalf("decision record lacks the acceptance:\n%s", doc)
	}
	if !strings.Contains(doc, "Date:: 2026-11-01\n\n=== Context") || strings.Count(doc, "Accepted by::") != 1 {
		t.Fatalf("a decision without acceptedBy must render as before:\n%s", doc)
	}
}

// The Gemara chapter of the architecture document of the payments sample
// carries the Risk Acceptance table once a risk has an acceptance record.
// Mutation: not calling writeRiskAcceptances from the chapter drops it.
// TRLC-LINKS: REQ-EMG-236
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
func TestGemaraChapterShowsRiskAcceptance(t *testing.T) {
	bundle, err := model.LoadBundle(filepath.Join("examples", "payments-engineering-sample", "engmod.yml"))
	if err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	risks := bundle.Architecture.AuthoredArchitecture.Risks
	if len(risks) == 0 {
		t.Fatal("the payments sample has no risk")
	}
	risks[0].AcceptedBy = acceptanceFixture()
	if chapter := renderGemaraAsciiDocChapter(bundle); !strings.Contains(chapter, "=== Risk Acceptance\n") || !strings.Contains(chapter, "|"+risks[0].ID+"\n|@owner, on 2026-11-27") {
		t.Fatalf("the Gemara chapter lacks the risk acceptance of %s:\n%s", risks[0].ID, chapter)
	}
}

// The architecture document lists each risk with an acceptance record in a
// Risk Acceptance table: the record on one line, the statement and the
// findings it accepts; without any record there is no table.
// Mutation: skipping the rows of risks with acceptedBy leaves no table.
// TRLC-LINKS: REQ-EMG-236
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
func TestArchitectureDocumentShowsRiskAcceptance(t *testing.T) {
	var b strings.Builder
	writeRiskAcceptances(&b, []model.Risk{
		{ID: "RISK-PR-BLOCK", AcceptsFindings: []string{"pr.human_review_missing", "pr.size_over_limit"}, AcceptedBy: acceptanceFixture()},
		{ID: "RISK-OPEN"},
	})
	got := b.String()
	for _, want := range []string{"=== Risk Acceptance\n", "|RISK-PR-BLOCK\n|@owner, on 2026-11-27, role decide, independence author, revision ", "|tier answered at init\n|pr.human_review_missing, pr.size_over_limit\n"} {
		if !strings.Contains(got, want) {
			t.Fatalf("risk acceptance table lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "RISK-OPEN") {
		t.Fatalf("a risk without acceptedBy must not be listed:\n%s", got)
	}
	var none strings.Builder
	writeRiskAcceptances(&none, []model.Risk{{ID: "RISK-OPEN"}})
	if none.Len() != 0 {
		t.Fatalf("no acceptance record, no table: %q", none.String())
	}
}
