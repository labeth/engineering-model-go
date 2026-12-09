// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// enterpriseExample is the fictional enterprise architecture library of the
// acme enterprise example, a module of kind library with the enterprise,
// governance and process documents.
var enterpriseExample = filepath.Join("..", "..", "examples", "acme-enterprise", "repos", "library")

// copyEnterpriseExample copies the library module into a temporary
// directory, applies the edits (file, old, new) and returns its manifest.
func copyEnterpriseExample(t *testing.T, edits ...[3]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(enterpriseExample)); err != nil {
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

// enterpriseRecordKinds are records of the library and their kinds, the
// parts with a local ID included.
var enterpriseRecordKinds = map[string]string{
	"BCM-ACME-OPERATIONS": "capability_map", "BCAP-ACME-RELEASE-MANAGEMENT": "business_capability",
	"VS-ACME-DELIVER-CHANGE": "value_stream", "VS-ACME-DELIVER-CHANGE/RELEASE": "value_stage",
	"DD-ACME-PRODUCT-DATA": "data_domain", "ORG-ACME-ENGINEERING": "org_unit", "APP-ACME-CI": "application",
	"OBL-ACME-QUALITY-CERTIFICATION": "obligation", "PRIN-ACME-TRACEABLE-CHANGE": "principle",
	"POL-ACME-CHANGE": "policy", "POL-ACME-CHANGE/1": "policy_clause", "GR-ACME-REVIEWED-CHANGE": "guardrail",
	"DRL-ACME-TEAM": "decision_level",
}

// A module of kind library loads with the catalog, decisions, enterprise,
// governance and process documents and no system document; every record is
// indexed under its kind and document, a stage and a policy clause as a
// record of its own (PARENT/ID), and a record keeps its source reference.
// Mutation: dropping collectEnterprise from NewStrategyIndex fails this test.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
func TestLoadEnterpriseLibrary(t *testing.T) {
	b, err := LoadBundle(copyEnterpriseExample(t))
	if err != nil {
		t.Fatal(err)
	}
	if b.Sources.Has("requirements") || !b.Sources.Has("enterprise") || !b.Sources.Has("governance") || !HasRecordDocuments(b) {
		t.Fatalf("sources: requirements %v enterprise %v governance %v", b.Sources.Has("requirements"), b.Sources.Has("enterprise"), b.Sources.Has("governance"))
	}
	index := NewStrategyIndex(b)
	for id, kind := range enterpriseRecordKinds {
		if r, ok := index.Record(id); !ok || r.Kind != kind {
			t.Errorf("record %s = %+v, want kind %s", id, r, kind)
		}
	}
	if r, _ := index.Record("VS-ACME-DELIVER-CHANGE/RELEASE"); r.Parent != "VS-ACME-DELIVER-CHANGE" || r.Document != "enterprise" {
		t.Errorf("stage record = %+v", r)
	}
	if r, _ := index.Record("BCAP-ACME-SOFTWARE-DELIVERY"); r.ExtRef != "acme-ea:capability:product-development/software-delivery" {
		t.Errorf("extRef = %q", r.ExtRef)
	}
	if HasStrategyDocuments(b) {
		t.Error("the library counts as holding a strategy document")
	}
}

// enterpriseRefWants are the references of the library: path to target and
// the prefixes the field takes.
var enterpriseRefWants = map[string]string{
	"businessCapabilities[2].parent":            "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"businessCapabilities[0].owner":             "ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].stages[1].enabledBy[0]":    "BCAP-ACME-RELEASE-MANAGEMENT BCAP-",
	"obligations[0].bindings[0].stage":          "VS-ACME-DELIVER-CHANGE/RELEASE VS-",
	"obligations[0].catalog":                    "STD-ACME-ENGINEERING STD-",
	"guardrails[0].implements[0]":               "POL-ACME-CHANGE/1 POL-",
	"decisions[1].authority.level":              "DRL-ACME-DOMAIN DRL-",
	"process.standards[0].owner":                "ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"applications[0].supports[0].capability":    "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"obligations[0].dataEffects[0].dataDomain":  "DD-ACME-PRODUCT-DATA DD-",
	"decisionLevels[1].roles[0]":                "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"orgUnits[1].parent":                        "ORG-ACME ORG-",
	"businessCapabilities[1].collaborators[0]":  "ORG-ACME-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"decisions[2].authority.decider":            "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"obligations[0].inheritedBy[0].valueStream": "VS-ACME-DELIVER-CHANGE VS-",
	"policies[0].principles[0]":                 "PRIN-ACME-TRACEABLE-CHANGE PRIN-",
	"guardrails[0].standards[0]":                "STD-ACME-ENGINEERING STD-",
	"applications[0].usedBy[0]":                 "ORG-ACME-ENGINEERING ORG-",
	"businessCapabilities[1].map":               "BCM-ACME-OPERATIONS BCM-",
	"obligations[0].bindings[0].capability":     "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"capabilityMaps[0].owner":                   "ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].stages[0].enabledBy[0]":    "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"guardrails[0].owner":                       "ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"applications[0].owner":                     "ORG-ACME-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"obligations[0].owner":                      "ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].owner":                     "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"dataDomains[0].owner":                      "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"principles[0].owner":                       "ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"policies[0].owner":                         "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"businessCapabilities[1].parent":            "BCAP-ACME-PRODUCT-DEVELOPMENT BCAP-",
	"decisionLevels[0].roles[0]":                "ROLE-ACME-TEAM-LEAD ROLE-,ORG-,TEAM-,ACT-,STK-",
	"decisions[1].authority.decider":            "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"decisions[2].authority.level":              "DRL-ACME-DOMAIN DRL-",
	"businessCapabilities[2].map":               "BCM-ACME-OPERATIONS BCM-",
	"businessCapabilities[0].map":               "BCM-ACME-OPERATIONS BCM-",
	"businessCapabilities[1].owner":             "ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
}

