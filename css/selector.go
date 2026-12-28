package css

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

// Selector is a complex selector, and Specificity its weight: the engine's own.
type (
	Selector    = selectors.Selector
	Specificity = selectors.Specificity
)

// selectorWritten is s as CSSOM writes it: each compound as its parts were
// written, but for a universal selector alone before a pseudo-element, which is
// left out, as the one before another simple selector is.
func selectorWritten(s Selector) string {
	text := compoundsWritten(s, 0)
	if s.PseudoElement() != "" && compoundWritten(*selectors.SubjectCompound(s)) == "*" {
		text = strings.TrimSuffix(text, "*")
	}

	return text + selectors.Ending(s)
}

// compoundsWritten are the compounds of s from the one at first on.
func compoundsWritten(s Selector, first int) string {
	var b strings.Builder
	for i := first; i < len(s.Compounds()); i++ {
		if i > first {
			b.WriteString(s.Combinators()[i-1].String())
		}
		b.WriteString(compoundWritten(s.Compounds()[i]))
	}

	return b.String()
}

// compoundWritten is c as its parts were written, or from its parts when it was
// built in Go.
func compoundWritten(c selectors.Compound) string {
	if written := c.Written(); written != "" {
		return written
	}

	return c.String()
}

// typeNamespace is how many components of cs the namespace before a type
// selector takes: *| names any namespace, and | none, which no element of
// ui is of; a prefix ui reads no @namespace for. The error, unmatched,
// is for a selector matching nothing.
func typeNamespace(cs []Component) (int, *SelectorError) {
	bar := func(i int) bool { return i < len(cs) && cs[i].Kind == Delim && cs[i].Text == "|" }
	named := func(i int) bool {
		return i < len(cs) && (cs[i].Kind == Ident || cs[i].Kind == Delim && cs[i].Text == "*")
	}
	nothing := func(at Component, why string) *SelectorError {
		err := selErr(at, "%s", why)
		err.unmatched = true
		return err
	}
	switch {
	case len(cs) > 0 && cs[0].Kind == Delim && cs[0].Text == "*" && bar(1) && named(2):
		return 2, nil
	case bar(0) && named(1):
		return 1, nothing(cs[0], "no element of ui is of no namespace")
	case len(cs) > 0 && cs[0].Kind == Ident && bar(1) && named(2):
		return 2, nothing(cs[0], "ui reads no @namespace: "+cs[0].Text+"| matches nothing")
	}
	return 0, nil
}

// headingLevels reads the levels :heading() was given: integers,
// separated by commas.
func headingLevels(args []Component) ([]int, bool) {
	var levels []int
	for _, part := range splitOn(args, func(c Component) bool { return c.Kind == Comma }) {
		part = trim(part)
		if len(part) != 1 || part[0].Kind != Number || !part[0].Int {
			return nil, false
		}
		levels = append(levels, int(part[0].Num))
	}
	return levels, len(levels) > 0
}

// ParseSelectors reads a selector list such as "nav > .item:hover, #main".
func ParseSelectors(src string) ([]Selector, error) {
	p := parser{toks: Tokenize(src)}
	var cs []Component
	for p.peek().Kind != EOF {
		cs = append(cs, p.component())
	}
	sels, err := parseSelectors(cs)
	if err != nil {
		return nil, err
	}
	return sels, nil
}

// SelectorError is a selector outside the subset or badly written.
type SelectorError struct {
	Pos Pos
	Msg string
	// unmatched is a selector naming an element ui has none of: read by a
	// browser, it matches nothing here.
	unmatched bool
}

func (e *SelectorError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Col, e.Msg)
}

func selErr(c Component, format string, args ...any) *SelectorError {
	return &SelectorError{Pos: c.Pos, Msg: fmt.Sprintf(format, args...)}
}

