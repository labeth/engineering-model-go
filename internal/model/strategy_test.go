// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// strategyExample is the fictional company strategy module of the atlas
// industries example, a module of kind strategy with every strategy
// document.
var strategyExample = filepath.Join("..", "..", "examples", "atlas-industries", "repos", "company-strategy")

// copyStrategyExample copies the strategy module into a temporary directory,
// applies the edits (file, old, new) and returns its manifest.
func copyStrategyExample(t *testing.T, edits ...[3]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(strategyExample)); err != nil {
		t.Fatal(err)
	}
	for _, e := range edits {
		path := filepath.Join(dir, e[0])
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), e[1]) {
			t.Fatalf("%s does not contain %q", e[0], e[1])
		}
		writeTestFile(t, path, strings.Replace(string(data), e[1], e[2], 1))
	}
	return filepath.Join(dir, "engmod.yml")
}

// strategyRecordKinds are records of the example and their kinds.
var strategyRecordKinds = map[string]string{
	"STK-ATLAS-OPERATOR": "stakeholder", "SN-ATLAS-REMOTE-UPDATE": "need", "GAP-ATLAS-UPDATE-AUDIT": "gap",
	"SRC-ATLAS-CUSTOMER-PANEL": "source", "EVD-ATLAS-PANEL-NOTES": "evidence", "SIG-ATLAS-SIGNED-UPDATES": "signal",
	"TRD-ATLAS-REMOTE-OPERATIONS": "trend", "SCN-ATLAS-REGULATED-UPDATES": "scenario", "VIS-ATLAS": "vision",
	"MSN-ATLAS": "mission", "DIAG-ATLAS-SITE-VISITS": "diagnosis", "GPOL-ATLAS-ONE-UPDATE-PATH": "guiding_policy",
	"CH-ATLAS-SIGNED-UPDATES": "strategic_choice", "OPT-ATLAS-NEW-LINE": "option", "ASMT-ATLAS-RADIO-BANDWIDTH": "assessment",
	"STRAT-ATLAS-2027": "strategy", "GOAL-ATLAS-TRUSTED-EDGE": "goal", "OBJ-ATLAS-FIELD-UPDATES": "objective",
	"KR-ATLAS-SITE-VISITS": "key_result", "MEAS-ATLAS-SITE-VISITS": "measure", "GROW": "bucket",
	"INI-ATLAS-EDGE-TRUST": "initiative", "BET-ATLAS-SENSOR-OTA": "bet", "MS-ATLAS-PILOT": "milestone",
	"WP-ATLAS-SENSOR-SIGNING": "work_package", "HO-ATLAS-SENSOR-SIGNING": "handoff", "TEAM-ATLAS-AEGIS": "team",
	"SKILL-ATLAS-FIRMWARE": "skill", "PI-ATLAS-2027-H1": "planning_interval", "CAPP-ATLAS-AEGIS-2027-H1": "capacity_plan",
	"LNK-ATLAS-001": "trace_link",
}

