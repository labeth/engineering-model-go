// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"strings"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/testutil"
)

// The facade lists the value groups of the fixture parts in model order,
// with the datasheet record each source names and its evidence.
// TRLC-LINKS: REQ-EMG-378
func TestPartValueSourcesOfTheFacade(t *testing.T) {
	b, err := engmodel.LoadBundle(testutil.ElectronicsFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, row := range engmodel.PartValueSources(b) {
		url := ""
		if row.Datasheet != nil {
			url = row.Datasheet.URL
		}
		got = append(got, strings.Join([]string{row.Part, row.Path, row.Pin, row.Doc, url, string(row.Evidence)}, " "))
	}
	want := []string{
		"PART-REG electronics.parts[0].supplyPins[0] VIN DS-LDO-3V3-EX https://example.com/datasheets/ldo-3v3-ex.pdf verified",
		"PART-REG electronics.parts[0].thermal  DS-SOT223-THERMAL https://example.com/appnotes/sot-223-thermal.pdf unverified",
		"PART-REG electronics.parts[0].regulator  DS-LDO-3V3-EX https://example.com/datasheets/ldo-3v3-ex.pdf unverified",
		"PART-TEMP electronics.parts[1].supplyPins[0] VDD DS-TEMP-I2C-01 https://example.com/datasheets/temp-i2c-01.pdf unverified",
		"PART-TEMP electronics.parts[1].i2c  DS-TEMP-I2C-01 https://example.com/datasheets/temp-i2c-01.pdf unverified",
		"PART-EEPROM electronics.parts[2].supplyPins[0] VDD DS-EEPROM-FAMILY https://example.com/datasheets/eeprom-i2c-family.pdf unverified",
		"PART-EEPROM electronics.parts[2].i2c    assumed",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("PartValueSources =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
