// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// rustKaniSource is a Rust file with production functions (one with Kani
// contracts through cfg_attr, one with a plain contract attribute), a
// #[cfg(kani)] module of harnesses and a helper, and a #[cfg(test)] test.
const rustKaniSource = `// TRLC-LINKS: REQ-SIM-001
#[cfg_attr(kani, kani::requires(divisor != 0))]
#[cfg_attr(kani, kani::ensures(|result: &u32| *result <= dividend))]
pub fn div(dividend: u32, divisor: u32) -> u32 { dividend / divisor }

// TRLC-LINKS: REQ-SIM-002
#[kani::modifies(slot)]
pub unsafe fn write(slot: *mut u8) { *slot = 1 }

// TRLC-LINKS: REQ-SIM-003
pub fn sum(xs: &[u8]) -> u32 { let mut t = 0; for x in xs { t += *x as u32; } t }

#[cfg(kani)]
mod verification {
    use super::*;

    // TRLC-LINKS: REQ-SIM-003
    #[kani::proof]
    #[kani::unwind(5)]
    fn sum_is_bounded() {
        let xs: [u8; 4] = kani::any();
        assert!(sum(&xs) <= 1020);
    }

    // TRLC-LINKS: REQ-SIM-001
    #[kani::proof_for_contract(div)]
    fn div_contract() { div(kani::any(), kani::any()); }

    // TRLC-LINKS: REQ-SIM-001
    #[cfg_attr(kani, kani::proof)]
    #[kani::stub(sum, fake_sum)] // the fake returns a bounded value, as sum does for 4 bytes
    // the stub of div is sound: it keeps the contract
    #[kani::stub(div, fake_div)]
    #[kani::stub(write, fake_write)]
    fn wrapped() { kani::cover!(fake_sum(&[]) == 0); }

    fn fake_sum(_xs: &[u8]) -> u32 { 0 }
}

#[cfg(test)]
mod tests {
    // TRLC-LINKS: REQ-SIM-003
    #[test]
    fn sums() {}
}
`

// A Kani harness (#[kani::proof], #[kani::proof_for_contract], also through
// cfg_attr(kani, ..)) is a test entry point of kind proof, never production
// code; an item under #[cfg(kani)] is test-only; a production function keeps
// its kani::requires, ensures and modifies attributes as contracts.
// TRLC-LINKS: REQ-EMG-252
func TestScan_ClassifiesKaniHarnessesAsProofs(t *testing.T) {
	got := scanFixture(t, "src/lib.rs", rustKaniSource)
	requireTestFlags(t, got, map[string][2]bool{ // name -> {IsTest, TestOnly}
		"CODE-DIV":          {false, false},
		"CODE-WRITE":        {false, false},
		"CODE-SUM":          {false, false},
		"CODE-SUMISBOUNDED": {true, true},
		"CODE-DIVCONTRACT":  {true, true},
		"CODE-WRAPPED":      {true, true},
		"CODE-SUMS":         {true, true},
	})
	var proofs []bool
	for _, name := range []string{"CODE-SUMISBOUNDED", "CODE-DIVCONTRACT", "CODE-WRAPPED", "CODE-SUMS", "CODE-DIV"} {
		proofs = append(proofs, got[name].Proof)
	}
	requireEqual(t, proofs, []bool{true, true, true, false, false})
	requireEqual(t, got["CODE-DIV"].Contracts, []string{"requires(divisor != 0)", "ensures(|result: &u32| *result <= dividend)"})
	requireEqual(t, got["CODE-WRITE"].Contracts, []string{"modifies(slot)"})
	requireEqual(t, [][]string{got["CODE-SUM"].Contracts, got["CODE-DIVCONTRACT"].Contracts}, [][]string{nil, nil})
}

// testOnlyOf returns the TestOnly flag of each named symbol.
func testOnlyOf(got map[string]Symbol, symbols ...string) []bool {
	out := make([]bool, 0, len(symbols))
	for _, s := range symbols {
		out = append(out, got[s].TestOnly)
	}
	return out
}

