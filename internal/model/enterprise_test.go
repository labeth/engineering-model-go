// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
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
	"VS-ACME-DELIVER-FIX/RELEASE-FIX": "value_stage",
	"DD-ACME-PRODUCT-DATA":            "data_domain", "ORG-ACME-ENGINEERING": "org_unit", "APP-ACME-CI": "application",
	"OBL-ACME-QUALITY-CERTIFICATION": "obligation", "PRIN-ACME-TRACEABLE-CHANGE": "principle",
	"POL-ACME-CHANGE": "policy", "POL-ACME-CHANGE/1": "policy_clause", "GR-ACME-REVIEWED-CHANGE": "guardrail",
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
	if got := documentsOf(b); got != "enterprise governance records" {
		t.Fatalf("documents = %q", got)
	}
	index := NewStrategyIndex(b)
	for id, kind := range enterpriseRecordKinds {
		assertRecordKind(t, index, StrategyRecord{ID: id, Kind: kind})
	}
	if r, _ := index.Record("VS-ACME-DELIVER-CHANGE/RELEASE"); r.Parent != "VS-ACME-DELIVER-CHANGE" || r.Document != "enterprise" {
		t.Errorf("stage record = %+v", r)
	}
	if r, _ := index.Record("BCAP-ACME-SOFTWARE-DELIVERY"); r.ExtRef != "acme-ea:capability:product-development/software-delivery" {
		t.Errorf("extRef = %q", r.ExtRef)
	}
}

// A stage writes its entry, exit and value as one text or a list of texts:
// PLAN of the acme library writes a list, RELEASE single texts.
// Mutation: making a stage's entry a list only, in the schema or in Go,
// fails this test.
// TRLC-LINKS: REQ-EMG-310
func TestValueStageTakesOneTextOrAList(t *testing.T) {
	b, err := LoadBundle(copyEnterpriseExample(t))
	if err != nil {
		t.Fatal(err)
	}
	stages := b.Enterprise.ValueStreams[0].Stages
	if len(stages[0].Exit) != 2 || len(stages[1].Entry) != 1 || len(stages[1].Value) != 1 {
		t.Errorf("stages = %+v, want two exit texts of PLAN and one entry and value text of RELEASE", stages)
	}
}

// documentsOf names the documents of the bundle a library should and should
// not have: requirements, enterprise, governance, records (any record
// document) and strategy (a strategy document).
func documentsOf(b Bundle) string {
	var out []string
	for _, kind := range []string{"requirements", "enterprise", "governance"} {
		if b.Sources.Has(kind) {
			out = append(out, kind)
		}
	}
	if HasRecordDocuments(b) {
		out = append(out, "records")
	}
	if HasStrategyDocuments(b) {
		out = append(out, "strategy")
	}
	return strings.Join(out, " ")
}

// assertRecordKind requires that the index holds the record with the kind.
func assertRecordKind(t *testing.T, index StrategyIndex, want StrategyRecord) {
	t.Helper()
	if r, ok := index.Record(want.ID); !ok || r.Kind != want.Kind {
		t.Errorf("record %s = %+v, want kind %s", want.ID, r, want.Kind)
	}
}

