// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

// The data objects of the hardware interfaces (ADR-EMG-328). A hardware
// interface lists the data objects it carries (dataObjects: [DATA-...]);
// the code that produces or consumes each is a declaration marked with the
// DATA- ID in a unit on the interface: a unit that owns hand-written code
// linking the interface. Generated contract files and tests do not count.
// A data object no such code links, and code that links an interface and a
// data object the interface does not carry, are findings with a tier row.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// The codes of the data objects of the hardware interfaces and of the
// generated-code marker.
const (
	codeInterfaceDataUnlinked   = "architecture.interface_data_unlinked"
	codeInterfaceDataUndeclared = "architecture.interface_data_undeclared"
	codeGeneratedMarkerForeign  = "electronics.generated_marker_foreign"
)

// implementingItems are the hand-written code items that implement: no
// hardware item, no test and no generated contract file.
// TRLC-LINKS: REQ-EMG-336, REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func implementingItems(code []codescan.CodeItem) []codescan.CodeItem {
	contract := contractSources(code)
	var out []codescan.CodeItem
	for _, it := range code {
		if !codescan.IsHardwareItem(it) && !contract[it.AbsPath] && !codescan.IsVerificationCodeItem(it) {
			out = append(out, it)
		}
	}
	return out
}

// interfaceDataDiagnostics reports the data objects of the rows that no
// code of a unit on the interface links, and the code that links an
// interface with data objects and a data object it does not carry.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
func interfaceDataDiagnostics(bundle model.Bundle, rows []InterfaceRow, code []codescan.CodeItem) []validate.Diagnostic {
	data := map[string]bool{}
	for _, d := range bundle.Architecture.AuthoredArchitecture.DataObjects {
		data[strings.TrimSpace(d.ID)] = true
	}
	items := implementingItems(code)
	var diags []validate.Diagnostic
	for i, row := range rows {
		at := fmt.Sprintf("authoredArchitecture.hardwareInterfaces[%d]", i)
		diags = append(diags, unlinkedData(at, row, items)...)
		diags = append(diags, undeclaredData(row, items, data)...)
	}
	return diags
}

// unitsOn are the owner units of the code that links the interface of a
// row.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func unitsOn(row InterfaceRow, items []codescan.CodeItem) map[string]bool {
	out := map[string]bool{}
	for _, it := range items {
		if owner := strings.TrimSpace(it.Owner); owner != "" && owner != "unresolved" && linksInterface(it, row.ID, row.SoftwareInterface) {
			out[owner] = true
		}
	}
	return out
}

// unlinkedData reports each data object of a row that no code of a unit
// on the interface links.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func unlinkedData(at string, row InterfaceRow, items []codescan.CodeItem) []validate.Diagnostic {
	units := unitsOn(row, items)
	var diags []validate.Diagnostic
	for _, id := range row.DataObjects {
		if !dataLinkedIn(strings.TrimSpace(id), units, items) {
			diags = append(diags, validate.Diagnostic{Code: codeInterfaceDataUnlinked, Severity: validate.SeverityWarning, Path: at + ".dataObjects",
				Message: fmt.Sprintf("hardware interface %s carries %s, but no code of a unit on the interface (%s) is marked with it: add // ENGMODEL-LINKS: %s to the type or function that produces or consumes it", row.ID, id, unitList(units), id),
				Remedy:  validate.ElectronicsRemedy(codeInterfaceDataUnlinked)})
		}
	}
	return diags
}

// dataLinkedIn reports whether a code item of one of the units links the
// data object.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func dataLinkedIn(id string, units map[string]bool, items []codescan.CodeItem) bool {
	for _, it := range items {
		if units[strings.TrimSpace(it.Owner)] && linksInterface(it, id, "") {
			return true
		}
	}
	return false
}

// unitList names the units, or says there is none.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func unitList(units map[string]bool) string {
	ids := make([]string, 0, len(units))
	for id := range units {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return "none links it"
	}
	return strings.Join(uniqueSortedStrings(ids), ", ")
}

