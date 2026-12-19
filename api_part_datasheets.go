// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

// PartValueSources lists each datasheet-derived value group of each part of
// the electronics document (ADR-EMG-337) in model order: each supply pin
// entry, then the thermal, regulator and I2C data of a part, with the path
// of the group (electronics.parts[i].supplyPins[j] and so on), the kind of
// its source (ValueSourceDatasheet, ValueSourceDoc, ValueSourceMeasured,
// ValueSourceAssumed or ValueSourceNone), the source and the document it
// names (the part's datasheet, or the document of a doc source; nil when
// the part lacks it). A review tool shows with it which values someone
// read from a datasheet. The bundle is read only.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING, DO-MODEL-BUNDLE
// TRLC-LINKS: REQ-EMG-378
func PartValueSources(bundle Bundle) []PartValueSource {
	return bundle.Electronics.Electronics.PartValueSources()
}
