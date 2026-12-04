// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

import (
	"path/filepath"
	"testing"
)

// TRLC-LINKS: REQ-EMG-010
func TestScan(t *testing.T) {
	symbols, diags := scanRoot(t, filepath.Join("..", "..", "examples", "payments-engineering-sample", "src"))
	requireNoDiags(t, diags)
	for _, id := range []string{
		"CODE-CHECKOUT-API-GO--STARTSESSION",
		"CODE-PAYMENT-ENGINE-RS--AUTHORIZEPAYMENT",
		"CODE-RISK-SCORER-TS--CALCULATERISKSCORE",
		"CODE-PAYMENT-ENGINE-RS--NOTIFYSUPPORT",
	} {
		requireSymbol(t, symbols, id)
	}
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_IgnoresMarkerTextInsideStringLiterals(t *testing.T) {
	content := `package sample

// TRLC-LINKS: REQ-SAMPLE-001
func TestFixture(t interface{}) {
	marker := "// TRLC-LINKS: REQ-IGNORED-001\n"
	_ = marker
}
`
	_, diags := scanSource(t, "sample_test.go", content)
	requireNoDiags(t, diags)
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_RequiresTraceMarkersOnDeclarationLevel(t *testing.T) {
	content := `package sample

// TRLC-LINKS: REQ-SAMPLE-002
func TestFixture(t interface{}) {
}

// TRLC-LINKS: REQ-SAMPLE-001
`
	symbols, diags := scanSource(t, "sample_test.go", content)
	requireEqual(t, len(symbols), 1)
	requireEqual(t, symbols[0].Implements, []string{"REQ-SAMPLE-002"})
	requireDiag(t, diags, "code.trace_unattached")
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_AttachesTRLCLinksToGoTypeDeclarations(t *testing.T) {
	content := `package sample

// TRLC-LINKS: REQ-SAMPLE-001
type Document struct {
	ID string
}

// TRLC-LINKS: REQ-SAMPLE-002
type Alias = string
`
	symbols, diags := scanSource(t, "schema.go", content)
	requireNoDiags(t, diags)
	requireEqual(t, len(symbols), 2)
	requireEqual(t, linksOf(symbols[0]), symbolLinks{TraceID: "CODE-SCHEMA-GO--DOCUMENT", Implements: []string{"REQ-SAMPLE-001"}})
	requireEqual(t, linksOf(symbols[1]), symbolLinks{TraceID: "CODE-SCHEMA-GO--ALIAS", Implements: []string{"REQ-SAMPLE-002"}})
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_AttachesEngmodelLinksToDeclarations(t *testing.T) {
	content := `package sample

// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
// TRLC-LINKS: REQ-SAMPLE-001
type Document struct {
	ID string
}
`
	symbols, diags := scanSource(t, "schema.go", content)
	requireNoDiags(t, diags)
	requireEqual(t, len(symbols), 1)
	requireEqual(t, linksOf(symbols[0]), symbolLinks{
		TraceID:    "CODE-SCHEMA-GO--DOCUMENT",
		Implements: []string{"REQ-SAMPLE-001"},
		ModelLinks: []string{"FU-CODEMAP-INFERENCE", "CTRL-TRACEABILITY-COVERAGE", "DEP-LOCAL-WORKSPACE"},
	})
}

// Stacked ENGMODEL-LINKS lines above one declaration accumulate in the order
// written and a repeated identifier is kept once.
// Mutation: assigning instead of appending the identifiers of a line leaves only the last line.
// TRLC-LINKS: REQ-EMG-174
func TestScan_StackedEngmodelLinksAccumulate(t *testing.T) {
	content := `package sample

// ENGMODEL-LINKS: FU-ONE, FU-TWO
// ENGMODEL-LINKS: FU-TWO, FU-THREE
// TRLC-LINKS: REQ-SAMPLE-001
type Document struct{}
`
	symbols, _ := scanSource(t, "schema.go", content)
	requireEqual(t, len(symbols), 1)
	requireEqual(t, symbols[0].ModelLinks, []string{"FU-ONE", "FU-TWO", "FU-THREE"})
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_RequiresTRLCLinksOnEveryFunction(t *testing.T) {
	content := `package sample

type Fixture struct{}

func missingOne() {}

// TRLC-LINKS: REQ-SAMPLE-001
func linked() {}

func missingTwo() {}
`
	_, diags := scanSource(t, "sample.go", content)
	missing := requireDiag(t, diags, "code.missing_trlc_link")
	requireEqual(t, string(missing.Severity), "error")
	requireEqual(t, missing.Path, "sample.go:5,10")
}

// TRLC-LINKS: REQ-EMG-010
func TestScan_RejectsMalformedTRLCLinks(t *testing.T) {
	content := `package sample

// TRLC-` + `LINKS: "); ok {
func broken() {}
`
	_, diags := scanSource(t, "sample.go", content)
	requireEqual(t, string(requireDiag(t, diags, "code.invalid_trlc_link").Severity), "error")
}

// A marker block attaches to every named Rust item it may describe, not only to
// a function, struct or impl: an enum (above or below its #[derive]), a union, a
// trait, a static, a const and a type alias. None of them requires TRLC-LINKS.
// Mutation: dropping enum_item, static_item, const_item, type_item, union_item or
// trait_item from the Rust declaration kinds fails this test.
// TRLC-LINKS: REQ-EMG-010
func TestScan_AttachesMarkersToEveryRustItem(t *testing.T) {
	content := `/// A message.
// TRLC-LINKS: REQ-SAMPLE-001
#[derive(Clone, Debug)]
pub enum Msg {
    NoteOn(u8),
}

#[derive(Clone, Copy, Debug, PartialEq)]
// TRLC-LINKS: REQ-SAMPLE-002
pub enum LooperState {
    Empty,
}

// TRLC-LINKS: REQ-SAMPLE-003
pub static TABLE: [u8; 2] = [0, 1];

// TRLC-LINKS: REQ-SAMPLE-004
pub const LIMIT: u32 = 8;

// TRLC-LINKS: REQ-SAMPLE-005
pub type Sample = i32;

// TRLC-LINKS: REQ-SAMPLE-006
#[repr(C)]
pub union Word {
    u: u32,
    f: f32,
}

// TRLC-LINKS: REQ-SAMPLE-007
pub trait Block {}

// TRLC-LINKS: REQ-SAMPLE-008
pub struct Plain;
`
	symbols, diags := scanSource(t, "items.rs", content)
	requireNoDiags(t, diags)
	got := map[int][]string{}
	for _, s := range symbols {
		got[s.Line] = s.Implements
	}
	requireEqual(t, got, map[int][]string{
		4: {"REQ-SAMPLE-001"}, 10: {"REQ-SAMPLE-002"}, 15: {"REQ-SAMPLE-003"}, 18: {"REQ-SAMPLE-004"},
		21: {"REQ-SAMPLE-005"}, 25: {"REQ-SAMPLE-006"}, 31: {"REQ-SAMPLE-007"}, 34: {"REQ-SAMPLE-008"},
	})
}