// undeclaredData reports the code that links the interface of a row and a
// data object of the model the interface does not carry.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func undeclaredData(row InterfaceRow, items []codescan.CodeItem, data map[string]bool) []validate.Diagnostic {
	carried := map[string]bool{}
	for _, id := range row.DataObjects {
		carried[strings.TrimSpace(id)] = true
	}
	var diags []validate.Diagnostic
	for _, it := range items {
		if linksInterface(it, row.ID, "") {
			diags = append(diags, undeclaredLinks(it, row.ID, func(l string) bool { return data[l] && !carried[l] })...)
		}
	}
	return diags
}

// undeclaredLinks reports each data object of the model a code item that
// links the interface links and the interface does not carry.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func undeclaredLinks(it codescan.CodeItem, hwif string, undeclared func(string) bool) []validate.Diagnostic {
	var diags []validate.Diagnostic
	for _, link := range it.ModelLinks {
		if l := strings.TrimSpace(link); undeclared(l) {
			diags = append(diags, validate.Diagnostic{Code: codeInterfaceDataUndeclared, Severity: validate.SeverityWarning, Path: it.Source,
				Message: fmt.Sprintf("%s links hardware interface %s and data object %s, which the interface does not carry: add %s to its dataObjects or drop the link", it.Element, hwif, l, l),
				Remedy:  validate.ElectronicsRemedy(codeInterfaceDataUndeclared)})
		}
	}
	return diags
}

// uniqueSortedStrings is the sorted distinct values.
// TRLC-LINKS: REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func uniqueSortedStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

// generatedMarkerDiagnostics reports each code file marked ENGMODEL-GENERATED
// that is no generated file of the electronics document, or that names
// another engkicad subcommand than the one that writes it: a hand-written
// file must not claim to be the contract. A generated file that differs
// from what the engine writes is electronics.generated_stale.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
func generatedMarkerDiagnostics(bundle model.Bundle, code []codescan.CodeItem) []validate.Diagnostic {
	root := filepath.Dir(bundle.ManifestPath)
	want := codescan.GeneratedContracts(bundle)
	var diags []validate.Diagnostic
	for _, abs := range sourceFiles(code) {
		if message := foreignMarker(abs, want); message != "" {
			diags = append(diags, validate.Diagnostic{Code: codeGeneratedMarkerForeign, Severity: validate.SeverityError, Path: relOrAbs(root, abs),
				Message: message, Remedy: validate.ElectronicsRemedy(codeGeneratedMarkerForeign)})
		}
	}
	return diags
}

// sourceFiles are the distinct absolute paths of the source file items, in
// code order.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func sourceFiles(code []codescan.CodeItem) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range code {
		if it.Kind == "source_file" && it.AbsPath != "" && !seen[it.AbsPath] {
			seen[it.AbsPath] = true
			out = append(out, it.AbsPath)
		}
	}
	return out
}

// foreignMarker says why the ENGMODEL-GENERATED marker of a file is not
// the engine's, or "" when the file has none or is the file of its
// generator.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func foreignMarker(abs string, want map[string]string) string {
	got := codescan.GeneratedBy(abs)
	if got == "" {
		return ""
	}
	generator, listed := want[filepath.Clean(abs)]
	switch {
	case !listed:
		return fmt.Sprintf("%s says ENGMODEL-GENERATED: %s, but the electronics document generates no such file: a hand-written file must not carry the marker", filepath.Base(abs), got)
	case got != generator:
		return fmt.Sprintf("%s says ENGMODEL-GENERATED: %s, but %s writes it", filepath.Base(abs), got, generator)
	}
	return ""
}

// relOrAbs is abs relative to root with forward slashes, or abs.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func relOrAbs(root, abs string) string {
	if rel, err := filepath.Rel(root, abs); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return abs
}