// A module of kind strategy loads with the catalog, decisions and the seven
// strategy documents and no system document; every record is indexed.
// TRLC-LINKS: REQ-EMG-293
func TestLoadStrategyModule(t *testing.T) {
	b, err := LoadBundle(copyStrategyExample(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := strategySourcesLoaded(b); got != "needs,intelligence,strategy,measures,roadmap,capacity,traceLinks" || b.Sources.Has("requirements") {
		t.Fatalf("loaded documents %s (requirements %v)", got, b.Sources.Has("requirements"))
	}
	if wrong := wrongRecordKinds(NewStrategyIndex(b)); wrong != "" {
		t.Errorf("records of the wrong kind: %s", wrong)
	}
	if aliases := strings.Join(StrategyDependencyAliases(b), ","); aliases != "aegis,orion,portfolio" {
		t.Errorf("StrategyDependencyAliases = %s", aliases)
	}
}

// wrongRecordKinds lists the records of strategyRecordKinds the index lacks
// or holds under another kind.
func wrongRecordKinds(index StrategyIndex) string {
	var wrong []string
	for id, kind := range strategyRecordKinds {
		if r, ok := index.Record(id); !ok || r.Kind != kind {
			wrong = append(wrong, id+"="+r.Kind)
		}
	}
	return strings.Join(wrong, ", ")
}

// strategySourcesLoaded lists the strategy documents the bundle has.
func strategySourcesLoaded(b Bundle) string {
	var have []string
	for _, kind := range StrategyDocumentKinds {
		if b.Sources.Has(kind) && HasStrategyDocuments(b) {
			have = append(have, kind)
		}
	}
	return strings.Join(have, ",")
}

// The CUE schema of every strategy document refuses what it does not
// define: each case breaks one document and the error names the field.
// Mutation: making infoClass optional in #RecordCore fails the needs case.
// TRLC-LINKS: REQ-EMG-293
func TestStrategySchemaRejects(t *testing.T) {
	cases := []struct {
		name string
		edit [3]string
		want string
	}{
		{"needs: infoClass is required", [3]string{"model/needs.yml", "  needs: [SN-ATLAS-REMOTE-UPDATE]\n  infoClass: {level: internal}\n", "  needs: [SN-ATLAS-REMOTE-UPDATE]\n"}, "infoClass"},
		{"needs: a need says what was said", [3]string{"model/needs.yml", "- id: SN-ATLAS-REMOTE-UPDATE\n  said: ", "- id: SN-ATLAS-REMOTE-UPDATE\n  quote: "}, "quote"},
		{"intelligence: an evidence hash is hex", [3]string{"model/intelligence.yml", "  when: 2026-10-14\n", "  when: 2026-10-14\n  sha256: nothex\n"}, "sha256"},
		{"intelligence: a signal origin kind is known", [3]string{"model/intelligence.yml", "  when: 2026-11\n", "  when: 2026-11\n  origin: {kind: rumour}\n"}, "origin"},
		{"strategy: a goal id is GOAL-", [3]string{"model/strategy.yml", "- id: GOAL-ATLAS-TRUSTED-EDGE", "- id: OBJ-ATLAS-TRUSTED-EDGE"}, "id"},
		{"strategy: uncertainty is 1 to 4", [3]string{"model/strategy.yml", "  uncertainty: 2", "  uncertainty: 5"}, "uncertainty"},
		{"strategy: a drive strength is 1 to 3", [3]string{"model/strategy.yml", "{to: MSN-ATLAS, strength: 3}", "{to: MSN-ATLAS, strength: 4}"}, "strength"},
		{"measures: a direction is up or down", [3]string{"model/measures.yml", "  direction: down", "  direction: sideways"}, "direction"},
		{"roadmap: a bet has kill criteria", [3]string{"model/roadmap.yml", "  killCriteria: Stop if the site visits do not drop after two quarters.\n", ""}, "killCriteria"},
		{"roadmap: a column is Now, Next or Later", [3]string{"model/roadmap.yml", "  column: Next", "  column: Someday"}, "column"},
		{"roadmap: a bucket share is a percent", [3]string{"model/roadmap.yml", "targetPct: 60", "targetPct: 160"}, "targetPct"},
		{"capacity: hours are keyed by skill", [3]string{"model/capacity.yml", "hours: {SKILL-ATLAS-FIRMWARE: 600}", "hours: {firmware: 600}"}, "hours"},
		{"traceLinks: a link type is known", [3]string{"model/trace-links.yml", "  type: delivers", "  type: causes"}, "type"},
		{"traceLinks: a review date is a date", [3]string{"model/trace-links.yml", "  reviewedOn: 2026-12-08", "  reviewedOn: yesterday"}, "reviewedOn"},
		{"manifest: a strategy module needs the strategy document", [3]string{"engmod.yml", "  strategy: [model/strategy.yml]\n", ""}, "strategy"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(copyStrategyExample(t, tc.edit))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want one naming %q", err, tc.want)
			}
		})
	}
}

// A module of kind system may hold strategy documents and still needs its
// six system documents.
// TRLC-LINKS: REQ-EMG-293
func TestStrategyDocumentsInSystemModule(t *testing.T) {
	_, err := LoadBundle(copyStrategyExample(t, [3]string{"engmod.yml", "  kind: strategy", "  kind: system"}))
	if err == nil || !strings.Contains(err.Error(), "requirements") {
		t.Fatalf("a system module without its system documents loaded: %v", err)
	}
}

// DocumentRequired of kind strategy is catalog, decisions and strategy.
// TRLC-LINKS: REQ-EMG-293
func TestDocumentRequiredByStrategyKind(t *testing.T) {
	for _, kind := range DocumentKinds {
		want := kind == "catalog" || kind == "decisions" || kind == "strategy"
		if got := DocumentRequired(ModuleKindStrategy, kind); got != want {
			t.Errorf("DocumentRequired(strategy, %s) = %v, want %v", kind, got, want)
		}
		if DocumentRequired("system", kind) && containsString(StrategyDocumentKinds, kind) {
			t.Errorf("a system module requires the strategy document %s", kind)
		}
	}
}

// The prefix registry gives every record prefix one kind and its documents,
// reserves the planned prefixes and keeps the prefixes of other documents
// free (PH- of the process phases, ROLE-, ASM-).
// Mutation: registering PH- for capability phases fails this test.
// TRLC-LINKS: REQ-EMG-296
func TestStrategyPrefixRegistry(t *testing.T) {
	seen := registryPrefixes(t)
	if taken := takenPrefixes(seen, "PH-", "ROLE-", "ASM-", "REQ-", "CAP-"); taken != "" {
		t.Errorf("the registry takes %s, which another document uses", taken)
	}
	for id, document := range map[string]string{"GOAL-X": "strategy", "SN-X": "needs", "LNK-X": "reqLinks", "WP-X": "roadmap", "TEC-X": "", "POL-X": "governance", "BCAP-X": "enterprise"} {
		if r, _ := PrefixRuleOf(id); !allowedOnlyIn(r, document) {
			t.Errorf("%s: rule %+v must allow %q only", id, r, document)
		}
	}
}

// takenPrefixes lists the prefixes of free that the registry holds.
func takenPrefixes(seen map[string]bool, free ...string) string {
	var taken []string
	for _, p := range free {
		if seen[p] {
			taken = append(taken, p)
		}
	}
	return strings.Join(taken, ", ")
}