func parseSelectors(cs []Component) ([]Selector, *SelectorError) {
	var out []Selector
	start := 0
	for i := 0; i <= len(cs); i++ {
		if i < len(cs) && cs[i].Kind != Comma {
			continue
		}
		part := trim(cs[start:i])
		if len(part) == 0 {
			at := Component{Token: Token{Pos: Pos{Line: 1, Col: 1}}}
			switch {
			case i < len(cs):
				at = cs[i]
			case start > 0:
				at = cs[start-1]
			}
			return nil, selErr(at, "empty selector")
		}
		s, err := parseComplex(part)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		start = i + 1
	}
	return out, nil
}

// matched are the selectors of a list a browser's sheet keeps: those
// naming a namespace ui reads no @namespace for match nothing and go
// without a word, as the vendors' parts do.
func matched(cs []Component) []Component {
	var out []Component
	for _, part := range splitOn(cs, func(c Component) bool { return c.Kind == Comma }) {
		if sel := trim(part); len(sel) > 0 {
			if _, err := parseComplex(sel); err != nil && err.unmatched {
				continue
			}
		}
		if out != nil {
			out = append(out, Component{Token: Token{Kind: Comma, Text: ","}})
		}
		out = append(slices.Grow(out, len(part)), part...)
	}
	return out
}

// takeLooks is cs without the user agent's pseudo-classes of a control's look, which s
// takes.
func takeLooks(s *selectors.Complex, cs []Component) []Component {
	cs, s.Native = nativeOf(cs)
	cs, s.Plain = plainOf(cs)
	cs, s.BaseSelect = baseSelectOf(cs)

	return cs
}

func parseComplex(cs []Component) (Selector, *SelectorError) {
	var s selectors.Complex
	cs = takeLooks(&s, cs)
	cs, s.PartTail = partTailOf(cs)
	cs, s.Parts = partStatesOf(cs)
	cs, s.Inactive = windowInactive(cs)
	s.Inactive = s.Inactive || s.Parts&selectors.PartWindowInactive != 0
	s.Parts &^= selectors.PartWindowInactive
	cs, err := takePseudoElement(&s, cs)
	if err != nil {
		return Selector{}, err
	}
	i := 0
	var unknown *SelectorError
	for {
		c, read, bad := parseCompound(cs[i:])
		switch {
		case bad != nil && !bad.unmatched:
			return Selector{}, bad
		case bad != nil && unknown == nil:
			unknown = bad
		}
		s.Compounds = append(s.Compounds, c)
		i += read
		sawSpace := false
		for i < len(cs) && cs[i].Kind == Whitespace {
			sawSpace = true
			i++
		}
		if i == len(cs) {
			break
		}
		comb := selectors.Descendant
		if t := cs[i]; t.Kind == Delim {
			switch t.Text {
			case ">":
				comb = selectors.Child
				i++
			case "+":
				comb = selectors.Next
				i++
			case "~":
				comb = selectors.Later
				i++
			}
		}
		if comb == selectors.Descendant && !sawSpace {
			return Selector{}, selErr(cs[i], "unexpected %q in selector", cs[i].String())
		}
		for i < len(cs) && cs[i].Kind == Whitespace {
			i++
		}
		if i == len(cs) {
			return Selector{}, selErr(cs[i-1], "selector ends with a combinator")
		}
		s.Combinators = append(s.Combinators, comb)
	}
	if unknown != nil {
		return Selector{}, unknown
	}
	return selectors.NewSelector(s), nil
}

// takePseudoElement moves a trailing pseudo-element of cs onto s and
// returns what stands before it, a universal selector in its place when
// nothing does.
func takePseudoElement(s *selectors.Complex, cs []Component) ([]Component, *SelectorError) {
	name, n, err := pseudoElementAt(cs)
	if err != nil || n == 0 {
		return cs, err
	}
	s.PseudoElement = name
	if last := cs[len(cs)-1]; last.Kind == Function {
		s.PseudoArguments = selectorText(trim(last.Args))
	}
	cs = cs[:len(cs)-n]
	if len(cs) == 0 || cs[len(cs)-1].Kind == Whitespace || cs[len(cs)-1].Kind == Delim && cs[len(cs)-1].Text != "*" {
		cs = append(slices.Clip(cs), Component{Token: Token{Kind: Delim, Text: "*", Pos: cs0Pos(cs)}})
	}
	return cs, nil
}

