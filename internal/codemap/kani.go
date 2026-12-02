// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codemap

// Kani proof harnesses (ADR-EMG-252). A function with #[kani::proof] or
// #[kani::proof_for_contract(f)] is a harness: verification code of kind
// proof that `cargo kani` runs, never production implementation, so it is a
// test entry point (Symbol.IsTest) marked Symbol.Proof. Items under
// #[cfg(kani)] (an outer attribute on them or an enclosing item, or an inner
// #![cfg(kani)] of their file or module) are compiled only for Kani: test-only
// code. The function contract attributes #[kani::requires], #[kani::ensures]
// and #[kani::modifies] of a production function keep it production code and
// are recorded as its contracts (Symbol.Contracts). Each of these attributes
// is also read through #[cfg_attr(kani, ...)].

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Harness kinds: the attribute that makes a function a Kani harness.
const (
	// KaniProof is a #[kani::proof] harness.
	KaniProof = "proof"
	// KaniProofForContract is a #[kani::proof_for_contract(f)] harness: it
	// checks the contract of f.
	KaniProofForContract = "proof_for_contract"
)

// rustAttr is one attribute of an item as Kani reads it: its path (kani::proof)
// and its arguments without the outer parentheses, with the line it is on. An
// attribute inside #[cfg_attr(kani, ...)] is listed as if written alone.
type rustAttr struct {
	path, args string
	line       int
}

// rustAttrs returns the outer attributes of an item, nearest first, with each
// attribute of a #[cfg_attr(kani, ...)] expanded.
// TRLC-LINKS: REQ-EMG-252
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func rustAttrs(n *sitter.Node, src []byte) []rustAttr {
	var out []rustAttr
	for _, item := range rustOuterAttributes(n) {
		attr := rustAttribute(item)
		if attr == nil {
			continue
		}
		path := rustAttributePath(item, src)
		args := ""
		if a := attr.ChildByFieldName("arguments"); a != nil {
			args = strings.TrimSpace(a.Utf8Text(src))
		}
		line := int(item.StartPosition().Row) + 1
		if path == "cfg_attr" {
			out = append(out, kaniCfgAttrs(args, line)...)
			continue
		}
		out = append(out, rustAttr{path: path, args: trimParens(args), line: line})
	}
	return out
}

// kaniCfgAttrs expands #[cfg_attr(cond, a, b)] into a and b when cond names
// kani; anything else adds nothing.
// TRLC-LINKS: REQ-EMG-252
func kaniCfgAttrs(args string, line int) []rustAttr {
	parts := splitTopLevel(trimParens(args))
	if len(parts) < 2 || !cfgArgumentsName("("+strings.Join(strings.Fields(parts[0]), "")+")", "kani") {
		return nil
	}
	out := make([]rustAttr, 0, len(parts)-1)
	for _, part := range parts[1:] {
		path, rest, _ := strings.Cut(part, "(")
		args := ""
		if rest != "" {
			args = strings.TrimSuffix(strings.TrimSpace(rest), ")")
		}
		out = append(out, rustAttr{path: strings.Join(strings.Fields(path), ""), args: strings.TrimSpace(args), line: line})
	}
	return out
}

