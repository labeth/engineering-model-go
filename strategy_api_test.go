// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"fmt"
	"path/filepath"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// companyStrategy is the strategy module of the atlas industries example.
var companyStrategy = filepath.Join("examples", "atlas-industries", "repos", "company-strategy", "engmod.yml")

// An external caller reads a goal of the strategy documents through the root
// aliases and checks its statement with VerbFirst.
// TRLC-LINKS: REQ-EMG-300
func ExampleLoadBundle_strategy() {
	bundle, err := engmodel.LoadBundle(companyStrategy)
	if err != nil {
		fmt.Println(err)
		return
	}
	var goal engmodel.Goal = bundle.Strategy.Goals[0]
	var measure engmodel.Target = goal.MeasuredBy[0]
	fmt.Println(goal.ID, goal.InfoClass.Level, measure.Measure)
	fmt.Println("verb first:", engmodel.VerbFirst(goal.Statement))
	fmt.Println("verb first:", engmodel.VerbFirst("The field updates are trusted."))
	// Output:
	// GOAL-ATLAS-TRUSTED-EDGE internal MEAS-ATLAS-SIGNED-SHARE
	// verb first: true
	// verb first: false
}

// The strategy index, the prefix registry and the remedies are reachable
// through the root facade alone.
// TRLC-LINKS: REQ-EMG-300
func TestStrategyAPIIndexesRecordsAndNamesPrefixes(t *testing.T) {
	bundle, err := engmodel.LoadBundle(companyStrategy)
	if err != nil {
		t.Fatalf("LoadBundle: %v", err)
	}
	if !engmodel.HasStrategyDocuments(bundle) {
		t.Fatal("HasStrategyDocuments is false for the strategy module")
	}
	assertGoalIndexed(t, engmodel.NewStrategyIndex(bundle))
	assertPrefixRegistry(t)
	if engmodel.StrategyRemedy("strategy.reference_unknown") == "" || engmodel.StrategyRemedy("model.unknown_code") != "" {
		t.Error("StrategyRemedy gives no remedy for strategy.reference_unknown or one for another code")
	}
	assertImportsJudged(t, bundle)
}

// assertImportsJudged checks the composed pass: a dependency that defines no
// ID the module names gives strategy.reference_unknown, one that publishes
// none gives strategy.reference_unpublished.
func assertImportsJudged(t *testing.T, bundle engmodel.Bundle) {
	t.Helper()
	none := func(string) bool { return false }
	all := func(string) bool { return true }
	imports := map[string]engmodel.StrategyImport{
		"orion": {Known: none},
		"aegis": {Known: all, Visible: none},
	}
	codes := map[string]bool{}
	for _, d := range engmodel.StrategyImportDiagnostics(bundle, imports) {
		codes[d.Code] = true
	}
	if !codes["strategy.reference_unknown"] || !codes["strategy.reference_unpublished"] {
		t.Errorf("StrategyImportDiagnostics reported %v, want strategy.reference_unknown and strategy.reference_unpublished", codes)
	}
}

// assertGoalIndexed checks that the index lists the goal of the example with
// its kind, document and statement.
func assertGoalIndexed(t *testing.T, index engmodel.StrategyIndex) {
	t.Helper()
	var record engmodel.StrategyRecord
	record, ok := index.Record("GOAL-ATLAS-TRUSTED-EDGE")
	if !ok {
		t.Fatal("the index has no GOAL-ATLAS-TRUSTED-EDGE")
	}
	if record.Kind != "goal" || record.Document != "strategy" || record.Statement == "" {
		t.Errorf("GOAL-ATLAS-TRUSTED-EDGE is indexed as %+v", record)
	}
	var refs []engmodel.StrategyRef = index.Refs
	if len(refs) == 0 {
		t.Error("the index has no references")
	}
}

// assertPrefixRegistry checks the registry entry of a goal and of a reserved
// prefix, and that an ID of another document has none.
func assertPrefixRegistry(t *testing.T) {
	t.Helper()
	if len(engmodel.StrategyPrefixes()) == 0 {
		t.Fatal("StrategyPrefixes is empty")
	}
	assertGoalPrefix(t)
	if technology, _ := engmodel.PrefixRuleOf("TEC-X"); !technology.Reserved {
		t.Errorf("PrefixRuleOf(TEC-X) = %+v, want a reserved entry", technology)
	}
	if policy, _ := engmodel.PrefixRuleOf("POL-X"); policy.Reserved || !policy.AllowedIn("governance") {
		t.Errorf("PrefixRuleOf(POL-X) = %+v, want the governance policy", policy)
	}
	if _, ok := engmodel.PrefixRuleOf("REQ-X"); ok {
		t.Error("PrefixRuleOf(REQ-X) found a strategy entry")
	}
}

// assertGoalPrefix checks that GOAL- is the prefix of a goal, allowed in the
// strategy document only.
func assertGoalPrefix(t *testing.T) {
	t.Helper()
	var goal engmodel.PrefixRule
	goal, ok := engmodel.PrefixRuleOf("GOAL-X")
	if !ok || goal.Kind != "goal" {
		t.Errorf("PrefixRuleOf(GOAL-X) = %+v, %v, want the goal entry", goal, ok)
	}
	if !goal.AllowedIn("strategy") || goal.AllowedIn("requirements") {
		t.Errorf("the goal entry %+v is not allowed in strategy only", goal)
	}
}