func cs0Pos(cs []Component) Pos {
	if len(cs) > 0 {
		return cs[len(cs)-1].Pos
	}
	return Pos{Line: 1, Col: 1}
}

// parseCompound reads the compound cs starts with and how many of its
// components it takes. One naming an element ui has none of is read to
// its end all the same, and then is unmatched: anything else wrong in it
// is the error.
func parseCompound(cs []Component) (selectors.Compound, int, *SelectorError) {
	none := selectors.Compound{}
	var c selectors.Parts
	written := slices.Clone(cs)
	typeEnd, universal, unknown := typeSelector(&c, cs)
	if unknown != nil && !unknown.unmatched {
		return none, 0, unknown
	}
	i := typeEnd
	for i < len(cs) {
		t := cs[i]
		switch {
		case t.Kind == Hash && t.HasID:
			c.IDs = append(c.IDs, t.Text)
			i++
		case t.Kind == Delim && t.Text == ".":
			if i+1 >= len(cs) || cs[i+1].Kind != Ident {
				return none, 0, selErr(t, "expected a class name after '.'")
			}
			c.Classes = append(c.Classes, cs[i+1].Text)
			i += 2
		case t.Kind == Colon:
			p, n, err := parsePseudo(cs[i:])
			if err != nil {
				return none, 0, err
			}
			written[i+1] = pseudoWritten(cs[i+1], p)
			c.PseudoClasses = append(c.PseudoClasses, p)
			i += n
		case t.Kind == LBracket:
			a, err := parseAttr(t)
			if err != nil && !err.unmatched {
				return none, 0, err
			}
			unknown = cmp.Or(unknown, err)
			c.Attributes = append(c.Attributes, a)
			written[i] = attrWritten(t, a)
			i++
		case t.Kind == Delim && t.Text == "&":
			c.Nesting = true
			i++
		case t.Kind == Ident || t.Kind == Delim && t.Text == "*":
			return none, 0, selErr(t, "a type selector must come first in a compound")
		default:
			if i == 0 {
				return none, 0, selErr(t, "unexpected %q in selector", t.String())
			}
			c.Written = compoundText(written[:i], typeEnd, universal)
			return selectors.NewCompound(c), i, unknown
		}
	}
	c.Written = compoundText(written[:i], typeEnd, universal)
	return selectors.NewCompound(c), i, unknown
}

// typeSelector reads the type selector cs starts with, its namespace
// too, into c: where it ends, whether it is the universal selector, and
// the error for an element ui has none of, unmatched, or a namespace
// without a name after it.
func typeSelector(c *selectors.Parts, cs []Component) (int, bool, *SelectorError) {
	i, unknown := typeNamespace(cs)
	if i >= len(cs) {
		return i, false, unknown
	}
	switch t := cs[i]; {
	case t.Kind == Ident:
		c.Type = t.Text
		return i + 1, false, unknown
	case t.Kind == Delim && t.Text == "*":
		return i + 1, true, unknown
	case t.Kind == Delim && t.Text == "|":
		return 0, false, selErr(t, "a namespace without a name after it")
	}
	return i, false, unknown
}

// attrWritten is the attribute selector b, read as a, as CSSOM writes
// it: its name, its matcher and its value in double quotes, then its
// flag; one of no namespace, [|att], is written without the bar, one of
// any namespace, [*|att], with its star.
func attrWritten(b Component, a selectors.Attribute) Component {
	text := strings.TrimSuffix(strings.TrimPrefix(a.String(), "["), "]")
	if anyNamespace(trim(b.Args)) {
		text = "*|" + text
	}
	b.Args = []Component{{Token: Token{Kind: Delim, Text: text}}}
	return b
}

// anyNamespace reports whether the attribute selector's parts v start
// with *|, the namespace prefix matching any.
func anyNamespace(v []Component) bool {
	if len(v) < 3 {
		return false
	}
	star := v[0].Kind == Delim && v[0].Text == "*"
	bar := v[1].Kind == Delim && v[1].Text == "|"
	return star && bar
}

