// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package kicad

import (
	"errors"
	"fmt"
	"strings"
)

// Expr is one node of a KiCad s-expression file: an atom (a symbol or a
// quoted string) or a list, whose first atom is its head ((symbol ...),
// (property "Reference" "R1" ...)). Line is the 1-based line it starts on.
type Expr struct {
	Atom   string
	IsList bool
	List   []*Expr
	Line   int
}

// MaxExprDepth is the deepest list nesting the parser accepts and
// MaxExprNodes the most nodes of one file: a crafted file cannot exhaust
// the stack or the memory of a scan.
const (
	MaxExprDepth = 256
	MaxExprNodes = 4 << 20
)

// errUnbalanced is the error of a file whose parentheses do not balance.
var errUnbalanced = errors.New("unbalanced parentheses")

// Head is the first atom of a list, "" for an atom or an empty list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) Head() string {
	if e == nil || !e.IsList || len(e.List) == 0 {
		return ""
	}
	return e.List[0].Atom
}

// Arg is the atom at position i of a list (0 is the head), "" when there is
// none or it is a list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) Arg(i int) string {
	if e == nil || i >= len(e.List) || e.List[i].IsList {
		return ""
	}
	return e.List[i].Atom
}

// All returns the child lists with the head name, in order.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) All(name string) []*Expr {
	var out []*Expr
	if e == nil {
		return nil
	}
	for _, c := range e.List {
		if c.Head() == name {
			out = append(out, c)
		}
	}
	return out
}

// First returns the first child list with the head name, or nil.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) First(name string) *Expr {
	if all := e.All(name); len(all) > 0 {
		return all[0]
	}
	return nil
}

// Value is the first argument of the first child list with the head name:
// (uuid "x") gives x.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) Value(name string) string {
	return e.First(name).Arg(1)
}

// Properties are the (property "Name" "Value" ...) children of a list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (e *Expr) Properties() map[string]string {
	props := map[string]string{}
	for _, p := range e.All("property") {
		if name := p.Arg(1); name != "" {
			props[name] = p.Arg(2)
		}
	}
	return props
}

// parser is the state of one Parse: the open lists, the line and the node
// count.
type parser struct {
	src   string
	pos   int
	line  int
	stack []*Expr
	nodes int
	top   *Expr
}

// Parse reads one s-expression document: a single top-level list, with
// nothing but white space after it. It is iterative and bounded by
// MaxExprDepth and MaxExprNodes.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func Parse(src string) (*Expr, error) {
	p := &parser{src: src, line: 1}
	for p.top == nil && p.pos < len(p.src) {
		if err := p.step(); err != nil {
			return nil, fmt.Errorf("line %d: %w", p.line, err)
		}
	}
	if p.top == nil || strings.TrimSpace(p.src[p.pos:]) != "" {
		return nil, fmt.Errorf("line %d: %w", p.line, errUnbalanced)
	}
	return p.top, nil
}

// step consumes one token.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) step() error {
	switch c := p.src[p.pos]; c {
	case '\n', ' ', '\t', '\r':
		if c == '\n' {
			p.line++
		}
		p.pos++
		return nil
	case '(':
		return p.open()
	case ')':
		return p.close()
	case '"':
		return p.quoted()
	}
	return p.bare()
}

// open starts a list.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) open() error {
	if len(p.stack) >= MaxExprDepth {
		return fmt.Errorf("lists nested deeper than %d", MaxExprDepth)
	}
	list := &Expr{IsList: true, Line: p.line}
	if err := p.add(list); err != nil {
		return err
	}
	p.stack = append(p.stack, list)
	p.pos++
	return nil
}

// close ends the innermost list; closing the outermost one ends the parse.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) close() error {
	if len(p.stack) == 0 {
		return errUnbalanced
	}
	done := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]
	p.pos++
	if len(p.stack) == 0 {
		p.top = done
	}
	return nil
}

// add appends a node to the innermost open list, counting it.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) add(e *Expr) error {
	p.nodes++
	if p.nodes > MaxExprNodes {
		return fmt.Errorf("more than %d nodes", MaxExprNodes)
	}
	if n := len(p.stack); n > 0 {
		p.stack[n-1].List = append(p.stack[n-1].List, e)
		return nil
	}
	if e.IsList {
		return nil
	}
	return fmt.Errorf("atom %q outside a list", e.Atom)
}

// quoted reads a quoted string with its backslash escapes.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) quoted() error {
	var b strings.Builder
	line := p.line
	for i := p.pos + 1; i < len(p.src); i++ {
		switch c := p.src[i]; c {
		case '"':
			p.pos = i + 1
			return p.add(&Expr{Atom: b.String(), Line: line})
		case '\\':
			i++
			b.WriteByte(unescape(p.src, i))
		default:
			p.countLine(c)
			b.WriteByte(c)
		}
	}
	return errors.New("unterminated string")
}

// countLine advances the line count over a newline inside a string.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) countLine(c byte) {
	if c == '\n' {
		p.line++
	}
}

// unescape is the byte an escape stands for: \n is a newline, any other
// escaped byte stands for itself.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unescape(src string, i int) byte {
	if i >= len(src) {
		return '\\'
	}
	if src[i] == 'n' {
		return '\n'
	}
	return src[i]
}

// bare reads an unquoted atom up to a delimiter.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (p *parser) bare() error {
	end := p.pos
	for end < len(p.src) && !strings.ContainsRune(" \t\r\n()\"", rune(p.src[end])) {
		end++
	}
	atom := p.src[p.pos:end]
	p.pos = end
	return p.add(&Expr{Atom: atom, Line: p.line})
}
