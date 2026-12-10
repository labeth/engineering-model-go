// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// loadEnterpriseLibrary loads a copy of the acme library with the edits.
func loadEnterpriseLibrary(t *testing.T, edits ...[3]string) Bundle {
	t.Helper()
	b, err := LoadBundle(copyEnterpriseExample(t, edits...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The classification, stage and handling fields of the library load as
// written: a value stream's category, group, value proposition and
// stakeholders; a stage's source identity, the stage it refines and its
// stakeholders; a data domain's classes, home, scopes, markings, texts,
// capabilities, placement, platform, open questions and scheme mappings; an
// application's user base and type review; an obligation's area, why,
// sources, dates, basis, confirmation and asks.
// Mutation: dropping the Refines field of ValueStage fails this test (the strict decode refuses refines).
// TRLC-LINKS: REQ-EMG-312
func TestEnterpriseRecordFieldsLoad(t *testing.T) {
	b := loadEnterpriseLibrary(t)
	stream, fix, app := b.Enterprise.ValueStreams[0], b.Enterprise.ValueStreams[1], b.Enterprise.Applications[0]
	assertFields(t, []any{
		stream.Category, stream.Group, stream.ValueProposition, stream.Stakeholders,
		stream.Stages[1].ExtRef.Key(), fix.Stages[0].Refines, stream.Stages[0].Stakeholders,
		app.UserBase, app.ApplicationTypeReview,
	}, []any{
		"core", "product change", "A customer gets the change they asked for, and knows what is in each release.", []string{"Customer", "Product manager"},
		"acme-ea:value-stage:deliver-change/release", []string{"VS-ACME-DELIVER-CHANGE/RELEASE"}, []string{"Product manager"},
		"100-499", "Reviewed in 2026; the build service is a platform, not a tool.",
	})
	assertDataDomainFields(t, b.Enterprise.DataDomains[0])
	assertObligationFields(t, b.Governance.Obligations[0])
}

// assertFields requires got to equal want, field by field.
func assertFields(t *testing.T, got, want []any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fields = %#v, want %#v", got, want)
	}
}

// assertDataDomainFields checks the handling fields of the product data
// domain of the library.
func assertDataDomainFields(t *testing.T, d DataDomain) {
	t.Helper()
	assertFields(t, []any{d.Classes, d.Home, d.Markings, d.CreatedBy, d.UsedBy, d.Platform, d.OpenQuestions,
		d.Placement.Places, d.Placement.Groups, d.Includes, d.Excludes, d.Concepts, d.Why},
		[]any{[]string{"internal"}, "engineering", []string{"internal use"}, []string{"BCAP-ACME-SOFTWARE-DELIVERY"},
			[]string{"BCAP-ACME-RELEASE-MANAGEMENT"}, "The Acme build service.", []string{"How long are the review records of a retired product kept?"},
			map[string]string{"build-service": "allowed", "shared-drive": "not allowed"}, map[string]string{"internal-services": "allowed"},
			"Product versions, releases, change lists and their review records.", "Customer contracts and prices.",
			"A release is a reviewed set of changes; a version names a release.", "Every release must be traceable to its changes."})
	whole := true
	assertFields(t, []any{d.Scopes, d.SchemeMappings}, []any{
		[]DataDomainScope{{Class: "internal", Present: true, Description: "Versions, release notes and change lists."}, {Class: "confidential", Present: false}},
		[]SchemeMapping{{Scheme: "acme-legacy", To: []string{"Engineering data"}, Whole: &whole}},
	})
}

// assertObligationFields checks the organisation's account of the
// certification obligation of the library.
func assertObligationFields(t *testing.T, o Obligation) {
	t.Helper()
	assertFields(t, []any{o.Area, o.Why, o.Basis, o.Confirmation, o.Sources, o.Dates, o.Asks}, []any{
		"quality", "The certification covers every product Acme delivers, so every release is bound.", "Held certificate.", "Confirmed by the quality manager.",
		[]SourceLink{{Label: "Certificate of the quality management system", URL: "https://acme.example/quality/certificate"}, {Label: "Audit report 2026"}},
		[]KeyDate{{Date: "2027-03", Text: "Next surveillance audit."}},
		[]ObligationAsk{{Of: "build service", Asks: "Keep the review record of every change in a release.", Gives: "The review record is attached to each build."}},
	})
}

// The enterprise and governance documents encode with the YAML field names
// of the schema and decode back to the same records, so a tool that writes
// them with yaml.Marshal loses no new field; a scope that is not present
// keeps present: false.
// Mutation: tagging DataDomain.Classes with another YAML name fails this test.
// TRLC-LINKS: REQ-EMG-312
func TestEnterpriseRecordFieldsRoundTrip(t *testing.T) {
	b := loadEnterpriseLibrary(t)
	assertEncodedKeys(t, b.Enterprise, "category:", "group:", "valueProposition:", "stakeholders:", "refines:", "extRef:", "classes:", "home:",
		"scopes:", "present: false", "markings:", "includes:", "excludes:", "concepts:", "why:", "createdBy:", "usedBy:", "placement:",
		"places:", "groups:", "platform:", "openQuestions:", "schemeMappings:", "whole: true", "userBase:", "applicationTypeReview:")
	assertEncodedKeys(t, b.Governance, "area:", "sources:", "label:", "url:", "dates:", "date:", "basis:", "confirmation:", "asks:", "of:", "gives:")
	assertRoundTrip(t, b.Enterprise, &EnterpriseDocument{})
	assertRoundTrip(t, b.Governance, &GovernanceDocument{})
}

// assertEncodedKeys requires yaml.Marshal of doc to write every key.
func assertEncodedKeys(t *testing.T, doc any, keys ...string) {
	t.Helper()
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if !strings.Contains(string(out), key) {
			t.Errorf("encoded %T has no %q", doc, key)
		}
	}
}

// assertRoundTrip encodes doc, decodes it strictly into into and requires
// the same value.
func assertRoundTrip[T any](t *testing.T, doc T, into *T) {
	t.Helper()
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	root, err := parseSingleMapping(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := decodeStrict(root, into); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*into, doc) {
		t.Errorf("round trip changed the document:\n%s", out)
	}
}

// A stage is a record of its own with its source identity, and its refines
// and a data domain's createdBy and usedBy are references of the index with
// the prefixes they take: a stage of a value stream, a capability of either
// kind.
// Mutation: dropping the refines reference of valueStream fails this test.
// TRLC-LINKS: REQ-EMG-313
func TestEnterpriseFieldReferences(t *testing.T) {
	index := NewStrategyIndex(loadEnterpriseLibrary(t))
	if r, ok := index.Record("VS-ACME-DELIVER-CHANGE/RELEASE"); !ok || r.ExtRef != "acme-ea:value-stage:deliver-change/release" {
		t.Errorf("stage record = %+v", r)
	}
	got := map[string]string{}
	for _, r := range index.Refs {
		got[r.Path] = r.Target + " " + strings.Join(r.Want, ",")
	}
	for path, want := range map[string]string{
		"valueStreams[1].stages[0].refines[0]": "VS-ACME-DELIVER-CHANGE/RELEASE VS-",
		"dataDomains[0].createdBy[0]":          "BCAP-ACME-SOFTWARE-DELIVERY CAP-,BCAP-",
		"dataDomains[0].usedBy[0]":             "BCAP-ACME-RELEASE-MANAGEMENT CAP-,BCAP-",
	} {
		if got[path] != want {
			t.Errorf("ref %s = %q, want %q", path, got[path], want)
		}
	}
}

// The schema keeps the new fields closed: a scope without present, a
// scheme mapping without scheme, a placement verdict that is no text, an
// ask without of, a key date that is no date and a source without label do
// not load.
// TRLC-LINKS: REQ-EMG-312
func TestEnterpriseFieldSchemaRejects(t *testing.T) {
	cases := []struct {
		name string
		edit [3]string
		want string
	}{
		{"a scope says present", [3]string{"model/enterprise.yml", "  - {class: confidential, present: false}\n", "  - {class: confidential}\n"}, "present"},
		{"a scheme mapping names its scheme", [3]string{"model/enterprise.yml", "{scheme: acme-legacy, ", "{"}, "scheme"},
		{"a placement verdict is text", [3]string{"model/enterprise.yml", "shared-drive: not allowed", "shared-drive: [no]"}, "shared-drive"},
		{"an ask names what it asks of", [3]string{"model/governance.yml", "{of: build service, ", "{"}, "of"},
		{"a key date is a date", [3]string{"model/governance.yml", "date: 2027-03,", "date: next spring,"}, "date"},
		{"a source has a label", [3]string{"model/governance.yml", "{label: Audit report 2026}", "{url: audit}"}, "label"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(copyEnterpriseExample(t, tc.edit))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want a schema error naming %s", err, tc.want)
			}
		})
	}
}
