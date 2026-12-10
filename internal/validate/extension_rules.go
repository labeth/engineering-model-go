// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the extension document (ADR-EMG-300). The engine checks only
// what makes an extension's data attach to the module: a records key names
// an entity of this module (extension.target_unknown) and a namespace is
// given once (extension.namespace_duplicate). The values themselves are
// never interpreted and no reference is read out of them.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the extension rules.
const (
	codeExtensionTargetUnknown      = "extension.target_unknown"
	codeExtensionNamespaceDuplicate = "extension.namespace_duplicate"
)

// extensionRemedies are the remedies of the extension codes.
var extensionRemedies = map[string]string{
	codeExtensionTargetUnknown:      "key the records of the extension by the ID of an entity of this module, without alias:: (a record, a part such as VS-X/STAGE or POL-X/1, or any entity with a stable ID), or remove the entry",
	codeExtensionNamespaceDuplicate: "give each extension of the module its own namespace, or merge the two extensions of the namespace into one",
}

// ExtensionRemedy returns the remedy of an extension rule code
// (ADR-EMG-300), or "" for any other code.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ExtensionRemedy(code string) string {
	return extensionRemedies[code]
}

// ExtensionDiagnostics reports a records key of an extension that names no
// entity of the module (extension.target_unknown) and a namespace that two
// extensions share (extension.namespace_duplicate). A bundle without an
// extension document has no finding.
// TRLC-LINKS: REQ-EMG-316
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ExtensionDiagnostics(b model.Bundle) []Diagnostic {
	if len(b.Extensions.Extensions) == 0 {
		return nil
	}
	known := localStrategyIDs(b, model.NewStrategyIndex(b))
	var out []Diagnostic
	first := map[string]string{}
	for i, e := range b.Extensions.Extensions {
		path := indexedPath("extensions.extensions", i)
		namespace := strings.TrimSpace(e.Namespace)
		if at, dup := first[namespace]; dup {
			out = append(out, extensionDiagnostic(codeExtensionNamespaceDuplicate, path+".namespace", fmt.Sprintf("namespace %s is given twice (first at %s)", namespace, at)))
		} else {
			first[namespace] = path
		}
		out = append(out, unknownTargets(path, e, known)...)
	}
	return out
}

// unknownTargets reports the records keys of one extension that name no
// entity of the module, in key order.
// TRLC-LINKS: REQ-EMG-316
func unknownTargets(path string, e model.Extension, known map[string]bool) []Diagnostic {
	keys := make([]string, 0, len(e.Records))
	for key := range e.Records {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out []Diagnostic
	for _, key := range keys {
		if !known[strings.TrimSpace(key)] {
			out = append(out, extensionDiagnostic(codeExtensionTargetUnknown, path+".records."+key, fmt.Sprintf("extension %s has records for %q, which names no entity of this module", e.Namespace, key)))
		}
	}
	return out
}

// extensionDiagnostic is an error of an extension rule with its remedy.
// TRLC-LINKS: REQ-EMG-316
func extensionDiagnostic(code, path, message string) Diagnostic {
	return Diagnostic{Code: code, Severity: SeverityError, Path: path, Message: message, Remedy: extensionRemedies[code]}
}