// trimParens drops one pair of enclosing parentheses.
// TRLC-LINKS: REQ-EMG-252
func trimParens(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		return strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

// splitTopLevel splits s at the commas outside parentheses, brackets and
// braces, trimming each part.
// TRLC-LINKS: REQ-EMG-252
func splitTopLevel(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range s {
		depth += bracketDepth(r)
		if r == ',' && depth == 0 {
			parts = append(parts, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	if rest := strings.TrimSpace(s[start:]); rest != "" {
		parts = append(parts, rest)
	}
	return parts
}

// bracketDepth is +1 for an opening and -1 for a closing bracket, else 0.
// TRLC-LINKS: REQ-EMG-252
func bracketDepth(r rune) int {
	switch r {
	case '(', '[', '{':
		return 1
	case ')', ']', '}':
		return -1
	}
	return 0
}

// rustProofKind is the harness kind of a function_item (KaniProof or
// KaniProofForContract), or "" when it is no Kani harness.
// TRLC-LINKS: REQ-EMG-252
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func rustProofKind(n *sitter.Node, src []byte) string {
	if n == nil || n.Kind() != "function_item" {
		return ""
	}
	for _, a := range rustAttrs(n, src) {
		switch a.path {
		case "kani::proof":
			return KaniProof
		case "kani::proof_for_contract":
			return KaniProofForContract
		}
	}
	return ""
}

// kaniContractAttrs are the function contract attributes Kani checks with a
// proof_for_contract harness.
var kaniContractAttrs = map[string]string{
	"kani::requires": "requires", "kani::ensures": "ensures", "kani::modifies": "modifies",
}

// rustContracts lists the contract attributes of a function as
// "requires(<expr>)", "ensures(<expr>)" or "modifies(<expr>)" in source order,
// with white space collapsed; nil when it has none.
// TRLC-LINKS: REQ-EMG-252
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func rustContracts(n *sitter.Node, src []byte) []string {
	if n == nil || n.Kind() != "function_item" {
		return nil
	}
	var out []string
	attrs := rustAttrs(n, src)
	for i := len(attrs) - 1; i >= 0; i-- {
		if name, ok := kaniContractAttrs[attrs[i].path]; ok {
			out = append(out, name+"("+strings.Join(strings.Fields(attrs[i].args), " ")+")")
		}
	}
	return out
}

// rustInKaniScope reports whether a Rust item is compiled only for Kani: it
// or an enclosing item carries #[cfg(kani)] (or cfg(all(kani, ..))), or it
// sits in a file or module body with #![cfg(kani)].
// TRLC-LINKS: REQ-EMG-252
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func rustInKaniScope(n *sitter.Node, src []byte) bool {
	for cur := n; cur != nil; cur = cur.Parent() {
		if rustItemCfg(cur, src, "kani") || rustScopeCfg(cur, src, "kani") {
			return true
		}
	}
	return false
}

// rustItemCfg reports whether an item carries an outer #[cfg(name)].
// TRLC-LINKS: REQ-EMG-252
func rustItemCfg(item *sitter.Node, src []byte, name string) bool {
	if !strings.HasSuffix(item.Kind(), "_item") || item.Kind() == "attribute_item" {
		return false
	}
	return slices.ContainsFunc(rustOuterAttributes(item), func(attr *sitter.Node) bool {
		return rustCfgNamed(attr, src, name)
	})
}

// rustScopeCfg reports whether a file or module body carries an inner
// #![cfg(name)].
// TRLC-LINKS: REQ-EMG-252
func rustScopeCfg(scope *sitter.Node, src []byte, name string) bool {
	if scope.Kind() != "source_file" && scope.Kind() != "declaration_list" {
		return false
	}
	return slices.ContainsFunc(namedChildren(scope), func(child *sitter.Node) bool {
		return child.Kind() == "inner_attribute_item" && rustCfgNamed(child, src, name)
	})
}

// rustCfgNamed reports whether an attribute item is cfg(name) or
// cfg(all(.., name, ..)).
// TRLC-LINKS: REQ-EMG-252
func rustCfgNamed(item *sitter.Node, src []byte, name string) bool {
	attr := rustAttribute(item)
	if attr == nil || rustAttributePath(item, src) != "cfg" {
		return false
	}
	args := attr.ChildByFieldName("arguments")
	return args != nil && cfgArgumentsName(strings.Join(strings.Fields(args.Utf8Text(src)), ""), name)
}

// cfgArgumentsName reports whether the white-space-free arguments of a cfg
// attribute are (name) or (all(..)) naming it.
// TRLC-LINKS: REQ-EMG-010, REQ-EMG-061, REQ-EMG-252
func cfgArgumentsName(text, name string) bool {
	if text == "("+name+")" {
		return true
	}
	if !strings.HasPrefix(text, "(all(") {
		return false
	}
	parts := strings.FieldsFunc(strings.TrimSuffix(strings.TrimPrefix(text, "(all("), "))"), func(r rune) bool { return r == ',' })
	return slices.Contains(parts, name)
}

// KaniStub is one #[kani::stub(original, replacement)] of a harness: its line,
// its arguments and the reason a comment on that line or the line above it
// gives (empty when none does).
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type KaniStub struct {
	Line   int
	Args   string
	Reason string
}

// KaniHarness is what the syntax tree says about one Kani harness.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type KaniHarness struct {
	Name string
	// Module is the path of the inline modules around it in its file
	// (verification), empty at the top level.
	Module string
	Line   int
	// Kind is KaniProof or KaniProofForContract.
	Kind string
	// ContractTarget is the function a proof_for_contract harness checks, as written.
	ContractTarget string
	// Unwind is the bound of #[kani::unwind(N)], 0 without one.
	Unwind int
	// Asserts reports an assert!, assert_eq!, assert_ne!, debug_assert* or
	// kani::assert in the body; Covers a kani::cover!.
	Asserts, Covers bool
	// Loops reports a for, while or loop expression in the body.
	Loops bool
	// Calls are the names (the last path segment) of the functions and
	// methods the body calls, inside macro arguments too.
	Calls []string
	Stubs []KaniStub
}

// KaniFunction is a function of a Rust file that is not a harness, as the
// Kani rules read it.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type KaniFunction struct {
	Name, Module string
	Line         int
	// TestOnly marks a function compiled only for tests or for Kani.
	TestOnly bool
	Unsafe   bool
	Loops    bool
	Calls    []string
	// Contracts are its Kani contract attributes (see rustContracts).
	Contracts []string
}

// KaniFacts is what a Rust file says about Kani proofs: its harnesses and its
// other functions.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type KaniFacts struct {
	Harnesses []KaniHarness
	Functions []KaniFunction
}

// KaniFactsOf reads the Kani facts of one Rust source file.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-257, REQ-EMG-258, REQ-EMG-259, REQ-EMG-260
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func KaniFactsOf(src []byte) (KaniFacts, error) {
	spec, _ := treeSitterSpec(".rs")
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(spec.Language); err != nil {
		return KaniFacts{}, fmt.Errorf("set parser language for Rust: %w", err)
	}
	tree := parser.Parse(src, nil)
	defer tree.Close()
	var facts KaniFacts
	lines := strings.Split(string(src), "\n")
	walkNodes(tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "function_item" {
			facts.add(n, src, lines)
		}
	})
	return facts, nil
}

