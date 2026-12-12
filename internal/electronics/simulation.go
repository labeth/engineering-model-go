// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The simulation result (ADR-EMG-327): a simulation verification names
// the ngspice output of its command (a batch run log) and a measure. The
// engine finds the measure's line, "name = value" as ngspice prints a
// .meas result, and decides pass when the value is inside the limits.

import (
	"bufio"
	"bytes"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// simulationStatus is the result of a simulation verification with a
// measure: pass inside its limits, fail outside them or when the output
// lacks it, not-run without a readable output; "" without a measure (the
// evidence file then holds the result).
// TRLC-LINKS: REQ-EMG-333
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func simulationStatus(root string, v model.ElectronicsVerification) string {
	if v.Measure == nil {
		return ""
	}
	if strings.TrimSpace(v.Evidence) == "" {
		return "not-run"
	}
	data, err := kicad.ReadBounded(root, filepath.Join(root, filepath.FromSlash(v.Evidence)))
	if err != nil {
		return "not-run"
	}
	value, ok := MeasureValue(data, v.Measure.Name)
	if !ok || !withinLimits(value, v.Measure) {
		return "fail"
	}
	return "pass"
}

// MeasureValue is the value of a .meas result in an ngspice output: the
// first line "name = value ...", the name case-insensitive.
// TRLC-LINKS: REQ-EMG-333
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func MeasureValue(output []byte, name string) (float64, bool) {
	sc := bufio.NewScanner(bytes.NewReader(output))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		left, right, ok := strings.Cut(sc.Text(), "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(name)) {
			continue
		}
		fields := strings.Fields(right)
		if len(fields) == 0 {
			return 0, false
		}
		v, err := strconv.ParseFloat(fields[0], 64)
		return v, err == nil
	}
	return 0, false
}

// withinLimits reports whether a value is inside the limits of a measure.
// TRLC-LINKS: REQ-EMG-333
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func withinLimits(v float64, m *model.SimulationMeasure) bool {
	if m.Min != nil && v < *m.Min {
		return false
	}
	return m.Max == nil || v <= *m.Max
}