// enterpriseRefWants are the references of the library: path to target and
// the prefixes the field takes.
var enterpriseRefWants = map[string]string{
	"businessCapabilities[2].parent":            "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"businessCapabilities[0].owner":             "roles::ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].stages[1].enabledBy[0]":    "BCAP-ACME-RELEASE-MANAGEMENT BCAP-",
	"obligations[0].bindings[0].stage":          "VS-ACME-DELIVER-CHANGE/RELEASE VS-",
	"obligations[0].catalog":                    "STD-ACME-ENGINEERING STD-",
	"guardrails[0].implements[0]":               "POL-ACME-CHANGE/1 POL-",
	"decisions[1].authority.level":              "roles::DRL-ACME-DOMAIN DRL-",
	"process.standards[0].owner":                "roles::ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"applications[0].supports[0].capability":    "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"obligations[0].dataEffects[0].dataDomain":  "DD-ACME-PRODUCT-DATA DD-",
	"orgUnits[1].parent":                        "ORG-ACME ORG-",
	"businessCapabilities[1].collaborators[0]":  "ORG-ACME-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"decisions[2].authority.decider":            "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"obligations[0].inheritedBy[0].valueStream": "VS-ACME-DELIVER-CHANGE VS-",
	"policies[0].principles[0]":                 "PRIN-ACME-TRACEABLE-CHANGE PRIN-",
	"guardrails[0].standards[0]":                "STD-ACME-ENGINEERING STD-",
	"applications[0].usedBy[0]":                 "ORG-ACME-ENGINEERING ORG-",
	"businessCapabilities[1].map":               "BCM-ACME-OPERATIONS BCM-",
	"obligations[0].bindings[0].capability":     "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"capabilityMaps[0].owner":                   "roles::ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].stages[0].enabledBy[0]":    "BCAP-ACME-SOFTWARE-DELIVERY BCAP-",
	"guardrails[0].owner":                       "roles::ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"applications[0].owner":                     "ORG-ACME-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"obligations[0].owner":                      "roles::ROLE-ACME-QUALITY-MANAGER ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[0].owner":                     "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"dataDomains[0].owner":                      "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"principles[0].owner":                       "roles::ROLE-ACME-CTO ROLE-,ORG-,TEAM-,ACT-,STK-",
	"policies[0].owner":                         "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"businessCapabilities[1].parent":            "BCAP-ACME-PRODUCT-DEVELOPMENT BCAP-",
	"decisions[1].authority.decider":            "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"decisions[2].authority.level":              "roles::DRL-ACME-DOMAIN DRL-",
	"businessCapabilities[2].map":               "BCM-ACME-OPERATIONS BCM-",
	"businessCapabilities[0].map":               "BCM-ACME-OPERATIONS BCM-",
	"businessCapabilities[1].owner":             "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[1].owner":                     "roles::ROLE-ACME-HEAD-OF-ENGINEERING ROLE-,ORG-,TEAM-,ACT-,STK-",
	"valueStreams[1].specialises[0]":            "VS-ACME-DELIVER-CHANGE VS-",
	"valueStreams[1].stages[0].enabledBy[0]":    "BCAP-ACME-RELEASE-MANAGEMENT BCAP-",
	"valueStreams[1].stages[0].refines[0]":      "VS-ACME-DELIVER-CHANGE/RELEASE VS-",
	"dataDomains[0].createdBy[0]":               "BCAP-ACME-SOFTWARE-DELIVERY CAP-,BCAP-",
	"dataDomains[0].usedBy[0]":                  "BCAP-ACME-RELEASE-MANAGEMENT CAP-,BCAP-",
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
		{"a stage entry is a text", [3]string{"model/enterprise.yml", "    entry: The change is reviewed.\n", "    entry: 3\n"}, "entry"},
		{"a value stream has stages", [3]string{"model/enterprise.yml", "  status: approved\n  stages:\n", "  status: approved\n  stages: []\n  oldStages:\n"}, "stages"},
		{"an obligation class is known", [3]string{"model/governance.yml", "class: certification", "class: custom"}, "class"},
		{"a guardrail id is GR-", [3]string{"model/governance.yml", "- id: GR-ACME-REVIEWED-CHANGE", "- id: POL-ACME-REVIEWED-CHANGE"}, "id"},
		{"a standard origin is known", [3]string{"model/process.yml", "origin: organisation", "origin: vendor"}, "origin"},
		{"a decision authority is closed", [3]string{"model/decisions.yml", "    level: roles::DRL-ACME-DOMAIN\n", "    level: roles::DRL-ACME-DOMAIN\n    tier: 2\n"}, "tier"},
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
	if got := requiredDocuments(ModuleKindLibrary, DocumentKinds); got != "catalog decisions" {
		t.Errorf("a library requires %q, want catalog decisions", got)
	}
	for _, moduleKind := range []string{"system", ModuleKindProcess, ModuleKindStrategy} {
		if got := requiredDocuments(moduleKind, EnterpriseDocumentKinds); got != "" {
			t.Errorf("a %s module requires %q", moduleKind, got)
		}
	}
}

// requiredDocuments returns the kinds of the list the module kind requires.
func requiredDocuments(moduleKind string, kinds []string) string {
	var out []string
	for _, kind := range kinds {
		if DocumentRequired(moduleKind, kind) {
			out = append(out, kind)
		}
	}
	return strings.Join(out, " ")
}

// The entity index lists the enterprise and governance records under their
// kinds; the stages of a value stream and the clauses of a policy, whose IDs
// are local to their record, are fields and no entities.
// Mutation: dropping "stages" from fieldLists fails this test.
// TRLC-LINKS: REQ-EMG-307
func TestEntityIndexEnterpriseRecords(t *testing.T) {
	index := enterpriseEntities(t)
	for id, kind := range map[string]string{"BCAP-ACME-RELEASE-MANAGEMENT": "business_capability", "POL-ACME-CHANGE": "policy",
		"GR-ACME-REVIEWED-CHANGE": "guardrail", "APP-ACME-CI": "application"} {
		if e, ok := index.Find(id); !ok || e.Kind != kind {
			t.Errorf("entity %s = %+v, want kind %s", id, e, kind)
		}
	}
	if parts := entityParts(index, "PLAN", "RELEASE", "1", "2"); len(parts) != 0 {
		t.Errorf("the local parts %v are entities", parts)
	}
}