// add records one function_item as a harness or a function.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-257, REQ-EMG-258, REQ-EMG-259, REQ-EMG-260
func (f *KaniFacts) add(n *sitter.Node, src []byte, lines []string) {
	name := declarationName(n, src)
	module := rustModulePath(n, src)
	line := int(n.StartPosition().Row) + 1
	body := bodyFacts(n.ChildByFieldName("body"), src)
	kind := rustProofKind(n, src)
	if kind == "" {
		f.Functions = append(f.Functions, KaniFunction{
			Name: name, Module: module, Line: line, Unsafe: rustUnsafeFunction(n),
			TestOnly: rustTestFunction(n, src) || rustInTestScope(n, src) || rustInKaniScope(n, src),
			Loops:    body.loops, Calls: body.calls, Contracts: rustContracts(n, src),
		})
		return
	}
	h := KaniHarness{Name: name, Module: module, Line: line, Kind: kind,
		Asserts: body.asserts, Covers: body.covers, Loops: body.loops, Calls: body.calls}
	for _, a := range rustAttrs(n, src) {
		h.addAttr(a, lines)
	}
	f.Harnesses = append(f.Harnesses, h)
}

// addAttr records what a harness attribute says: its contract target, unwind
// bound or stub.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-258, REQ-EMG-259
func (h *KaniHarness) addAttr(a rustAttr, lines []string) {
	switch a.path {
	case "kani::proof_for_contract":
		h.ContractTarget = strings.Join(strings.Fields(a.args), "")
	case "kani::unwind":
		if bound, err := strconv.Atoi(strings.TrimSpace(a.args)); err == nil && bound > 0 {
			h.Unwind = bound
		}
	case "kani::stub":
		h.Stubs = append([]KaniStub{{Line: a.line, Args: strings.Join(strings.Fields(a.args), " "), Reason: stubReason(lines, a.line)}}, h.Stubs...)
	}
}