// compoundText is a compound as CSSOM writes it from its parts, written,
// whose type selector ends at typeEnd: a universal one is left out
// before other simple selectors, *|* and * alike.
func compoundText(written []Component, typeEnd int, universal bool) string {
	if universal && typeEnd < len(written) {
		return selectorText(written[typeEnd:])
	}
	return selectorText(written)
}

// selectorText writes the parts of a selector as CSSOM serializes them:
// each identifier escaped as needed, a function's or a bracket's
// arguments without the spaces around them, one space for a run of them.
func selectorText(cs []Component) string {
	var b strings.Builder
	for _, c := range cs {
		switch c.Kind {
		case Ident:
			b.WriteString(selectors.Identifier(c.Text))
		case Hash:
			b.WriteString("#" + selectors.Identifier(c.Text))
		case Function:
			b.WriteString(c.Text + "(" + selectorText(trim(c.Args)) + ")")
		case LBracket:
			b.WriteString("[" + selectorText(trim(c.Args)) + "]")
		case LParen:
			b.WriteString("(" + selectorText(trim(c.Args)) + ")")
		case EOF, AtKeyword, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace,
			CDO, CDC, Colon, Semicolon, Comma, LBrace, RBracket, RParen, RBrace:
			b.WriteString(c.String())
		}
	}
	return b.String()
}