// The references of the enterprise and governance records and of the fields
// of other documents that name one carry the prefixes their field takes:
// owners name a role, org unit, team, actor or stakeholder, a stage
// reference names a value stream, a decision authority a decision level.
// Mutation: dropping collectRecordFields from NewStrategyIndex fails this test.
// TRLC-LINKS: REQ-EMG-302
func TestEnterpriseIndexReferences(t *testing.T) {
	b, err := LoadBundle(copyEnterpriseExample(t))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range NewStrategyIndex(b).Refs {
		got[r.Path] = r.Target + " " + strings.Join(r.Want, ",")
	}
	for path, w := range enterpriseRefWants {
		if got[path] != w {
			t.Errorf("ref %s = %q, want %q", path, got[path], w)
		}
	}
	if len(got) != len(enterpriseRefWants) {
		t.Errorf("%d references, want %d: %v", len(got), len(enterpriseRefWants), got)
	}
}

// The schemas of the enterprise and governance documents are closed: a
// record without infoClass, a capability without map or a level out of
// range, an unknown operating model or obligation class, a stage ID that is
// no part ID, a value stream without stages, a standard of an unknown
// origin and a decision authority with an unknown field fail the load; a
// library needs no system document but a library module without decisions
// does not load.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
func TestEnterpriseSchemaRejects(t *testing.T) {
	cases := []struct {
		name string
		edit [3]string
		want string
	}{
		{"a record has infoClass", [3]string{"model/enterprise.yml", "- id: ORG-ACME\n  infoClass: {level: internal}\n", "- id: ORG-ACME\n"}, "infoClass"},
		{"a capability names its map", [3]string{"model/enterprise.yml", "  map: BCM-ACME-OPERATIONS\n  level: 1\n", "  level: 1\n"}, "map"},
		{"a capability level is 1 to 6", [3]string{"model/enterprise.yml", "  level: 3\n", "  level: 7\n"}, "level"},
		{"an operating model is known", [3]string{"model/enterprise.yml", "operatingModel: federated", "operatingModel: outsourced"}, "operatingModel"},
		{"a stage ID is a part ID", [3]string{"model/enterprise.yml", "  - id: PLAN\n", "  - id: plan/stage\n"}, "id"},
		{"a value stream has stages", [3]string{"model/enterprise.yml", "  status: approved\n  stages:\n", "  status: approved\n  stages: []\n  oldStages:\n"}, "stages"},
		{"an obligation class is known", [3]string{"model/governance.yml", "class: certification", "class: custom"}, "class"},
		{"a guardrail id is GR-", [3]string{"model/governance.yml", "- id: GR-ACME-REVIEWED-CHANGE", "- id: POL-ACME-REVIEWED-CHANGE"}, "id"},
		{"a standard origin is known", [3]string{"model/process.yml", "origin: organisation", "origin: vendor"}, "origin"},
		{"a decision authority is closed", [3]string{"model/decisions.yml", "    level: DRL-ACME-DOMAIN\n", "    level: DRL-ACME-DOMAIN\n    tier: 2\n"}, "tier"},
		{"a library has decisions", [3]string{"engmod.yml", "  decisions: [model/decisions.yml]\n", ""}, "decisions"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(copyEnterpriseExample(t, tc.edit))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want one naming %q", err, tc.want)
			}
		})
	}
}

