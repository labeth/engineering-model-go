// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package cliflags

import (
	"bytes"
	"flag"
	"strings"
	"testing"
)

// The usage prints the synopsis, then the guide, then every flag.
//
// TRLC-LINKS: REQ-EMG-182
func TestUsagePrintsSynopsisGuideAndFlags(t *testing.T) {
	fs := flag.NewFlagSet("tool", flag.ContinueOnError)
	var out bytes.Buffer
	fs.SetOutput(&out)
	fs.String("model", "", "path to engmod.yml manifest")
	Usage(fs, "tool --model <engmod.yml>", "tool writes a file.\n")()
	got := out.String()
	want := []string{"usage: tool --model <engmod.yml>\n\ntool writes a file.\n", "flags:\n", "-model string"}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("usage lacks %q:\n%s", w, got)
		}
	}
	if strings.Index(got, "tool writes a file.") > strings.Index(got, "flags:") {
		t.Errorf("guide must come before the flags:\n%s", got)
	}
}
