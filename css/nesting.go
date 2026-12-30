package css

import (
	"strings"

	"github.com/lantervale/ember/internal/selectors"
)

// nesting is the style rule, or the @scope rule, that the rules being
// read stand in.
type nesting struct {
	// sels are the rule's selectors, which its declarations after a
	// nested rule take, and written the list as read, which & stands for.
	sels    []Selector
	written []Component
	// scoped is set in an @scope rule's block: & is :where(:scope) there,
	// and a selector naming :scope is not relative.
	scoped bool
	// defaulted is set where the sheet has a default namespace, which says of the element & is, too.
	defaulted bool
}

// inScope is the nesting of an @scope rule's block: its declarations
// apply to the scope's root, weighing nothing.
func inScope(names *namespaces) *nesting {
	written := []Component{{Token: Token{Kind: Colon, Text: ":"}},
		{Token: Token{Kind: Function, Text: "where"}, Args: scopeClass(Pos{})}}
	sels, _ := undeclared().parseSelectors(written)
	return &nesting{sels: sels, written: written, scoped: true, defaulted: names.ofDefault() != nil}
}

// resolve is the selector list of a rule nested in n as CSS Nesting
// reads it: a selector without & is relative, after & and a descendant
// combinator or the combinator it begins with, and & stands for the
// rule it is nested in, as :is() would. Outside any rule (n nil), & is
// :scope.
func (n *nesting) resolve(prelude []Component) []Component {
	if n == nil && !holdsAmpersand(prelude) {
		return prelude
	}
	return n.substitute(n.relative(prelude, n.implied()...))
}

// implied is the & before a selector that has none. It is of any namespace: the default says nothing
// of it, as it does of one that is written.
func (n *nesting) implied() []Component {
	ampersand := delimiter("&")
	if n == nil || !n.defaulted {
		return []Component{ampersand}
	}

	return []Component{delimiter("*"), delimiter("|"), delimiter("*"), ampersand}
}

// relative is prelude as a nested rule's selector list is read: lead, an &,
// and a space before each selector without an & (one naming :scope in
// an @scope rule apart) and before each that begins with a combinator,
// as CSSOM writes it.
func (n *nesting) relative(prelude []Component, lead ...Component) []Component {
	var out []Component
	for i, part := range splitOn(prelude, func(c Component) bool { return c.Kind == Comma }) {
		if i > 0 {
			out = append(out, Component{Token: Token{Kind: Comma, Text: ","}})
		}
		part = trim(part)
		// Outside any rule (n nil) a part gets no &: one without stays as
		// it is, beside one with & as :scope.
		implicit := n != nil && len(part) > 0 &&
			(!holdsAmpersand(part) && (!n.scoped || !holdsScope(part)) || combinatorStarts(part[0]))
		if implicit {
			before := make([]Component, 0, len(lead)+1+len(part))
			for _, c := range lead {
				c.Pos = part[0].Pos
				before = append(before, c)
			}
			before = append(before, Component{Token: Token{Kind: Whitespace, Text: " "}})
			part = append(before, part...)
		}
		out = append(out, part...)
	}
	return out
}

// substitute puts what & stands for in its place in cs, in functions'
// arguments too.
func (n *nesting) substitute(cs []Component) []Component {
	out := make([]Component, 0, len(cs))
	for i, c := range cs {
		switch {
		case c.Kind == Delim && c.Text == "&":
			out = append(out, n.ampersand(c.Pos, i == 0 || compoundStarts(cs[i-1]))...)
		case c.Kind == Function:
			c.Args = n.substitute(c.Args)
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// ampersand is what & stands for at pos, first in its compound when
// first: the rule's own compound where :is() of it matches the same
// with the same weight, :is() of its list otherwise.
func (n *nesting) ampersand(pos Pos, first bool) []Component {
	switch {
	case n == nil:
		return scopeClass(pos)
	case n.scoped:
		return n.written
	case n.inline(first):
		return n.written
	}
	return []Component{{Token: Token{Kind: Colon, Text: ":", Pos: pos}},
		{Token: Token{Kind: Function, Text: "is", Pos: pos}, Args: n.written}}
}

// inline reports whether the rule's selector can stand for & as
// written: one compound, of no pseudo-element, and of no type unless &
// begins its compound.
func (n *nesting) inline(first bool) bool {
	if len(n.sels) != 1 || n.defaulted {
		return false
	}
	s := n.sels[0]
	if len(s.Compounds()) != 1 || s.PseudoElement() != "" || selectors.WhileInactive(s) || selectors.PartStates(s) != 0 {
		return false
	}
	typed := len(n.written) > 0 && (n.written[0].Kind == Ident || n.written[0].Kind == Delim && n.written[0].Text == "*")
	return first || !typed
}

// scopeClass is :scope, written at pos.
func scopeClass(pos Pos) []Component {
	return []Component{{Token: Token{Kind: Colon, Text: ":", Pos: pos}},
		{Token: Token{Kind: Ident, Text: kwScope, Pos: pos}}}
}

// combinatorStarts reports whether c is a combinator: >, + or ~.
func combinatorStarts(c Component) bool {
	return c.Kind == Delim && (c.Text == ">" || c.Text == "+" || c.Text == "~")
}

// compoundStarts reports whether a compound begins after c: c is white
// space or a combinator.
func compoundStarts(c Component) bool {
	return c.Kind == Whitespace || c.Kind == Delim && (c.Text == ">" || c.Text == "+" || c.Text == "~")
}

// holdsAmpersand reports whether cs has an &, in a function's arguments
// too.
func holdsAmpersand(cs []Component) bool {
	for _, c := range cs {
		if c.Kind == Delim && c.Text == "&" || c.Kind == Function && holdsAmpersand(c.Args) {
			return true
		}
	}
	return false
}

// holdsScope reports whether cs names :scope, in a function's arguments
// too.
func holdsScope(cs []Component) bool {
	for i, c := range cs {
		if c.Kind == Colon && i+1 < len(cs) && cs[i+1].Kind == Ident && strings.EqualFold(cs[i+1].Text, kwScope) ||
			c.Kind == Function && holdsScope(c.Args) {
			return true
		}
	}
	return false
}
