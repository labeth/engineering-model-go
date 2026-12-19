// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

// The reference fields of the qualification document (ADR-EMG-338), drawn
// in the qualification family. validate.Bundle checks each
// (qualification.reference_unknown); the qualification tests of
// internal/validate probe them on the qualification example.

// The node keys of the qualification document.
const (
	kCB    = "qualification:qualification.bases[]"
	kENV   = "qualification:qualification.profiles[]"
	kCOND  = kENV + ".conditions[]"
	kQI    = "qualification:qualification.items[]"
	kRUN   = "qualification:qualification.items[].runs[]"
	kDELTA = "qualification:qualification.deltas[]"
)

// checkedByQualification is why the qualification references are not
// probed here.
const checkedByQualification = "checked by validate.Bundle (qualification.reference_unknown); probed on the qualification example by TestQualificationReferencesResolve in internal/validate"

// qref is a checked qualification reference, probed by the validate test.
// TRLC-LINKS: REQ-EMG-390
func qref(field string, to ...string) refSpec {
	return noProbe(ref(field, Checked, to...), checkedByQualification)
}

// qualificationRefs are the reference fields of the qualification
// document.
// TRLC-LINKS: REQ-EMG-390
func qualificationRefs() []refSpec {
	return []refSpec{
		qref(kCB+".product", kHW),
		qref(kCB+".obligation", kOBL),
		qref(kCB+".derating", kDEC),
		qref(kCB+".partsPolicy.decision", kDEC),
		qref(kCB+".standards[].standard", kSTD),
		qref(kCB+".standards[].profile", kENV),
		qref(kENV+".basis", kCB),
		qref(kENV+".appliesTo", kHW, kBRD, kHWIF),
		qref(kCOND+".requirements", kREQ),
		qref(kCOND+".ports", kHWIF),
		qref(kCOND+".decision", kDEC),
		qref(kQI+".condition", kENV),
		qref(kQI+".requirements", kREQ),
		qref(kQI+".board", kBRD),
		qref(kQI+".port", kHWIF),
		qref(kQI+".similarTo", kQI),
		qref(kRUN+".configuration.item", kHW),
		qref(kDELTA+".dispositions[].item", kQI),
	}
}