// entityParts returns the IDs that the index holds as entities.
func entityParts(index EntityIndex, ids ...string) []string {
	var out []string
	for _, id := range ids {
		if _, ok := index.Find(id); ok {
			out = append(out, id)
		}
	}
	return out
}

// enterpriseEntities is the entity index of the library.
func enterpriseEntities(t *testing.T) EntityIndex {
	t.Helper()
	b, err := LoadBundle(copyEnterpriseExample(t))
	if err != nil {
		t.Fatal(err)
	}
	index, err := BuildEntityIndex(b)
	if err != nil {
		t.Fatal(err)
	}
	return index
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
}

// A source reference formats as system:kind:ref, a nil one as "", and a
// part reference splits into its record and part.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-307
func TestExtRefKeyAndSplitPart(t *testing.T) {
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

// The strategy, process and decision fields that link to the enterprise
// records load and are references: a strategy serves one record or a list,
// an option is about records, a goal depends on capabilities and is
// realized by policies, an objective says its measure in words, a flow
// realizes a value stage and a step uses capabilities, follows guardrails
// and cites a whole standard; a decision and a process record carry an
// infoClass.
// Mutation: indexing step uses without its want prefixes fails this test.
// TRLC-LINKS: REQ-EMG-310
func TestEnterpriseLinksOfOtherDocuments(t *testing.T) {
	b, err := LoadBundle(filepath.Join("..", "..", "examples", "acme-enterprise", "repos", "delivery", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	f := b.Process.Process.Flows[0]
	if f.InfoClass == nil || len(f.Realizes) != 1 {
		t.Fatalf("flow = %+v", f)
	}
	b.Strategy.Strategies = []StrategyKernel{{RecordCore: RecordCore{ID: "STRAT-A"}, Serves: RefList{"GOAL-A", "MSN-B"}}}
	b.Strategy.Options = []StrategyOption{{RecordCore: RecordCore{ID: "OPT-A"}, About: []string{"STRAT-A"}}}
	b.Strategy.Goals = []Goal{{RecordCore: RecordCore{ID: "GOAL-A"}, DependsOn: []string{"lib::BCAP-X"}, RealizedBy: []string{"lib::POL-X"}, MotivatedBy: []string{"lib::OBL-X"}}}
	got := refsByPath(NewStrategyIndex(b))
	for path, want := range linkRefWants {
		if got[path] != want {
			t.Errorf("ref %s = %q, want %q", path, got[path], want)
		}
	}
}

// linkRefWants are the references of the delivery module with a strategy,
// an option and a goal added: path to target and the prefixes the field
// takes.
var linkRefWants = map[string]string{
	"strategies[0].serves[1]":              "MSN-B STRAT-,MSN-,VIS-,GOAL-",
	"options[0].about[0]":                  "STRAT-A ",
	"goals[0].dependsOn[0]":                "lib::BCAP-X CAP-,BCAP-",
	"goals[0].realizedBy[0]":               "lib::POL-X POL-",
	"goals[0].motivatedBy[0]":              "lib::OBL-X SN-,GAP-,TRD-,EVD-,SIG-,SCN-,DIAG-,OBL-",
	"process.flows[0].realizes[0]":         "lib::VS-ACME-DELIVER-CHANGE/RELEASE VS-",
	"process.flows[0].steps[0].follows[0]": "lib::GR-ACME-REVIEWED-CHANGE GR-",
	"process.flows[0].steps[0].cites[0]":   "lib::STD-ACME-ENGINEERING STD-",
	"process.flows[0].steps[1].uses[0]":    "lib::BCAP-ACME-RELEASE-MANAGEMENT CAP-,BCAP-",
}

// refsByPath maps each reference of the index to its target and wants.
func refsByPath(index StrategyIndex) map[string]string {
	got := map[string]string{}
	for _, r := range index.Refs {
		got[r.Path] = r.Target + " " + strings.Join(r.Want, ",")
	}
	return got
}

// serves takes one ID or a list, and a list of one encodes as its scalar.
// Mutation: decoding a scalar RefList as an error fails this test.
// TRLC-LINKS: REQ-EMG-310
func TestRefListTakesOneOrMany(t *testing.T) {
	var serves struct {
		One  RefList `yaml:"one"`
		Many RefList `yaml:"many"`
	}
	if err := yaml.Unmarshal([]byte("one: GOAL-A\nmany: [GOAL-A, MSN-B]\n"), &serves); err != nil || len(serves.One) != 1 || len(serves.Many) != 2 {
		t.Fatalf("serves = %+v, %v", serves, err)
	}
	if out, err := yaml.Marshal(serves); err != nil || !strings.Contains(string(out), "one: GOAL-A\n") {
		t.Fatalf("marshal = %s, %v", out, err)
	}
}
