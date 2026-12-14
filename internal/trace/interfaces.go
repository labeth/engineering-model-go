// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// codeInterfaceOneSided is the code of a hardware interface that only one
// side implements: a board (a port or a symbol with EM_IF) and no code
// linked to it, or code and nothing on a board. Its tier row makes it a
// warning up to mvp and an error at product and operational.
const codeInterfaceOneSided = "architecture.interface_one_sided"

// The interface status of a row: implemented in hardware and software,
// in one of them, or in neither.
const (
	InterfaceBoth     = "both"
	InterfaceHardware = "hardware-only"
	InterfaceSoftware = "software-only"
	InterfaceNone     = "none"
)

// InterfaceRow is the trace of one hardware interface (ADR-EMG-310): the
// pieces of a board that implement it (the connector of a port and the
// symbols whose EM_IF names it, kind kicad_symbol), the code that does
// (ENGMODEL-LINKS naming the interface or its software interface) and the
// generated code that holds its contract (a file with ENGMODEL-GENERATED,
// which never counts as its software side, ADR-EMG-328).
type InterfaceRow struct {
	ID                string    `json:"id"`
	Name              string    `json:"name,omitempty"`
	BusType           string    `json:"busType,omitempty"`
	SoftwareInterface string    `json:"softwareInterface,omitempty"`
	Ports             []string  `json:"ports,omitempty"`
	DataObjects       []string  `json:"dataObjects,omitempty"`
	Hardware          []CodeRef `json:"hardware,omitempty"`
	Software          []CodeRef `json:"software,omitempty"`
	Contract          []CodeRef `json:"contract,omitempty"`
	Status            string    `json:"status"`
}

// codeRefOf is the reference of a code item in a row.
// TRLC-LINKS: REQ-EMG-030, REQ-EMG-320
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func codeRefOf(it codescan.CodeItem) CodeRef {
	path, line := codescan.SplitSourceLine(it.Source)
	ref := CodeRef{Symbol: it.Element, Path: path, Line: line}
	if codescan.IsHardwareItem(it) {
		ref.Kind = it.Kind
	}
	return ref
}

// interfaceRows are the rows of the hardware interfaces of a model with an
// electronics document, in model order; none without one.
// TRLC-LINKS: REQ-EMG-322, REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
func interfaceRows(bundle model.Bundle, code []codescan.CodeItem) []InterfaceRow {
	if !bundle.Sources.Has("electronics") {
		return nil
	}
	ports := map[string][]string{}
	for _, p := range bundle.Electronics.Electronics.Ports {
		ports[strings.TrimSpace(p.Interface)] = append(ports[strings.TrimSpace(p.Interface)], p.ID)
	}
	set := codeSet{items: code, contract: contractSources(code)}
	var rows []InterfaceRow
	for _, h := range bundle.Architecture.AuthoredArchitecture.HardwareInterfaces {
		rows = append(rows, set.interfaceRow(h, ports[h.ID]))
	}
	return rows
}

// contractSources is the set of the absolute paths of the code items that
// are generated contract files, read once per file.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func contractSources(code []codescan.CodeItem) map[string]bool {
	out := map[string]bool{}
	for _, it := range code {
		if _, seen := out[it.AbsPath]; !seen && it.AbsPath != "" && !codescan.IsHardwareItem(it) {
			out[it.AbsPath] = codescan.IsContractSource(it.AbsPath)
		}
	}
	return out
}

// codeSet is the scanned code with the set of its generated contract
// files.
type codeSet struct {
	items    []codescan.CodeItem
	contract map[string]bool
}

// interfaceRow is the row of one hardware interface.
// TRLC-LINKS: REQ-EMG-322, REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func (set codeSet) interfaceRow(h model.HardwareInterface, ports []string) InterfaceRow {
	row := InterfaceRow{ID: h.ID, Name: h.Name, BusType: h.BusType, SoftwareInterface: strings.TrimSpace(h.SoftwareInterfaceRef), Ports: ports, DataObjects: h.DataObjects}
	for _, it := range set.items {
		if !linksInterface(it, h.ID, row.SoftwareInterface) {
			continue
		}
		switch {
		case codescan.IsHardwareItem(it):
			row.Hardware = append(row.Hardware, codeRefOf(it))
		case set.contract[it.AbsPath]:
			row.Contract = append(row.Contract, codeRefOf(it))
		case !codescan.IsVerificationCodeItem(it):
			row.Software = append(row.Software, codeRefOf(it))
		}
	}
	row.Status = interfaceStatus(len(row.Hardware) > 0, len(row.Software) > 0)
	return row
}

// linksInterface reports whether a code item links the interface or its
// software interface.
// TRLC-LINKS: REQ-EMG-322
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func linksInterface(it codescan.CodeItem, id, software string) bool {
	for _, link := range it.ModelLinks {
		if l := strings.TrimSpace(link); l == id || (software != "" && l == software) {
			return true
		}
	}
	return false
}

// interfaceStatus names what implements an interface.
// TRLC-LINKS: REQ-EMG-322
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func interfaceStatus(hardware, software bool) string {
	switch {
	case hardware && software:
		return InterfaceBoth
	case hardware:
		return InterfaceHardware
	case software:
		return InterfaceSoftware
	}
	return InterfaceNone
}

// interfaceDiagnostics reports each hardware interface of a model with an
// electronics document that only one side implements, the data objects of
// the interfaces without code or in code of an interface that does not
// carry them, and the files marked ENGMODEL-GENERATED that the engine did
// not generate.
// TRLC-LINKS: REQ-EMG-322, REQ-EMG-336, REQ-EMG-337
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
func interfaceDiagnostics(bundle model.Bundle, code []codescan.CodeItem) []validate.Diagnostic {
	var diags []validate.Diagnostic
	rows := interfaceRows(bundle, code)
	for i, row := range rows {
		if message := oneSidedMessage(row); message != "" {
			diags = append(diags, validate.Diagnostic{Code: codeInterfaceOneSided, Severity: validate.SeverityWarning,
				Path: fmt.Sprintf("authoredArchitecture.hardwareInterfaces[%d]", i), Message: message, Remedy: validate.ElectronicsRemedy(codeInterfaceOneSided)})
		}
	}
	diags = append(diags, interfaceDataDiagnostics(bundle, rows, code)...)
	return append(diags, generatedMarkerDiagnostics(bundle, code)...)
}

// oneSidedMessage says what side of an interface row is missing, or "".
// TRLC-LINKS: REQ-EMG-322, REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func oneSidedMessage(row InterfaceRow) string {
	switch row.Status {
	case InterfaceHardware:
		return fmt.Sprintf("hardware interface %s is on the board but no code links it: add // ENGMODEL-LINKS: %s to the driver%s", row.ID, row.ID, contractNote(row))
	case InterfaceSoftware:
		return fmt.Sprintf("hardware interface %s is linked from code but no board implements it: no port and no symbol with EM_IF %s", row.ID, row.ID)
	}
	return ""
}

// contractNote says that the generated contract of a row does not count
// as its software side.
// TRLC-LINKS: REQ-EMG-336
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func contractNote(row InterfaceRow) string {
	if len(row.Contract) == 0 {
		return ""
	}
	return fmt.Sprintf(" (the generated %s is its contract, not its implementation)", row.Contract[0].Path)
}