// allowedOnlyIn reports whether a rule allows its prefix in the document
// and not in requirements; a reserved rule allows it nowhere (document "").
func allowedOnlyIn(r PrefixRule, document string) bool {
	if document == "" {
		return r.Reserved && !r.AllowedIn("strategy")
	}
	return r.AllowedIn(document) && !r.AllowedIn("requirements")
}

// registryPrefixes checks every registry entry and returns the prefixes.
func registryPrefixes(t *testing.T) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	for _, r := range StrategyPrefixes() {
		if problem := prefixRuleProblem(r, seen); problem != "" {
			t.Errorf("registry entry %+v: %s", r, problem)
		}
		seen[r.Prefix] = true
	}
	return seen
}

// prefixRuleProblem says what is wrong with a registry entry, or "".
func prefixRuleProblem(r PrefixRule, seen map[string]bool) string {
	switch {
	case seen[r.Prefix]:
		return "a second entry for the prefix"
	case !strings.HasSuffix(r.Prefix, "-") || r.Kind == "":
		return "the prefix ends in - and names a kind"
	case r.Reserved == (len(r.Documents) > 0):
		return "documents unless reserved"
	}
	return ""
}

// The strategy index records each reference with the prefixes its field
// takes, and a duplicate ID as a duplicate.
// TRLC-LINKS: REQ-EMG-294
func TestStrategyIndexReferences(t *testing.T) {
	var b Bundle
	b.Strategy.Goals = []Goal{{RecordCore: RecordCore{ID: "GOAL-A", Horizon: "H1"}, Drives: []Drive{{To: "VIS-A"}}}}
	b.Strategy.Objectives = []Objective{{RecordCore: RecordCore{ID: "GOAL-A"}, Targets: []CapabilityTarget{{Capability: "dep::CAP-X"}}, MotivatedBy: []string{"SN-A"}}}
	index := NewStrategyIndex(b)
	got := map[string]string{}
	for _, r := range index.Refs {
		got[r.Path] = r.Target + " " + strings.Join(r.Want, ",")
	}
	want := map[string]string{
		"goals[0].horizon":                    "H1 @bucket",
		"goals[0].drives[0].to":               "VIS-A VIS-,MSN-,GOAL-,OBJ-",
		"objectives[0].targets[0].capability": "dep::CAP-X CAP-,BCAP-",
		"objectives[0].motivatedBy[0]":        "SN-A SN-,GAP-,TRD-,EVD-,SIG-,SCN-,DIAG-,OBL-",
	}
	for path, w := range want {
		if got[path] != w {
			t.Errorf("ref %s = %q, want %q", path, got[path], w)
		}
	}
	if len(index.Duplicates) != 1 || index.Duplicates[0].Path != "objectives[0]" {
		t.Errorf("duplicates = %+v, want the objective", index.Duplicates)
	}
}

// The entity index holds every strategy record under its own kind (a needs
// stakeholder is no NAF stakeholder), keeps acceptance criteria as fields
// and makes a trace link an edge of its type, also to a dependency.
// TRLC-LINKS: REQ-EMG-299
func TestEntityIndexStrategyRecords(t *testing.T) {
	index := strategyEntityIndex(t)
	for id, kind := range map[string]string{"STK-ATLAS-OPERATOR": "stakeholder", "GPOL-ATLAS-ONE-UPDATE-PATH": "guiding_policy",
		"CH-ATLAS-SIGNED-UPDATES": "strategic_choice", "LNK-ATLAS-001": "trace_link", "WP-ATLAS-SENSOR-SIGNING": "work_package"} {
		if e, ok := index.Find(id); !ok || e.Kind != kind {
			t.Errorf("entity %s = %+v, want kind %s", id, e, kind)
		}
	}
	if _, ok := index.Find("AC-1"); ok {
		t.Error("an acceptance criterion is an entity")
	}
	if e, _ := index.Find("CH-ATLAS-SIGNED-UPDATES"); e.Parent != "GPOL-ATLAS-ONE-UPDATE-PATH" {
		t.Errorf("choice parent = %q", e.Parent)
	}
	want := EntityReference{From: "INI-ATLAS-EDGE-TRUST", To: "portfolio::CAP-ATLAS-PORTFOLIO", Via: TraceLinkDelivers, Type: EdgeTraceLink, Description: "LNK-ATLAS-001"}
	if !hasEntityReference(index, want) {
		t.Errorf("no trace link edge %+v", want)
	}
}

// strategyEntityIndex is the entity index of the example.
func strategyEntityIndex(t *testing.T) EntityIndex {
	t.Helper()
	b, err := LoadBundle(copyStrategyExample(t))
	if err != nil {
		t.Fatal(err)
	}
	index, err := BuildEntityIndex(b)
	if err != nil {
		t.Fatal(err)
	}
	return index
}

// hasEntityReference reports whether the index holds the reference.
func hasEntityReference(index EntityIndex, want EntityReference) bool {
	for _, r := range index.References {
		if r == want {
			return true
		}
	}
	return false
}
