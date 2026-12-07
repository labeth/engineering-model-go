// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package quint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

const (
	kindsManifest  = "testdata/kinds/engmod.yml"
	kindsGoldenDir = "testdata/golden/kinds"
)

// loadKinds loads the kinds fixture so a test can change it before
// generating.
func loadKinds(t *testing.T) model.Bundle {
	t.Helper()
	bundle, err := model.LoadBundle(kindsManifest)
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

// generateBundle generates a bundle that must generate.
func generateBundle(t *testing.T, bundle model.Bundle) Result {
	t.Helper()
	result, err := Generate(bundle)
	if err != nil {
		t.Fatalf("Generate: %v\n%s", err, diagnosticMessages(result))
	}
	return result
}

// kindsModule generates the kinds fixture and returns its one module.
func kindsModule(t *testing.T) File {
	t.Helper()
	result := generateBundle(t, loadKinds(t))
	if len(result.Files) != 1 {
		t.Fatalf("want one module, got %d", len(result.Files))
	}
	return result.Files[0]
}

// requirement returns a pointer to the requirement id of the bundle.
func requirement(t *testing.T, bundle *model.Bundle, id string) *model.Requirement {
	t.Helper()
	for i := range bundle.Requirements.Requirements {
		if bundle.Requirements.Requirements[i].ID == id {
			return &bundle.Requirements.Requirements[i]
		}
	}
	t.Fatalf("no requirement %s", id)
	return nil
}

// machine returns a pointer to the only machine of the bundle.
func machine(bundle *model.Bundle) *model.Machine {
	return &bundle.Architecture.AuthoredArchitecture.Machines[0]
}

// checkOf returns the report entry of a requirement.
func checkOf(t *testing.T, result Result, id string) RequirementCheck {
	t.Helper()
	for _, c := range result.Requirements {
		if c.Requirement == id {
			return c
		}
	}
	t.Fatalf("no report entry for %s in %+v", id, result.Requirements)
	return RequirementCheck{}
}

// requireError checks that generation fails with an error diagnostic of the
// code at the path whose message holds the text.
func requireError(t *testing.T, bundle model.Bundle, want diagnosticCase) {
	t.Helper()
	result, err := Generate(bundle)
	if err == nil {
		t.Fatalf("expected %s, generation passed", want.code)
	}
	if !hasErrorDiagnostic(result, want) {
		t.Fatalf("no %s at %s containing %q in:\n%s", want.code, want.path, want.message, diagnosticMessages(result))
	}
}

// failure names the error diagnostic a test expects.
func failure(code, path, message string) diagnosticCase {
	return diagnosticCase{code: code, path: path, message: message}
}

// The module of the kinds fixture is a golden file, and the real Quint
// typechecks, runs and verifies it in the check package.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287, REQ-EMG-288, REQ-EMG-289
func TestGoldenModuleOfKindsFixture(t *testing.T) {
	file := kindsModule(t)
	path := filepath.Join(kindsGoldenDir, file.Name)
	if os.Getenv("ENGMOD_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(kindsGoldenDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(file.Text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (ENGMOD_UPDATE_GOLDEN=1 writes it): %v", err)
	}
	if file.Text != string(want) {
		t.Fatalf("generated module differs from %s (ENGMOD_UPDATE_GOLDEN=1 rewrites it)\n--- got\n%s\n--- want\n%s", path, file.Text, want)
	}
	checkModuleLayout(t, file.Text)
}