// stubReason is the comment that says why a stub is sound: a // comment after
// the attribute on its line, else a // comment line directly above it that is
// no trace marker; "" when there is none.
// TRLC-LINKS: REQ-EMG-259
func stubReason(lines []string, line int) string {
	if line < 1 || line > len(lines) {
		return ""
	}
	if comment := trailingComment(lines[line-1]); comment != "" {
		return comment
	}
	if line < 2 {
		return ""
	}
	return reasonLine(lines[line-2])
}

// trailingComment is the text of a // comment after an attribute on its line.
// TRLC-LINKS: REQ-EMG-259
func trailingComment(text string) string {
	i := strings.Index(text, "//")
	if i <= 0 || !strings.Contains(text[:i], "]") {
		return ""
	}
	return strings.TrimSpace(strings.TrimLeft(text[i+2:], "/!"))
}

// reasonLine is the text of a // comment line that is no trace marker.
// TRLC-LINKS: REQ-EMG-259
func reasonLine(text string) string {
	comment, ok := strings.CutPrefix(strings.TrimSpace(text), "//")
	comment = strings.TrimSpace(strings.TrimLeft(comment, "/!"))
	if !ok || isTraceMarker(comment) {
		return ""
	}
	return comment
}

// isTraceMarker reports whether a comment text is a trace marker line.
// TRLC-LINKS: REQ-EMG-259
func isTraceMarker(comment string) bool {
	for _, marker := range []string{"TRLC-LINKS:", "ENGMODEL-LINKS:", "ENGMODEL-OWNER-UNIT:", "TRACE-ID:", "TRACE-PART-OF:"} {
		if strings.HasPrefix(comment, marker) {
			return true
		}
	}
	return false
}

// rustUnsafeFunction reports whether a function_item is an unsafe fn.
// TRLC-LINKS: REQ-EMG-260
func rustUnsafeFunction(n *sitter.Node) bool {
	return slices.ContainsFunc(namedChildren(n), func(c *sitter.Node) bool {
		return c.Kind() == "function_modifiers" && slices.ContainsFunc(allChildren(c), func(m *sitter.Node) bool { return m.Kind() == "unsafe" })
	})
}

// rustModulePath is the path of the inline mod items around a node, outermost
// first (a::b); empty at the top level of the file.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-255
func rustModulePath(n *sitter.Node, src []byte) string {
	var parts []string
	for cur := n.Parent(); cur != nil; cur = cur.Parent() {
		if cur.Kind() == "mod_item" {
			parts = append([]string{declarationName(cur, src)}, parts...)
		}
	}
	return strings.Join(parts, "::")
}

// kaniBody is what a function body holds for the Kani rules.
type kaniBody struct {
	asserts, covers, loops bool
	calls                  []string
}

// assertionMacros are the macros that check a property.
var assertionMacros = map[string]bool{
	"assert": true, "assert_eq": true, "assert_ne": true,
	"debug_assert": true, "debug_assert_eq": true, "debug_assert_ne": true, "kani::assert": true,
}

// loopKinds are the loop expressions of Rust.
var loopKinds = map[string]bool{"for_expression": true, "while_expression": true, "loop_expression": true}

// bodyFacts reads a function body: its assertions, covers, loops and calls.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258, REQ-EMG-260
func bodyFacts(body *sitter.Node, src []byte) kaniBody {
	var b kaniBody
	if body == nil {
		return b
	}
	seen := map[string]bool{}
	walkNodes(body, func(n *sitter.Node) {
		b.visit(n, src)
		if callee := calleeName(n, src); callee != "" && !seen[callee] {
			seen[callee] = true
			b.calls = append(b.calls, callee)
		}
	})
	return b
}

