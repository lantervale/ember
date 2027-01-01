package css

import (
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
	sels, err := undeclared().parseSelectors(cs)
	if err != nil {
		return nil, err
	}
	return sels, nil
}

// SelectorError is a selector outside the subset or badly written.
type SelectorError struct {
	Pos Pos
	Msg string
}

func (e *SelectorError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Col, e.Msg)
}

func selErr(c Component, format string, args ...any) *SelectorError {
	return &SelectorError{Pos: c.Pos, Msg: fmt.Sprintf(format, args...)}
}

func (ns *namespaces) parseSelectors(cs []Component) ([]Selector, *SelectorError) {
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
		s, err := ns.parseComplex(part)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		start = i + 1
	}
	return out, nil
}

// takeLooks is cs without the user agent's pseudo-classes of a control's look, which s
// takes.
func takeLooks(s *selectors.Complex, cs []Component) []Component {
	cs, s.Native = nativeOf(cs)
	cs, s.Plain = plainOf(cs)
	cs, s.BaseSelect = baseSelectOf(cs)

	return cs
}

// parseComplex reads one selector. Nothing at all is none: a selector without a condition would
// match every element.
func (ns *namespaces) parseComplex(cs []Component) (Selector, *SelectorError) {
	if len(cs) == 0 {
		return Selector{}, &SelectorError{Pos: cs0Pos(cs), Msg: "empty selector"}
	}

	var s selectors.Complex
	cs = takeLooks(&s, cs)
	cs, s.Tail = tailOf(cs)
	cs, s.Parts = partStatesOf(cs)
	cs, s.Inactive = windowInactive(cs)
	s.Inactive = s.Inactive || s.Parts&selectors.PartWindowInactive != 0
	s.Parts &^= selectors.PartWindowInactive
	cs, err := takePseudoElement(&s, cs)
	if err != nil {
		return Selector{}, err
	}
	i := 0
	for {
		c, read, wrong := ns.parseCompound(cs[i:])
		if wrong != nil {
			return Selector{}, wrong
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
// components it takes.
func (ns *namespaces) parseCompound(cs []Component) (selectors.Compound, int, *SelectorError) {
	none := selectors.Compound{}
	var c selectors.Parts
	written := slices.Clone(cs)
	named, err := ns.typeSelector(&c, cs, endsSelector(cs))
	if err != nil {
		return none, 0, err
	}
	i := named.end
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
			p, n, wrong := ns.parsePseudo(cs[i:])
			if wrong != nil {
				return none, 0, wrong
			}
			written[i+1] = ns.pseudoWritten(cs[i+1], p)
			c.PseudoClasses = append(c.PseudoClasses, p)
			i += n
		case t.Kind == LBracket:
			a, wrong := ns.parseAttr(t)
			if wrong != nil {
				return none, 0, wrong
			}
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
			c.Written = named.written(written[:i])
			return selectors.NewCompound(c), i, nil
		}
	}
	c.Written = named.written(written[:i])
	return selectors.NewCompound(c), i, nil
}

// endsSelector reports whether the compound cs starts with is the last of its selector.
func endsSelector(cs []Component) bool {
	return !slices.ContainsFunc(trim(cs), compoundStarts)
}

// typeName is the type selector a compound starts with, in its components: where it ends, 0 for none,
// and whether it is the universal one.
type typeName struct {
	end       int
	universal bool
	// silent is how many of them, the first, CSSOM leaves out: a namespace that the name alone asks
	// for too.
	silent int
}

// written is the compound of the components cs as CSSOM writes it: a universal selector is left out
// before other simple selectors, but for a namespace that says something.
func (t typeName) written(cs []Component) string {
	from := t.silent
	bare := t.end-from == 1
	if t.universal && bare && t.end < len(cs) {
		from = t.end
	}

	return selectorText(cs[from:])
}

// typeSelector reads the type selector cs starts with, its namespace too, into c. last is set for
// the compound that ends its selector.
func (ns *namespaces) typeSelector(c *selectors.Parts, cs []Component, last bool) (typeName, *SelectorError) {
	at := prefixAt(cs, isIdentOrStar)
	if at >= len(cs) || !isIdentOrStar(cs[at]) {
		if ns == nil || !ns.within || !last {
			c.Space = ns.ofDefault()
		}
		if len(cs) > 0 && isDelim(cs[0], "|") {
			return typeName{}, selErr(cs[0], "a namespace without a name after it")
		}

		return typeName{}, nil
	}

	t := typeName{end: at + 1, universal: cs[at].Kind == Delim}
	if !t.universal {
		c.Type, c.Everywhere = cs[at].Text, true
	}
	if at == 0 {
		c.Space = ns.ofDefault()

		return t, nil
	}

	var err *SelectorError
	c.Space, err = ns.asked(cs[:at])
	if ns.saysNothing(c.Space) {
		t.silent = at
	}

	return t, err
}

// attrWritten is the attribute selector b, read as a, as CSSOM writes
// it: its name, its matcher and its value in double quotes, then its
// flag; one of no namespace, [|att], is written without the bar, one of
// any namespace, [*|att], with its star.
func attrWritten(b Component, a selectors.Attribute) Component {
	text := strings.TrimSuffix(strings.TrimPrefix(a.String(), "["), "]")
	b.Args = []Component{{Token: Token{Kind: Delim, Text: text}}}
	return b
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
func (ns *namespaces) pseudoWritten(after Component, p selectors.PseudoClass) Component {
	switch {
	case isNth(p.Kind()):
		return nthWritten(after, p)
	case after.Kind == Function && listsSelectors(p.Kind()):
		return ns.listWritten(after, p)
	case after.Kind == Function && p.Kind() == selectors.KindNever:
		return Component{Token: Token{Kind: Delim, Text: p.Name()}}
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
func (ns *namespaces) listWritten(fn Component, p selectors.PseudoClass) Component {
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
		written = ns.inside().forgivingText(fn.Args)
	}
	argument := Component{Token: Token{Kind: Delim, Text: strings.Join(written, ", ")}}
	fn.Text = asciiLower(fn.Text)
	fn.Args = []Component{argument}
	return fn
}

// forgivingText writes each argument of a forgiving :is() or :where(): a
// selector ui reads as it writes itself, one it does not as it was
// written, as Chrome keeps it.
func (ns *namespaces) forgivingText(args []Component) []string {
	var written []string
	for _, part := range splitOn(args, func(c Component) bool { return c.Kind == Comma }) {
		part = trim(part)
		if len(part) == 0 {
			written = append(written, "")
			continue
		}
		s, err := ns.parseComplex(part)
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

func (ns *namespaces) parsePseudo(cs []Component) (selectors.PseudoClass, int, *SelectorError) {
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
		return ns.pseudoClass(t)
	case Function:
		return ns.pseudoFunction(t)
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
		Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return selectors.PseudoClass{}, 0, selErr(t, "expected a pseudo-class after ':'")
}

// pseudoClass reads the pseudo-class a name after ':' is.
func (ns *namespaces) pseudoClass(t Component) (selectors.PseudoClass, int, *SelectorError) {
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
	case "defined":
		return selectors.Pseudo(selectors.KindDefined), 2, nil
	case hostClass, hasSlottedClass:
		// matching nothing: ui has no shadow trees, so no host and no slot
		return selectors.Pseudo(selectors.KindShadow), 2, nil
	}
	if slices.Contains(neverClasses, name) {
		return selectors.Never(name), 2, nil
	}
	return selectors.PseudoClass{}, 0, selErr(t, "the :%s pseudo-class is not supported", name)
}

// neverClasses are the pseudo-classes Chrome reads that nothing in ui is ever in: ui shows no
// element full screen or in a picture of its own, plays no media, fills in no field, and has no
// view transition. An element is never inactive, only its ::selection.
//
//nolint:gochecknoglobals // lookup table
var neverClasses = strings.Fields("active-view-transition autofill -webkit-autofill -webkit-drag " +
	"-webkit-full-page-media -webkit-full-screen -webkit-full-screen-ancestor buffering current fullscreen " +
	"future interest-source interest-target muted past paused picture-in-picture playing seeking stalled " +
	"target-after target-before target-current volume-locked window-inactive xr-overlay")

// The pseudo-classes of custom states and shadow trees.
const (
	stateClass       = "state"
	hostClass        = "host"
	hostContextClass = "host-context"
	hasSlottedClass  = "has-slotted"
)

// The pseudo-classes given selectors, but for :has().
const (
	isClass    = "is"
	whereClass = "where"
	notClass   = "not"
)

// shadowPseudo reads :state(), :host(), :host-context() and
// :has-slotted(), the pseudo-classes of custom states and shadow trees:
// read as a browser reads them, since a page's sheet names them, they
// match nothing, ui having neither. :state() takes one identifier,
// :host() and :host-context() one compound selector, :has-slotted() a
// list of them.
func (ns *namespaces) shadowPseudo(t Component, name string) (selectors.PseudoClass, int, *SelectorError) {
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
	sels, err := ns.inside().parseSelectors(args)
	if err != nil {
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
func (ns *namespaces) pseudoFunction(t Component) (selectors.PseudoClass, int, *SelectorError) {
	name := asciiLower(t.Text)
	if kind, counts := nthKinds[name]; counts {
		p, err := ns.nthFunction(t, kind)

		return p, 2, err
	}
	switch name {
	case isClass:
		sels, err := ns.inside().forgiving(t)
		return selectors.Holding(selectors.KindIs, sels), 2, err
	case whereClass:
		sels, err := ns.inside().forgiving(t)
		return selectors.Holding(selectors.KindWhere, sels), 2, err
	case "has":
		rels, err := ns.relatives(t)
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
		return ns.shadowPseudo(t, name)
	case "active-view-transition-type":
		p, err := viewTransitionType(t)
		return p, 2, err
	case notClass:
	default:
		return selectors.PseudoClass{}, 0, selErr(t, "the :%s() pseudo-class is not supported", name)
	}
	if len(trim(t.Args)) == 0 {
		return selectors.PseudoClass{}, 0, selErr(t, ":not() is empty")
	}
	sels, err := ns.inside().parseSelectors(t.Args)
	if err != nil {
		return selectors.PseudoClass{}, 0, err
	}
	for _, s := range sels {
		if s.PseudoElement() != "" {
			return selectors.PseudoClass{}, 0, selErr(t, "::%s in :not()", s.PseudoElement())
		}
	}
	return selectors.Holding(selectors.KindNot, sels), 2, nil
}

// viewTransitionType reads :active-view-transition-type(), given names. Nothing is ever in it.
func viewTransitionType(t Component) (selectors.PseudoClass, *SelectorError) {
	name := asciiLower(t.Text)
	var types []string
	for _, one := range splitOn(t.Args, func(c Component) bool { return c.Kind == Comma }) {
		one = trim(one)
		if len(one) != 1 || one[0].Kind != Ident {
			return selectors.PseudoClass{}, selErr(t, ":%s() takes names, separated by commas", name)
		}
		types = append(types, selectors.Identifier(one[0].Text))
	}

	return selectors.Never(name + "(" + strings.Join(types, ", ") + ")"), nil
}

// nthFunction reads :nth-child(), or the one of its kin that kind is: An+B, and for the two that
// count children the selectors after "of", which those counted match: a pseudo-element's counts
// none, as in Chrome.
func (ns *namespaces) nthFunction(t Component, kind selectors.PseudoKind) (selectors.PseudoClass, *SelectorError) {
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

	sels, err := ns.inside().parseSelectors(among)
	if err != nil {
		return selectors.PseudoClass{}, err
	}

	return selectors.NthOf(kind, a, b, sels), nil
}

// relatives reads the relative selectors :has() was given, each from the
// element tested: anything wrong refuses the rule, a :has() inside
// another included, as Chrome refuses it.
func (ns *namespaces) relatives(t Component) ([]Selector, *SelectorError) {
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
		s, err := ns.inside().parseComplex(part)
		switch {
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

// forgiving reads the selectors that t, :is() or :where(), was given, leaving
// out the ones ui can't read, as CSS has it: with none left it matches
// nothing. Read strictly, one of them is an error, and so is none at all.
func (ns *namespaces) forgiving(t Component) ([]Selector, *SelectorError) {
	strict := ns != nil && ns.strict
	var out []Selector
	for _, part := range splitOn(t.Args, func(c Component) bool { return c.Kind == Comma }) {
		part = trim(part)
		s, err := ns.parseComplex(part)
		if err == nil && s.PseudoElement() == "" {
			out = append(out, s)
			continue
		}
		if strict {
			return nil, selErr(t, "%q in :%s() is no selector", join(part), t.Text)
		}
	}
	if strict && len(out) == 0 {
		return nil, selErr(t, ":%s() is empty", t.Text)
	}

	return out, nil
}

// parseAttr reads [name], [name="value"] and the other matchers (~=, |=,
// ^=, $=, *=), with the i flag or the s flag, which compares an
// attribute HTML compares whatever the case with it, as CSS has it. A name without a prefix is of no
// namespace, whatever the sheet's default.
func (ns *namespaces) parseAttr(b Component) (selectors.Attribute, *SelectorError) {
	written := items(b.Args)
	at := prefixAt(written, isIdent)
	a, err := parseAttrName(b, written[at:])
	if err != nil || at < 2 {
		return a, err
	}

	space, err := ns.asked(written[:at])
	if space == nil {
		return selectors.Everywhere(a), err
	}

	return selectors.Within(a, space), err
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
