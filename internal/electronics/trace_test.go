// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// A block with parts is a kicad_sheet trace item that implements the
// requirements allocated to it, from block.requirements and appliesTo; a
// symbol with EM_IF or a port is a kicad_symbol item linked to its
// interfaces and EM_REQ.
// Mutation: dropping the appliesTo allocation leaves REQ-NODE-001 without a
// hardware item.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-322
func TestTraceItemsOfTheFixture(t *testing.T) {
	b := load(t, copyFixture(t))
	items := TraceItems(b, Scan(b))
	byElement := map[string]TraceItem{}
	for _, it := range items {
		byElement[it.Kind+" "+it.Element] = it
	}
	sensor, ok := byElement[KindSheet+" BLK-SENSOR /sensor/"]
	if !ok || !slices.Contains(sensor.Implements, "REQ-NODE-001") {
		t.Fatalf("no sensor sheet item implementing REQ-NODE-001 in %+v", items)
	}
	conn := byElement[KindSymbol+" J1"]
	if !slices.Contains(conn.ModelLinks, "HWIF-HOST-I2C") {
		t.Errorf("the connector item does not link the interface: %+v", conn)
	}
	tvs := byElement[KindSymbol+" D1"]
	if !slices.Contains(tvs.Implements, "REQ-NODE-003") {
		t.Errorf("the TVS item does not implement its EM_REQ: %+v", tvs)
	}
}

// The ERC verification passes on the committed report and fails on one
// with an error; the netlist verification fails when a check found an
// error; a missing report is not-run.
// Mutation: counting warnings as failures fails the committed ERC report.
// TRLC-LINKS: REQ-EMG-320
func TestVerificationResults(t *testing.T) {
	status := func(manifest string) map[string]string {
		b := load(t, manifest)
		out := map[string]string{}
		for _, v := range Verifications(b, Scan(b)) {
			out[v.ID] = v.Status
		}
		return out
	}
	clean := status(copyFixture(t))
	if clean["VER-NODE-ERC"] != "pass" || clean["VER-NODE-NETLIST"] != "pass" || clean["VER-NODE-BRINGUP"] != "" {
		t.Fatalf("clean results = %v", clean)
	}
	failing := copyFixture(t, edit(electronicsFile, "address: 0x50", "address: 0x48"))
	testutil.WriteFile(t, filepath.Join(filepath.Dir(failing), "test-results", "kicad", "erc.json"),
		`{"sheets": [{"violations": [{"severity": "error"}]}]}`)
	got := status(failing)
	if got["VER-NODE-ERC"] != "fail" || got["VER-NODE-NETLIST"] != "fail" {
		t.Errorf("failing results = %v", got)
	}
	missing := copyFixture(t, edit(electronicsFile, "    evidence: test-results/kicad/erc.json\n", "    evidence: test-results/kicad/none.json\n"))
	if got := status(missing)["VER-NODE-ERC"]; got != "not-run" {
		t.Errorf("a missing ERC report is %q, want not-run", got)
	}
}