// visit records a loop, an assertion or a cover.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258
func (b *kaniBody) visit(n *sitter.Node, src []byte) {
	switch {
	case loopKinds[n.Kind()]:
		b.loops = true
	case n.Kind() == "macro_invocation":
		b.addMacro(macroName(n, src))
	case n.Kind() == "call_expression" && pathText(n.ChildByFieldName("function"), src) == "kani::assert":
		b.asserts = true
	}
}

// addMacro records an assertion or cover macro.
// TRLC-LINKS: REQ-EMG-257
func (b *kaniBody) addMacro(name string) {
	switch {
	case assertionMacros[name]:
		b.asserts = true
	case name == "kani::cover" || name == "cover":
		b.covers = true
	}
}

// pathText is the white-space-free text of a node, "" for none.
// TRLC-LINKS: REQ-EMG-257
func pathText(n *sitter.Node, src []byte) string {
	if n == nil {
		return ""
	}
	return strings.Join(strings.Fields(n.Utf8Text(src)), "")
}

// macroName is the path of a macro invocation without the !.
// TRLC-LINKS: REQ-EMG-257
func macroName(n *sitter.Node, src []byte) string {
	return pathText(n.ChildByFieldName("macro"), src)
}

// calleeName is the called name when n is a call: the last segment of the
// function path of a call_expression (the method of a method call), or an
// identifier directly followed by a parenthesised token tree inside a macro's
// arguments; kani::assert counts as an assertion, not a call.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258, REQ-EMG-260
func calleeName(n *sitter.Node, src []byte) string {
	switch n.Kind() {
	case "call_expression":
		return lastSegment(n.ChildByFieldName("function"), src)
	case "identifier":
		if inTokenTree(n) && beforeArguments(n, src) {
			return n.Utf8Text(src)
		}
	}
	return ""
}

// inTokenTree reports whether a node sits in a macro's token tree.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258, REQ-EMG-260
func inTokenTree(n *sitter.Node) bool {
	parent := n.Parent()
	return parent != nil && parent.Kind() == "token_tree"
}

// beforeArguments reports whether a parenthesised token tree follows a node.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258, REQ-EMG-260
func beforeArguments(n *sitter.Node, src []byte) bool {
	next := n.NextSibling()
	return next != nil && next.Kind() == "token_tree" && strings.HasPrefix(next.Utf8Text(src), "(")
}

// lastSegment is the last name of a call's function: a path's last segment, a
// method name, or the identifier itself; "" for anything else.
// TRLC-LINKS: REQ-EMG-257, REQ-EMG-258, REQ-EMG-260
func lastSegment(fn *sitter.Node, src []byte) string {
	if fn == nil {
		return ""
	}
	switch fn.Kind() {
	case "identifier":
		return fn.Utf8Text(src)
	case "scoped_identifier":
		return lastSegment(fn.ChildByFieldName("name"), src)
	case "field_expression":
		return lastSegment(fn.ChildByFieldName("field"), src)
	case "field_identifier":
		return fn.Utf8Text(src)
	case "generic_function":
		return lastSegment(fn.ChildByFieldName("function"), src)
	}
	return ""
}

// walkNodes calls visit for n and every named node below it, in source order.
// TRLC-LINKS: REQ-EMG-252
func walkNodes(n *sitter.Node, visit func(*sitter.Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, child := range namedChildren(n) {
		walkNodes(child, visit)
	}
}

// allChildren returns every child of n, named or not.
// TRLC-LINKS: REQ-EMG-260
func allChildren(n *sitter.Node) []*sitter.Node {
	count := n.ChildCount()
	out := make([]*sitter.Node, 0, count)
	for i := uint(0); i < count; i++ {
		if child := n.Child(i); child != nil {
			out = append(out, child)
		}
	}
	return out
}