// DocumentRequired of kind library is catalog and decisions; no kind
// requires the enterprise or governance document.
// Mutation: dropping the ModuleKindLibrary case of DocumentRequired fails this test.
// TRLC-LINKS: REQ-EMG-303
func TestDocumentRequiredByLibraryKind(t *testing.T) {
	for _, kind := range DocumentKinds {
		want := kind == "catalog" || kind == "decisions"
		if got := DocumentRequired(ModuleKindLibrary, kind); got != want {
			t.Errorf("DocumentRequired(library, %s) = %v, want %v", kind, got, want)
		}
		for _, moduleKind := range []string{"system", ModuleKindProcess, ModuleKindStrategy} {
			if DocumentRequired(moduleKind, kind) && containsString(EnterpriseDocumentKinds, kind) {
				t.Errorf("a %s module requires the %s document", moduleKind, kind)
			}
		}
	}
}

// The entity index lists the enterprise and governance records under their
// kinds; the stages of a value stream and the clauses of a policy, whose IDs
// are local to their record, are fields and no entities.
// Mutation: dropping "stages" from fieldLists fails this test.
// TRLC-LINKS: REQ-EMG-307
func TestEntityIndexEnterpriseRecords(t *testing.T) {
	b, err := LoadBundle(copyEnterpriseExample(t))
	if err != nil {
		t.Fatal(err)
	}
	index, err := BuildEntityIndex(b)
	if err != nil {
		t.Fatal(err)
	}
	for id, kind := range map[string]string{"BCAP-ACME-RELEASE-MANAGEMENT": "business_capability", "POL-ACME-CHANGE": "policy",
		"GR-ACME-REVIEWED-CHANGE": "guardrail", "APP-ACME-CI": "application", "DRL-ACME-TEAM": "decision_level"} {
		if e, ok := index.Find(id); !ok || e.Kind != kind {
			t.Errorf("entity %s = %+v, want kind %s", id, e, kind)
		}
	}
	for _, id := range []string{"PLAN", "RELEASE", "1", "2"} {
		if _, ok := index.Find(id); ok {
			t.Errorf("the local part %s is an entity", id)
		}
	}
}

// The enterprise and governance prefixes belong to their documents and
// clash with no prefix the engine uses elsewhere, and a source reference
// formats as system:kind:ref.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-307
func TestEnterprisePrefixesAndExtRef(t *testing.T) {
	for id, document := range map[string]string{"BCM-X": "enterprise", "BCAP-X": "enterprise", "VS-X": "enterprise", "DD-X": "enterprise",
		"ORG-X": "enterprise", "APP-X": "enterprise", "OBL-X": "governance", "PRIN-X": "governance", "POL-X": "governance",
		"GR-X": "governance", "DRL-X": "governance"} {
		if r, _ := PrefixRuleOf(id); !allowedOnlyIn(r, document) {
			t.Errorf("%s: rule %+v must allow %q only", id, r, document)
		}
	}
	if r, ok := PrefixRuleOf("CAP-X"); ok {
		t.Errorf("CAP- of the system contract is in the registry: %+v", r)
	}
	if got := (&ExtRef{System: "ea", Kind: "capability", Ref: "a/b"}).Key(); got != "ea:capability:a/b" {
		t.Errorf("ExtRef.Key = %q", got)
	}
	if got := (*ExtRef)(nil).Key(); got != "" {
		t.Errorf("nil ExtRef.Key = %q", got)
	}
	if record, part := SplitPart("lib::VS-X/STAGE"); record != "lib::VS-X" || part != "STAGE" {
		t.Errorf("SplitPart = %q %q", record, part)
	}
}