// A model whose requirements use no kind field, or only the defaults
// (kind reaction, evidence), generates the same module as before the kinds:
// the payments golden is unchanged and nothing is reported.
//
// TRLC-LINKS: REQ-EMG-291
func TestDefaultKindFieldsKeepTheModuleByteIdentical(t *testing.T) {
	result := generateBundle(t, paymentsWithDefaultKindFields(t))
	want, err := os.ReadFile(filepath.Join(goldenDir, "sm_payments_auth.qnt"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Files[0].Text != string(want) {
		t.Fatalf("default kind fields changed the module:\n%s", result.Files[0].Text)
	}
	if len(result.Requirements) != 0 || len(result.Files[0].Temporal) != 0 {
		t.Fatalf("default kind fields reported %+v", result.Requirements)
	}
}

// paymentsWithDefaultKindFields loads the payments fixture with kind
// reaction on its first requirement and evidence test on each.
func paymentsWithDefaultKindFields(t *testing.T) model.Bundle {
	t.Helper()
	bundle, err := model.LoadBundle(fixtureManifest)
	if err != nil {
		t.Fatal(err)
	}
	bundle.Requirements.Requirements[0].Kind = "reaction"
	for i := range bundle.Requirements.Requirements {
		bundle.Requirements.Requirements[i].Evidence = []string{"test"}
	}
	return bundle
}

// An invariant requirement is checked by the machine invariant that lists it,
// under the existing inv_ name; one that no invariant lists is reported as
// unchecked.
//
// TRLC-LINKS: REQ-EMG-285
func TestInvariantKindIsCheckedByTheMachineInvariantThatListsIt(t *testing.T) {
	bundle := loadKinds(t)
	result := generateBundle(t, bundle)
	got := checkOf(t, result, "REQ-FW-001")
	if got.Kind != "invariant" || got.Machine != "SM-FW-AUDIO" || strings.Join(got.Checks, ",") != "inv_fw_001" {
		t.Fatalf("report %+v", got)
	}
	requireContains(t, result.Files[0].Text, "  val inv_fw_001 = ")
	machine(&bundle).Invariants[0].Requirements = nil
	requirement(t, &bundle, "REQ-FW-001").AppliesTo = []string{"SM-FW-AUDIO"}
	got = checkOf(t, generateBundle(t, bundle), "REQ-FW-001")
	if len(got.Checks) != 0 || !strings.Contains(got.Note, "nothing checks it") {
		t.Fatalf("unlisted invariant requirement %+v", got)
	}
}

// A bounded-response requirement gets the clock its deadline names (added as
// a step counter when the machine has no such variable), a monitor that a
// trigger opens at 0 and the response closes, and a val that bounds it.
//
// TRLC-LINKS: REQ-EMG-286
func TestBoundedResponseGetsAClockAMonitorAndADeadlineCheck(t *testing.T) {
	file := kindsModule(t)
	requireContains(t, file.Text,
		"  var v_cycles: int\n", "  var dl_req_fw_002: int\n", "    v_cycles' = 0,\n", "    dl_req_fw_002' = -1,\n",
		"    v_cycles' = if (v_cycles < 3) v_cycles + 1 else v_cycles,\n",
		"    dl_req_fw_002' = if (dl_req_fw_002 >= 0) (if (dl_req_fw_002 + 1 < 3) dl_req_fw_002 + 1 else 3) else 0,\n    sc_req_fw_004' = sc_req_fw_004,\n    sc_req_fw_005' = sc_req_fw_005,\n    lastTransition' = \"TR-FW-001\",\n",
		"    dl_req_fw_002' = -1,\n    sc_req_fw_004' = sc_req_fw_004,\n    sc_req_fw_005' = sc_req_fw_005,\n    lastTransition' = \"TR-FW-002\",\n",
		"  val deadline_req_fw_002 = dl_req_fw_002 <= 2\n")
	var deadline *Invariant
	for i := range file.Invariants {
		if file.Invariants[i].Name == "deadline_req_fw_002" {
			deadline = &file.Invariants[i]
		}
	}
	if deadline == nil || deadline.Kind != "deadline" || strings.Join(deadline.Requirements, ",") != "REQ-FW-002" {
		t.Fatalf("deadline check %+v in %+v", deadline, file.Invariants)
	}
}

// A clock that is an authored Integer variable is used as it is: a step
// advances the monitor by the increase of the clock, a reset is no tick.
//
// TRLC-LINKS: REQ-EMG-286
func TestBoundedResponseOnAnAuthoredClockCountsItsIncrease(t *testing.T) {
	bundle := loadKinds(t)
	m := machine(&bundle)
	m.Variables = append(m.Variables, model.MachineVariable{Name: "cycles", Type: "Integer", Initial: 0})
	m.Transitions[0].Effect = "cycles := cycles + 2"
	text := generateBundle(t, bundle).Files[0].Text
	requireContains(t, text,
		"dl_req_fw_002' = if (dl_req_fw_002 >= 0) (if (dl_req_fw_002 + (if ((v_cycles + 2) > v_cycles) (v_cycles + 2) - v_cycles else 0) < 3) dl_req_fw_002 + (if ((v_cycles + 2) > v_cycles) (v_cycles + 2) - v_cycles else 0) else 3) else 0,",
		"    dl_req_fw_002' = dl_req_fw_002,\n    sc_req_fw_004' = true,")
	if strings.Contains(text, "if (v_cycles < 3)") {
		t.Error("an authored clock must not be counted by the generator")
	}
	m.Variables[1].Type, m.Variables[1].Initial = "Boolean", false
	m.Transitions[0].Effect = ""
	requireError(t, bundle, failure("quint.type_mismatch", "requirements[1].deadline.clock", "not an Integer"))
}

// A clock is resolved like the model resolves it: MACHINE-ID.variable names
// the variable of that machine, and a variable of another machine is an
// error because this machine cannot count it.
//
// TRLC-LINKS: REQ-EMG-286
func TestBoundedResponseClockIsResolvedLikeTheModel(t *testing.T) {
	bundle := loadKinds(t)
	m := machine(&bundle)
	m.Variables = append(m.Variables, model.MachineVariable{Name: "ticks", Type: "Integer", Initial: 0})
	requirement(t, &bundle, "REQ-FW-002").Deadline.Clock = "SM-FW-AUDIO.ticks"
	text := generateBundle(t, bundle).Files[0].Text
	if strings.Contains(text, "var v_cycles") || !strings.Contains(text, "  var v_ticks: int\n") {
		t.Fatalf("the qualified clock must be the authored variable:\n%s", text)
	}
	other := model.Machine{ID: "SM-FW-TIMER", Initial: "STATE-T", States: []model.MachineState{{ID: "STATE-T"}},
		Variables: []model.MachineVariable{{Name: "period", Type: "Integer", Initial: 0}}}
	bundle.Architecture.AuthoredArchitecture.Machines = append(bundle.Architecture.AuthoredArchitecture.Machines, other)
	requirement(t, &bundle, "REQ-FW-002").Deadline.Clock = "period"
	requireError(t, bundle, failure("quint.clock_elsewhere", "requirements[1].deadline.clock", `machine "SM-FW-TIMER"`))
}

// A bounded-response requirement without a usable deadline or response is an
// error, not a check that passes without checking.
//
// TRLC-LINKS: REQ-EMG-286
func TestBoundedResponseWithoutDeadlineOrResponseIsAnError(t *testing.T) {
	bundle := loadKinds(t)
	requirement(t, &bundle, "REQ-FW-002").Deadline = nil
	requireError(t, bundle, failure("quint.deadline_missing", "requirements[1].deadline", "REQ-FW-002"))
	bundle = loadKinds(t)
	requirement(t, &bundle, "REQ-FW-002").Deadline.Bound = 1.5
	requireError(t, bundle, failure("quint.invalid_deadline", "requirements[1].deadline.bound", "1.5"))
	bundle = loadKinds(t)
	machine(&bundle).Transitions[1].Requirements = []string{"REQ-FW-003"}
	r := requirement(t, &bundle, "REQ-FW-002")
	r.AppliesTo = append(r.AppliesTo, "SM-FW-AUDIO")
	requireError(t, bundle, failure("quint.response_missing", "requirements[1]", "REQ-FW-002"))
}

// A liveness requirement becomes a temporal property under weak fairness of
// step, from its trigger to its response, outside the invariants that run
// mode checks.
//
// TRLC-LINKS: REQ-EMG-287
func TestLivenessIsATemporalPropertyUnderWeakFairness(t *testing.T) {
	file := kindsModule(t)
	requireContains(t, file.Text, `  temporal live_req_fw_003 = weakFair(step, (state, v_blocks, v_cycles, dl_req_fw_002, sc_req_fw_004, sc_req_fw_005, lastTransition)) implies always(lastTransition == "TR-FW-001" implies eventually(lastTransition == "TR-FW-002"))`+"\n")
	if len(file.Temporal) != 1 || file.Temporal[0].Name != "live_req_fw_003" || file.Temporal[0].Kind != "liveness" {
		t.Fatalf("temporal %+v", file.Temporal)
	}
	for _, inv := range file.Invariants {
		if inv.Name == "live_req_fw_003" {
			t.Fatal("a temporal property must not be run as an invariant")
		}
	}
}

// Without a trigger event and an after event, a liveness obligation opens in
// the initial state; a response state counts except right after a trigger.
//
// TRLC-LINKS: REQ-EMG-287
func TestLivenessFromTheStartAndToAResponseState(t *testing.T) {
	bundle := loadKinds(t)
	r := requirement(t, &bundle, "REQ-FW-003")
	r.AppliesTo = []string{"FU-FW-AUDIO", "STATE-FW-VERIFIED"}
	requireContains(t, generateBundle(t, bundle).Files[0].Text, "implies eventually((state == StateFwVerified or lastTransition == \"TR-FW-002\"))\n")
	r.AppliesTo = []string{"FU-FW-AUDIO", "EVT-FW-BLOCK-ARRIVED", "STATE-FW-PROCESSING"}
	requireContains(t, generateBundle(t, bundle).Files[0].Text,
		"always(lastTransition == \"TR-FW-001\" implies eventually(((state == StateFwProcessing and not(lastTransition == \"TR-FW-001\")) or lastTransition == \"TR-FW-002\")))\n")
}

// forEach quantifies the invariant and the checks of a requirement over its
// catalog set; a forEach that is no catalog entry is an error.
//
// TRLC-LINKS: REQ-EMG-288
func TestForEachQuantifiesOverTheCatalogSet(t *testing.T) {
	requireContains(t, kindsModule(t).Text,
		"  pure val each_term_fw_memory_block = Set(\"TERM-FW-MEMORY-BLOCK\")\n",
		"  val inv_fw_001 = each_term_fw_memory_block.forall(elem => (v_blocks >= 0) and (v_blocks <= 3))\n")
	bundle := loadKinds(t)
	requirement(t, &bundle, "REQ-FW-002").ForEach = "TERM-FW-MEMORY-BLOCK"
	requirement(t, &bundle, "REQ-FW-003").ForEach = "TERM-FW-MEMORY-BLOCK"
	text := generateBundle(t, bundle).Files[0].Text
	requireContains(t, text, "  val deadline_req_fw_002 = each_term_fw_memory_block.forall(elem => dl_req_fw_002 <= 2)\n",
		"  temporal live_req_fw_003 = each_term_fw_memory_block.forall(elem => weakFair(step, ")
	if strings.Count(text, "pure val each_term_fw_memory_block") != 1 {
		t.Error("a set is declared once")
	}
	requirement(t, &bundle, "REQ-FW-002").ForEach = "TERM-NOPE"
	requireError(t, bundle, failure("quint.unresolved_reference", "requirements[1].forEach", "TERM-NOPE"))
}

// until and after give the requirement a scope history variable that the
// after event opens and the until event exits, and its invariant holds inside
// the scope only.
//
// TRLC-LINKS: REQ-EMG-289
func TestUntilAndAfterAddAScopeHistory(t *testing.T) {
	file := kindsModule(t)
	requireContains(t, file.Text,
		"  var sc_req_fw_004: bool\n", "  var sc_req_fw_005: bool\n", "    sc_req_fw_004' = false,\n    sc_req_fw_005' = true,\n    lastTransition' = \"init\",\n",
		"    sc_req_fw_004' = true,\n    sc_req_fw_005' = sc_req_fw_005,\n    lastTransition' = \"TR-FW-003\",\n",
		"    sc_req_fw_004' = false,\n    sc_req_fw_005' = false,\n    lastTransition' = \"TR-FW-004\",\n",
		"  val inv_fw_002 = sc_req_fw_004 implies (state == StateFwUpdating)\n")
	result := generateBundle(t, loadKinds(t))
	if got := checkOf(t, result, "REQ-FW-005"); got.Kind != "reaction" || !strings.Contains(got.Note, "scope history in sc_req_fw_005") {
		t.Fatalf("report %+v", got)
	}
}

// A scope that would never open, and one invariant that protects
// requirements with different scopes, are errors.
//
// TRLC-LINKS: REQ-EMG-289
func TestScopeThatCannotOpenOrConflictsIsAnError(t *testing.T) {
	bundle := loadKinds(t)
	requirement(t, &bundle, "REQ-FW-004").After = "EVT-FW-BLOCK-NEVER"
	requireError(t, bundle, failure("quint.scope_event_missing", "requirements[3].after", "EVT-FW-BLOCK-NEVER"))
	bundle = loadKinds(t)
	machine(&bundle).Invariants[1].Requirements = []string{"REQ-FW-004", "REQ-FW-005"}
	requireError(t, bundle, failure("quint.scope_conflict", "authoredArchitecture.machines[0].invariants[1].requirements", "different scopes"))
}

// A relational requirement generates no Quint, and the report says so with
// its evidence; an invariant that lists it is no evidence for it.
//
// TRLC-LINKS: REQ-EMG-290
func TestRelationalHasNoQuintAndIsReported(t *testing.T) {
	bundle := loadKinds(t)
	result := generateBundle(t, bundle)
	requireRelationalEntry(t, checkOf(t, result, "REQ-FW-006"))
	if strings.Contains(result.Files[0].Text, "req_fw_006") {
		t.Fatal("a relational requirement generated Quint")
	}
	machine(&bundle).Invariants[0].Requirements = []string{"REQ-FW-006"}
	result = generateBundle(t, bundle)
	if reqs := result.Files[0].Invariants[0].Requirements; len(reqs) != 0 {
		t.Fatalf("the invariant is evidence for a relational requirement: %v", reqs)
	}
	if !strings.Contains(diagnosticMessages(result), "quint.relational_not_modeled") {
		t.Fatalf("no warning:\n%s", diagnosticMessages(result))
	}
}

// requireRelationalEntry checks the report entry of the relational
// requirement of the kinds fixture.
func requireRelationalEntry(t *testing.T, got RequirementCheck) {
	t.Helper()
	want := RequirementCheck{Requirement: "REQ-FW-006", Kind: "relational",
		Note: "relational: no Quint output, a relation between two runs is not a property of one machine; verified by test, translation-validation"}
	if got.Requirement != want.Requirement || got.Kind != want.Kind || got.Note != want.Note {
		t.Fatalf("report %+v", got)
	}
	if got.Machine != "" || len(got.Checks) != 0 {
		t.Fatalf("a relational requirement is in a machine: %+v", got)
	}
}

// An unknown kind is an error, and a kind field on a requirement linked to no
// machine is reported as generating nothing.
//
// TRLC-LINKS: REQ-EMG-285
func TestUnknownKindAndUnlinkedRequirement(t *testing.T) {
	bundle := loadKinds(t)
	requirement(t, &bundle, "REQ-FW-006").Kind = "eventual"
	requireError(t, bundle, failure("quint.invalid_requirement", "requirements[5].kind", `"eventual"`))
	bundle = loadKinds(t)
	r := requirement(t, &bundle, "REQ-FW-006")
	r.Kind, r.Until = "", "EVT-FW-IMAGE-VERIFIED"
	if got := checkOf(t, generateBundle(t, bundle), "REQ-FW-006"); got.Machine != "" || !strings.Contains(got.Note, "linked to no machine") {
		t.Fatalf("report %+v", got)
	}
}