// A helper in a #[cfg(kani)] module is test-only and needs no TRLC-LINKS; a
// file with #![cfg(kani)] is test-only throughout.
// TRLC-LINKS: REQ-EMG-252
func TestScan_CfgKaniScopeIsTestOnly(t *testing.T) {
	decls, err := DeclarationsOf("src/lib.rs", []byte(rustKaniSource))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(decls, func(d Declaration) bool { return d.Name == "fake_sum" })
	requireEqual(t, []bool{i >= 0, decls[i].TestOnly, decls[i].Proof}, []bool{true, true, false})
	_, diags := scanSource(t, "src/lib.rs", rustKaniSource)
	requireEqual(t, slices.ContainsFunc(diags, func(d validate.Diagnostic) bool { return d.Code == "code.missing_trlc_link" }), false)
	inner := "#![cfg(kani)]\n// TRLC-LINKS: REQ-SIM-001\nfn helper() {}\n"
	requireEqual(t, scanFixture(t, "src/proofs.rs", inner)["CODE-HELPER"].IsTest, false)
	requireEqual(t, testOnlyOf(scanFixture(t, "src/proofs.rs", inner), "CODE-HELPER"), []bool{true})
	mixed := "#[cfg(all(kani, feature = \"x\"))]\nmod m {\n    // TRLC-LINKS: REQ-SIM-001\n    fn helper() {}\n}\n// TRLC-LINKS: REQ-SIM-002\n#[cfg(not(kani))]\nfn real() {}\n"
	requireEqual(t, testOnlyOf(scanFixture(t, "src/m.rs", mixed), "CODE-HELPER", "CODE-REAL"), []bool{true, false})
}

// harnessFacts is what a test reads of a harness.
func harnessFacts(h KaniHarness) string {
	return fmt.Sprintf("%s kind=%s module=%s target=%s unwind=%d asserts=%v covers=%v loops=%v calls=%s", h.Name, h.Kind, h.Module, h.ContractTarget,
		h.Unwind, h.Asserts, h.Covers, h.Loops, strings.Join(h.Calls, ","))
}

// functionFacts is what a test reads of a function.
func functionFacts(f KaniFunction) string {
	return fmt.Sprintf("%s unsafe=%v testOnly=%v loops=%v contracts=%d", f.Name, f.Unsafe, f.TestOnly, f.Loops, len(f.Contracts))
}

// KaniFactsOf reads each harness (kind, contract target, unwind bound,
// assertions, covers, loops, calls and stubs with their reasons) and every
// other function (unsafe, loops, calls, contracts, test-only).
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-257, REQ-EMG-258, REQ-EMG-259, REQ-EMG-260
func TestKaniFactsOfReadsHarnessesAndFunctions(t *testing.T) {
	facts, err := KaniFactsOf([]byte(rustKaniSource))
	if err != nil {
		t.Fatal(err)
	}
	var harnesses, functions []string
	for _, h := range facts.Harnesses {
		harnesses = append(harnesses, harnessFacts(h))
	}
	for _, f := range facts.Functions {
		functions = append(functions, functionFacts(f))
	}
	requireEqual(t, harnesses, []string{
		"sum_is_bounded kind=proof module=verification target= unwind=5 asserts=true covers=false loops=false calls=any,sum",
		"div_contract kind=proof_for_contract module=verification target=div unwind=0 asserts=false covers=false loops=false calls=div,any",
		"wrapped kind=proof module=verification target= unwind=0 asserts=false covers=true loops=false calls=fake_sum",
	})
	requireEqual(t, functions, []string{
		"div unsafe=false testOnly=false loops=false contracts=2",
		"write unsafe=true testOnly=false loops=false contracts=1",
		"sum unsafe=false testOnly=false loops=true contracts=0",
		"fake_sum unsafe=false testOnly=true loops=false contracts=0",
		"sums unsafe=false testOnly=true loops=false contracts=0",
	})
	requireEqual(t, facts.Harnesses[2].Stubs, []KaniStub{
		{Line: 31, Args: "sum, fake_sum", Reason: "the fake returns a bounded value, as sum does for 4 bytes"},
		{Line: 33, Args: "div, fake_div", Reason: "the stub of div is sound: it keeps the contract"},
		{Line: 34, Args: "write, fake_write", Reason: ""},
	})
}

// kani::assert counts as an assertion, and a harness without an assertion or a
// cover says so.
// TRLC-LINKS: REQ-EMG-257
func TestKaniFactsOfSeesKaniAssert(t *testing.T) {
	src := "#[kani::proof]\nfn a() { kani::assert(f(1), \"holds\"); }\n#[kani::proof]\nfn b() { let _ = f(kani::any()); }\n"
	facts, err := KaniFactsOf([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	requireEqual(t, []string{harnessFacts(facts.Harnesses[0]), harnessFacts(facts.Harnesses[1])}, []string{
		"a kind=proof module= target= unwind=0 asserts=true covers=false loops=false calls=assert,f",
		"b kind=proof module= target= unwind=0 asserts=false covers=false loops=false calls=f,any",
	})
}
