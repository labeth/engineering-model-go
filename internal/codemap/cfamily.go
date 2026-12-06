// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

// C and C++ declarations. A .c file is read with the C grammar; .h, .cc,
// .cpp, .hpp and .cxx with the C++ grammar, which also reads the C a header
// shares with C++ (.hh and .hxx too). Function definitions with a body are the declarations
// that must carry TRLC-LINKS; a defaulted or deleted function (= default,
// = delete) and named class, struct, union and enum definitions take markers
// but do not require them.
// Prototypes and forward declarations are not definitions and take no
// markers. The preprocessor is not run: a macro that hides a declaration's
// shape can make the grammar misread it, and such a file is reported.

import (
	"fmt"
	"path/filepath"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tsc "github.com/tree-sitter/tree-sitter-c/bindings/go"
	tscpp "github.com/tree-sitter/tree-sitter-cpp/bindings/go"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// Declaration language names of C and C++ files (see DeclarationLanguageForPath).
const (
	LanguageC   = "c"
	LanguageCPP = "cpp"
)

// cFamilyLanguages maps a C or C++ file extension to its language name.
var cFamilyLanguages = map[string]string{
	".c": LanguageC, ".h": LanguageCPP, ".cc": LanguageCPP, ".cpp": LanguageCPP, ".cxx": LanguageCPP,
	".hh": LanguageCPP, ".hpp": LanguageCPP, ".hxx": LanguageCPP,
}

// cFamilyTypeKinds are the type definitions that take markers when they have a name and a body.
var cFamilyTypeKinds = map[string]string{
	"class_specifier": "class", "struct_specifier": "struct", "union_specifier": "union", "enum_specifier": "enum",
}

// cFamilyNameKinds are the declarator kinds that name a function.
var cFamilyNameKinds = map[string]bool{
	"identifier": true, "field_identifier": true, "qualified_identifier": true, "destructor_name": true,
	"operator_name": true, "template_function": true, "operator_cast": true,
}

// isCFamily reports whether an extension is read as C or C++.
// TRLC-LINKS: REQ-EMG-010
func isCFamily(ext string) bool {
	_, ok := cFamilyLanguages[ext]
	return ok
}

// cFamilySpec is the tree-sitter spec of a C or C++ extension.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-010
func cFamilySpec(ext string) (languageSpec, bool) {
	switch cFamilyLanguages[ext] {
	case LanguageC:
		return languageSpec{Language: sitter.NewLanguage(tsc.Language())}, true
	case LanguageCPP:
		return languageSpec{Language: sitter.NewLanguage(tscpp.Language())}, true
	}
	return languageSpec{}, false
}

// cFamilyDeclaration reads the function or type definition a C or C++ node makes.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-010
func cFamilyDeclaration(n *sitter.Node, src []byte) (declaration, bool) {
	if !n.IsNamed() {
		return declaration{}, false
	}
	if n.Kind() == "function_definition" {
		return cFunctionDefinition(n, src)
	}
	if _, ok := cFamilyTypeKinds[n.Kind()]; ok {
		return cTypeDefinition(n, src)
	}
	return declaration{}, false
}

// cFunctionDefinition reads a function definition: its name as the
// declarator writes it (Class::method, operator==, ~Class), qualified by the
// classes it is defined in, and the template headers above it as leading
// lines a marker block may stand above.
// TRLC-LINKS: REQ-EMG-010
func cFunctionDefinition(n *sitter.Node, src []byte) (declaration, bool) {
	name := cFunctionName(n.ChildByFieldName("declarator"), src)
	if name == "" {
		return declaration{}, false
	}
	if scope := cEnclosingClasses(n, src); scope != "" {
		name = scope + "::" + name
	}
	d := cDefinition(n, src, name)
	d.RequiresTRLC = n.ChildByFieldName("body") != nil
	return d, true
}

// cTypeDefinition reads a named class, struct, union or enum that has a body.
// TRLC-LINKS: REQ-EMG-010
func cTypeDefinition(n *sitter.Node, src []byte) (declaration, bool) {
	nameNode, body := n.ChildByFieldName("name"), n.ChildByFieldName("body")
	if nameNode == nil || body == nil {
		return declaration{}, false
	}
	name := compactSpace(nameNode.Utf8Text(src))
	if scope := cEnclosingClasses(n, src); scope != "" {
		name = scope + "::" + name
	}
	return cDefinition(n, src, name), true
}

// cDefinition is the declaration of a definition node under a name.
// TRLC-LINKS: REQ-EMG-010
func cDefinition(n *sitter.Node, src []byte, name string) declaration {
	d := declaration{
		Name:      name,
		Kind:      n.Kind(),
		Line:      int(n.StartPosition().Row) + 1,
		Signature: firstLine(strings.TrimSpace(n.Utf8Text(src))),
	}
	if lead := cTemplateStart(n); lead > 0 && lead < d.Line {
		d.LeadingLine = lead
	}
	return d
}

// cFunctionName follows a declarator (through pointer, reference,
// parenthesized and nested function declarators) to the name of the
// function it declares; "" when there is none.
// TRLC-LINKS: REQ-EMG-010
func cFunctionName(declarator *sitter.Node, src []byte) string {
	for n := declarator; n != nil; n = cNextDeclarator(n) {
		if name := cDeclaredFunctionName(n, src); name != "" {
			return name
		}
	}
	return ""
}

// cDeclaredFunctionName is the name a function declarator declares directly,
// or "" when n is not one or its declarator is wrapped further.
// TRLC-LINKS: REQ-EMG-010
func cDeclaredFunctionName(n *sitter.Node, src []byte) string {
	if n.Kind() != "function_declarator" {
		return ""
	}
	inner := n.ChildByFieldName("declarator")
	if inner == nil || !cFamilyNameKinds[inner.Kind()] {
		return ""
	}
	return compactSpace(inner.Utf8Text(src))
}

// cNextDeclarator is the declarator a function or wrapping declarator
// contains, or nil for any other node.
// TRLC-LINKS: REQ-EMG-010
func cNextDeclarator(n *sitter.Node) *sitter.Node {
	switch n.Kind() {
	case "function_declarator":
		return n.ChildByFieldName("declarator")
	case "pointer_declarator", "reference_declarator", "parenthesized_declarator", "attributed_declarator":
		return innerDeclarator(n)
	}
	return nil
}

// innerDeclarator is the declarator a wrapping declarator wraps.
// TRLC-LINKS: REQ-EMG-010
func innerDeclarator(n *sitter.Node) *sitter.Node {
	if inner := n.ChildByFieldName("declarator"); inner != nil {
		return inner
	}
	for _, child := range namedChildren(n) {
		if strings.HasSuffix(child.Kind(), "declarator") {
			return child
		}
	}
	return nil
}

// cEnclosingClasses is the Outer::Inner name of the named classes a member
// is defined in, or "" outside any class. Namespaces do not qualify a name.
// TRLC-LINKS: REQ-EMG-010
func cEnclosingClasses(n *sitter.Node, src []byte) string {
	var scopes []string
	for p := n.Parent(); p != nil; p = p.Parent() {
		if _, ok := cFamilyTypeKinds[p.Kind()]; !ok {
			continue
		}
		if name := p.ChildByFieldName("name"); name != nil {
			scopes = append([]string{compactSpace(name.Utf8Text(src))}, scopes...)
		}
	}
	return strings.Join(scopes, "::")
}

// cTemplateStart is the first line of the outermost template header a
// definition stands under, or 0 when it is not a template.
// TRLC-LINKS: REQ-EMG-010
func cTemplateStart(n *sitter.Node) int {
	start := 0
	for p := n.Parent(); p != nil && p.Kind() == "template_declaration"; p = p.Parent() {
		start = int(p.StartPosition().Row) + 1
	}
	return start
}

// cFamilyDiagnostics warns at the first syntax error outside a function
// body, typically a macro or a compiler extension the grammar does not know:
// a declaration around it may be missing from the scan. An error inside a
// function body cannot hide a declaration and is not reported.
// TRLC-LINKS: REQ-EMG-010
func cFamilyDiagnostics(path string, root *sitter.Node) []validate.Diagnostic {
	bad := firstErrorOutsideBodies(root)
	if bad == nil {
		return nil
	}
	return []validate.Diagnostic{{
		Code:     "code.parse_error",
		Severity: validate.SeverityWarning,
		Path:     fmt.Sprintf("%s:%d", path, bad.StartPosition().Row+1),
		Message:  "C/C++ syntax the grammar cannot read outside a function body (the preprocessor is not run; a macro or compiler extension may hide a declaration); declaration coverage may be incomplete",
	}}
}

// withoutTestFixtureWarnings drops the C/C++ parse warnings of a file under
// tests/: its code is test-only and needs no links, so a declaration the
// grammar misses there costs nothing (compiler test corpora are often
// deliberately malformed).
// TRLC-LINKS: REQ-EMG-010
func withoutTestFixtureWarnings(relPath string, diags []validate.Diagnostic) []validate.Diagnostic {
	if !isCFamily(strings.ToLower(filepath.Ext(relPath))) || !inTestsDir(relPath) {
		return diags
	}
	var out []validate.Diagnostic
	for _, d := range diags {
		if d.Code != "code.parse_error" {
			out = append(out, d)
		}
	}
	return out
}

// firstErrorOutsideBodies is the first ERROR or MISSING node that is not
// inside a compound statement, or nil.
// TRLC-LINKS: REQ-EMG-010
func firstErrorOutsideBodies(n *sitter.Node) *sitter.Node {
	if !n.HasError() || n.Kind() == "compound_statement" {
		return nil
	}
	if n.IsError() || n.IsMissing() {
		return n
	}
	for i := uint(0); i < n.ChildCount(); i++ {
		if bad := firstErrorOutsideBodies(n.Child(i)); bad != nil {
			return bad
		}
	}
	return nil
}

// compactSpace folds every run of white space to one space and drops the
// spaces around :: so a qualified name reads the same however it is spaced.
// TRLC-LINKS: REQ-EMG-010
func compactSpace(s string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(s), " "), " :: ", "::")
}

// DeclarationLanguageForPath maps a file extension to the language name the
// declarations of the code scan carry: LanguageForPath, plus c for .c and cpp
// for .h, .hh, .hpp, .hxx, .cc, .cpp and .cxx. C and C++ are read for trace
// markers and declarations only; LanguageForPath (the languages ParseFile and
// the code health engine read) leaves them out.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-192
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func DeclarationLanguageForPath(path string) (string, bool) {
	if language, ok := LanguageForPath(path); ok {
		return language, true
	}
	language, ok := cFamilyLanguages[strings.ToLower(filepath.Ext(path))]
	return language, ok
}