// isNth reports whether kind is :nth-child() or one of its kin.
func isNth(kind selectors.PseudoKind) bool {
	for _, k := range nthKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// pseudoWritten is what follows the colon of the pseudo-class p, read
// from after, as a selector is written back: as written but for
// :nth-child() and its kin.
func pseudoWritten(after Component, p selectors.PseudoClass) Component {
	switch {
	case isNth(p.Kind()):
		return nthWritten(after, p)
	case after.Kind == Function && listsSelectors(p.Kind()):
		return listWritten(after, p)
	}
	return after
}

// listsSelectors reports whether kind is a pseudo-class given selectors,
// which CSSOM writes from them: :is(), :where(), :not() and :has().
func listsSelectors(kind selectors.PseudoKind) bool {
	return kind == selectors.KindIs || kind == selectors.KindWhere ||
		kind == selectors.KindNot || kind == selectors.KindHas
}

// listWritten is the function fn of :is() or its kin as a selector is
// written back: its name in lower case, its selectors each written and
// joined by ", "; :has()'s relative selectors without their scope.
func listWritten(fn Component, p selectors.PseudoClass) Component {
	forgiving := p.Kind() == selectors.KindIs || p.Kind() == selectors.KindWhere
	written := make([]string, len(p.Selectors()))
	for i, sel := range p.Selectors() {
		if p.Kind() == selectors.KindHas {
			written[i] = relativeText(sel)
		} else {
			written[i] = selectorWritten(sel)
		}
	}
	if forgiving {
		written = forgivingText(fn.Args)
	}
	argument := Component{Token: Token{Kind: Delim, Text: strings.Join(written, ", ")}}
	fn.Text = asciiLower(fn.Text)
	fn.Args = []Component{argument}
	return fn
}

// forgivingText writes each argument of a forgiving :is() or :where(): a
// selector ui reads as it writes itself, one it does not as it was
// written, as Chrome keeps it.
func forgivingText(args []Component) []string {
	var written []string
	for _, part := range splitOn(args, func(c Component) bool { return c.Kind == Comma }) {
		part = trim(part)
		if len(part) == 0 {
			written = append(written, "")
			continue
		}
		s, err := parseComplex(part)
		if err == nil && s.PseudoElement() == "" {
			written = append(written, selectorWritten(s))
		} else {
			written = append(written, selectorText(part))
		}
	}
	return written
}

// relativeText is a relative selector of :has() as CSSOM writes it: its
// leading combinator, then the selector after its scope, "> a" for
// "> a" and "a" for a descendant.
func relativeText(sel Selector) string {
	rest := compoundsWritten(sel, 1)
	lead := strings.TrimSpace(sel.Combinators()[0].String())
	if lead == "" {
		return rest
	}
	return lead + " " + rest
}

// nthWritten is the function fn of :nth-child() or its kin as a selector
// is written back: its name in lower case, its argument in the shortest
// form of p's A and B, and the selectors it counts by.
func nthWritten(fn Component, p selectors.PseudoClass) Component {
	text := selectors.AnPlusB(p.Places())
	if len(p.Selectors()) > 0 {
		among := make([]string, len(p.Selectors()))
		for i, sel := range p.Selectors() {
			among[i] = selectorWritten(sel)
		}
		text += " of " + strings.Join(among, ", ")
	}

	argument := Component{Token: Token{Kind: Delim, Text: text}}
	fn.Text = asciiLower(fn.Text)
	fn.Args = []Component{argument}
	return fn
}

func parsePseudo(cs []Component) (selectors.PseudoClass, int, *SelectorError) {
	if len(cs) < 2 {
		return selectors.PseudoClass{}, 0, selErr(cs[0], "expected a pseudo-class after ':'")
	}
	t := cs[1]
	switch t.Kind {
	case Colon:
		if len(cs) > 2 && (cs[2].Kind == Ident || cs[2].Kind == Function) {
			name := asciiLower(cs[2].Text)
			if _, ok := properties.PseudoElements[name]; ok {
				why := "::%s must end its selector: nothing may follow a pseudo-element"
				return selectors.PseudoClass{}, 0, selErr(t, why, name)
			}
			return selectors.PseudoClass{}, 0, selErr(t, "unknown pseudo-element ::%s", name)
		}
		return selectors.PseudoClass{}, 0, selErr(t, "expected a pseudo-element after '::'")
	case Ident:
		return pseudoClass(t)
	case Function:
		return pseudoFunction(t)
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
		Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return selectors.PseudoClass{}, 0, selErr(t, "expected a pseudo-class after ':'")
}

// pseudoClass reads the pseudo-class a name after ':' is.
func pseudoClass(t Component) (selectors.PseudoClass, int, *SelectorError) {
	name := asciiLower(t.Text)
	if properties.PseudoElements[name].Legacy {
		return selectors.PseudoClass{}, 0, selErr(t, ":%s must end its selector: nothing may follow a pseudo-element", name)
	}
	if st, ok := selectors.StateNamed(name); ok {
		return selectors.InState(st), 2, nil
	}
	switch name {
	case "first-child":
		return selectors.Pseudo(selectors.KindFirstChild), 2, nil
	case "last-child":
		return selectors.Pseudo(selectors.KindLastChild), 2, nil
	case "root":
		return selectors.Pseudo(selectors.KindRoot), 2, nil
	case kwScope:
		return selectors.ScopeElement(), 2, nil
	case "link", classAnyLink:
		return selectors.Pseudo(selectors.KindLink), 2, nil
	case "visited":
		return selectors.Pseudo(selectors.KindVisited), 2, nil
	case "enabled":
		return selectors.Pseudo(selectors.KindEnabled), 2, nil
	case "only-child":
		return selectors.Pseudo(selectors.KindOnlyChild), 2, nil
	case "first-of-type":
		return selectors.Pseudo(selectors.KindFirstOfType), 2, nil
	case "last-of-type":
		return selectors.Pseudo(selectors.KindLastOfType), 2, nil
	case "only-of-type":
		return selectors.Pseudo(selectors.KindOnlyOfType), 2, nil
	case "read-only":
		return selectors.Pseudo(selectors.KindReadOnly), 2, nil
	case "read-write":
		return selectors.Pseudo(selectors.KindReadWrite), 2, nil
	case "indeterminate":
		return selectors.Pseudo(selectors.KindIndeterminate), 2, nil
	case "required":
		return selectors.Pseudo(selectors.KindRequired), 2, nil
	case "optional":
		return selectors.Pseudo(selectors.KindOptional), 2, nil
	case selectors.ListBoxClass:
		return selectors.Pseudo(selectors.KindListBox), 2, nil
	case "heading":
		return selectors.Pseudo(selectors.KindHeading), 2, nil
	case "autofill", "-webkit-autofill", "window-inactive":
		// matching nothing: no field is filled in, and an element is never
		// inactive, only its ::selection
		return selectors.Pseudo(selectors.KindVisited), 2, nil
	case hostClass, hasSlottedClass:
		// matching nothing: ui has no shadow trees, so no host and no slot
		return selectors.Pseudo(selectors.KindShadow), 2, nil
	}
	return selectors.PseudoClass{}, 0, selErr(t, "the :%s pseudo-class is not supported", name)
}

// The pseudo-classes of custom states and shadow trees.
const (
	stateClass       = "state"
	hostClass        = "host"
	hostContextClass = "host-context"
	hasSlottedClass  = "has-slotted"
)

// shadowPseudo reads :state(), :host(), :host-context() and
// :has-slotted(), the pseudo-classes of custom states and shadow trees:
// read as a browser reads them, since a page's sheet names them, they
// match nothing, ui having neither. :state() takes one identifier,
// :host() and :host-context() one compound selector, :has-slotted() a
// list of them.
func shadowPseudo(t Component, name string) (selectors.PseudoClass, int, *SelectorError) {
	args := trim(t.Args)
	if len(args) == 0 {
		return selectors.PseudoClass{}, 0, selErr(t, ":%s() is empty", name)
	}
	if name == stateClass {
		if len(args) != 1 || args[0].Kind != Ident {
			return selectors.PseudoClass{}, 0, selErr(t, ":state() takes one identifier")
		}
		return selectors.Pseudo(selectors.KindVisited), 2, nil
	}
	sels, err := parseSelectors(args)
	if err != nil && !err.unmatched {
		return selectors.PseudoClass{}, 0, err
	}
	single := name != hasSlottedClass
	if single && len(sels) != 1 {
		return selectors.PseudoClass{}, 0, selErr(t, ":%s() takes one compound selector", name)
	}
	for _, sel := range sels {
		if sel.PseudoElement() != "" || len(sel.Compounds()) != 1 || single && !compoundWithin(sel.Compounds()[0]) {
			return selectors.PseudoClass{}, 0, selErr(t, ":%s() takes compound selectors", name)
		}
	}
	return selectors.Pseudo(selectors.KindShadow), 2, nil
}

// compoundWithin reports whether the pseudo-classes of c hold compound
// selectors alone, as :host()'s argument must: a forgiving :is() or
// :where() may hold a complex one, which it drops, a :not() may not.
func compoundWithin(c selectors.Compound) bool {
	for _, p := range selectors.PseudoClasses(&c) {
		if p.Kind() == selectors.KindIs || p.Kind() == selectors.KindWhere {
			continue
		}
		for _, sel := range p.Selectors() {
			if len(sel.Compounds()) != 1 || !compoundWithin(sel.Compounds()[0]) {
				return false
			}
		}
	}
	return true
}

// pseudoFunction reads the pseudo-class a function after ':' is.
func pseudoFunction(t Component) (selectors.PseudoClass, int, *SelectorError) {
	name := asciiLower(t.Text)
	if kind, counts := nthKinds[name]; counts {
		p, err := nthFunction(t, kind)

		return p, 2, err
	}
	switch name {
	case "is":
		return selectors.Holding(selectors.KindIs, forgiving(t.Args)), 2, nil
	case "where":
		return selectors.Holding(selectors.KindWhere, forgiving(t.Args)), 2, nil
	case "has":
		rels, err := relatives(t)
		return selectors.Holding(selectors.KindHas, rels), 2, err
	case "lang":
		if v := trim(t.Args); len(v) == 1 && v[0].Kind == Ident {
			return selectors.InLanguage(v[0].Text), 2, nil
		}
		return selectors.PseudoClass{}, 0, selErr(t, ":lang() takes one language range, as an identifier")
	case "dir":
		if v := trim(t.Args); len(v) == 1 && v[0].Kind == Ident {
			return selectors.InDirection(v[0].Text), 2, nil
		}
		return selectors.PseudoClass{}, 0, selErr(t, ":dir() takes ltr or rtl")
	case "heading":
		levels, ok := headingLevels(t.Args)
		if !ok {
			return selectors.PseudoClass{}, 0, selErr(t, ":heading() takes integers, separated by commas")
		}
		return selectors.OfLevels(levels), 2, nil
	case stateClass, hostClass, hostContextClass, hasSlottedClass:
		return shadowPseudo(t, name)
	case "not":
	default:
		return selectors.PseudoClass{}, 0, selErr(t, "the :%s() pseudo-class is not supported", name)
	}
	if len(trim(t.Args)) == 0 {
		return selectors.PseudoClass{}, 0, selErr(t, ":not() is empty")
	}
	sels, err := parseSelectors(t.Args)
	if err != nil {
		err.unmatched = false
		return selectors.PseudoClass{}, 0, err
	}
	for _, s := range sels {
		if s.PseudoElement() != "" {
			return selectors.PseudoClass{}, 0, selErr(t, "::%s in :not()", s.PseudoElement())
		}
	}
	return selectors.Holding(selectors.KindNot, sels), 2, nil
}

// nthFunction reads :nth-child(), or the one of its kin that kind is: An+B, and for the two that
// count children the selectors after "of", which those counted match: a pseudo-element's counts
// none, as in Chrome.
func nthFunction(t Component, kind selectors.PseudoKind) (selectors.PseudoClass, *SelectorError) {
	name := asciiLower(t.Text)
	places, among := t.Args, []Component(nil)
	of := slices.IndexFunc(t.Args, func(c Component) bool { return c.Kind == Ident && c.Text == "of" })
	ofChildren := kind == selectors.KindNthChild || kind == selectors.KindNthLastChild
	if of >= 0 && ofChildren {
		places, among = t.Args[:of], t.Args[of+1:]
	}

	a, b, ok := anPlusB(places)
	switch {
	case !ok:
		return selectors.PseudoClass{}, selErr(t, ":%s() takes odd, even or An+B", name)
	case of < 0:
		return selectors.Nth(kind, a, b), nil
	case len(trim(among)) == 0:
		return selectors.PseudoClass{}, selErr(t, "no selector after \"of\" in :%s()", name)
	}

	sels, err := parseSelectors(among)
	if err != nil {
		err.unmatched = false
		return selectors.PseudoClass{}, err
	}

	return selectors.NthOf(kind, a, b, sels), nil
}

// relatives reads the relative selectors :has() was given, each from the
// element tested: a selector naming an element ui has none of is left
// out, as it matches nothing, and anything else wrong refuses the rule,
// a :has() inside another included, as Chrome refuses it.
func relatives(t Component) ([]Selector, *SelectorError) {
	if len(trim(t.Args)) == 0 {
		return nil, selErr(t, ":has() is empty")
	}
	var out []Selector
	for _, part := range splitOn(t.Args, func(c Component) bool { return c.Kind == Comma }) {
		part = trim(part)
		if len(part) == 0 {
			return nil, selErr(t, "an empty selector in :has()")
		}
		lead := selectors.Descendant
		if c := part[0]; c.Kind == Delim {
			switch c.Text {
			case ">":
				lead = selectors.Child
			case "+":
				lead = selectors.Next
			case "~":
				lead = selectors.Later
			}
			if lead != selectors.Descendant {
				if part = trim(part[1:]); len(part) == 0 {
					return nil, selErr(c, "nothing after %q in :has()", c.Text)
				}
			}
		}
		s, err := parseComplex(part)
		switch {
		case err != nil && err.unmatched:
			continue
		case err != nil:
			return nil, err
		case s.PseudoElement() != "":
			return nil, selErr(t, "::%s in :has()", s.PseudoElement())
		}
		if !selectors.DropHas(s) {
			return nil, selErr(t, ":has() inside :has()")
		}
		out = append(out, selectors.Relative(lead, s))
	}
	return out, nil
}

//nolint:gochecknoglobals // lookup table
var nthKinds = map[string]selectors.PseudoKind{
	"nth-child": selectors.KindNthChild, "nth-last-child": selectors.KindNthLastChild,
	"nth-of-type": selectors.KindNthOfType, "nth-last-of-type": selectors.KindNthLastOfType,
}

// forgiving reads the selectors :is() and :where() were given, leaving
// out the ones ui can't read, as CSS has it: with none left it matches
// nothing.
func forgiving(args []Component) []Selector {
	var out []Selector
	for _, part := range splitOn(args, func(c Component) bool { return c.Kind == Comma }) {
		if part = trim(part); len(part) == 0 {
			continue
		}
		if s, err := parseComplex(part); err == nil && s.PseudoElement() == "" {
			out = append(out, s)
		}
	}
	return out
}

// parseAttr reads [name], [name="value"] and the other matchers (~=, |=,
// ^=, $=, *=), with the i flag or the s flag, which compares an
// attribute HTML compares whatever the case with it, as CSS has it.
func parseAttr(b Component) (selectors.Attribute, *SelectorError) {
	v, prefixed := withoutNamespace(items(b.Args))
	a, err := parseAttrName(b, v)
	if err == nil && prefixed {
		err = selErr(b, "ui reads no @namespace: %s matches nothing", b.String())
		err.unmatched = true
	}
	return a, err
}

// withoutNamespace is the components of an attribute selector without
// the namespace before its name: none for *| and |, which name an
// attribute of any namespace and of none, all ui's being of none; true
// for a prefix, which ui reads no @namespace for.
func withoutNamespace(v []Component) ([]Component, bool) {
	bar := func(i int) bool { return i < len(v) && v[i].Kind == Delim && v[i].Text == "|" }
	name := func(i int) bool { return i < len(v) && v[i].Kind == Ident }
	switch {
	case len(v) > 0 && v[0].Kind == Delim && v[0].Text == "*" && bar(1) && name(2):
		return v[2:], false
	case bar(0) && name(1):
		return v[1:], false
	case name(0) && bar(1) && name(2):
		return v[2:], true
	}
	return v, false
}

func parseAttrName(b Component, v []Component) (selectors.Attribute, *SelectorError) {
	none := selectors.Attribute{}
	if len(v) == 0 || v[0].Kind != Ident {
		return none, selErr(b, "expected an attribute name in [ ]")
	}

	a := selectors.Attr(v[0].Text)
	if len(v) == 1 {
		return a, nil
	}

	i := 1
	matcher := ""
	if v[i].Kind == Delim && len(v[i].Text) == 1 && strings.ContainsAny(v[i].Text, "^$*|~") {
		matcher = v[i].Text
		i++
	}
	if i >= len(v) || v[i].Kind != Delim || v[i].Text != "=" {
		at := v[min(i, len(v)-1)]
		return none, selErr(at, "unexpected %q in [ ]", at.String())
	}

	i++
	if i >= len(v) || v[i].Kind != Ident && v[i].Kind != String {
		return none, selErr(b, "expected [%s=value]", a.Name())
	}
	a = comparedBy(a, matcher, v[i].Text)

	switch rest := v[i+1:]; {
	case len(rest) == 0:
		return a, nil
	case len(rest) == 1 && isWord(rest[0], "i"):
		return a.CaseInsensitive(), nil
	case len(rest) == 1 && isWord(rest[0], "s"):
		return a.CaseSensitive(), nil
	default:
		return none, selErr(rest[0], "unexpected %q in [ ]", rest[0].String())
	}
}

// comparedBy is a comparing its value with value by the matcher CSS writes
// before the equals sign, none for the whole value.
func comparedBy(a selectors.Attribute, matcher, value string) selectors.Attribute {
	switch matcher {
	case "~":
		return a.Word(value)
	case "|":
		return a.Dash(value)
	case "^":
		return a.Starts(value)
	case "$":
		return a.Ends(value)
	case "*":
		return a.Contains(value)
	}

	return a.Equals(value)
}

// asciiLower is s with its ASCII letters lowered, as a name is matched.
func asciiLower(s string) string { return selectors.ASCIILower(s) }
