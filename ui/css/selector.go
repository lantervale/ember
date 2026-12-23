package css

import (
	"cmp"
	"fmt"
	"math/bits"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/lantervale/ember/ui/internal/dom"
	"golang.org/x/text/unicode/bidi"
)

//nolint:gochecknoglobals,goconst // lookup table
var stateNames = map[string]dom.State{
	"hover": dom.Hover, "focus": dom.Focus, "focus-visible": dom.FocusVisible, "active": dom.Active,
	"disabled": dom.Disabled, "checked": dom.Checked, "open": dom.Open, "modal": dom.Modal,
	"focus-within": dom.FocusWithin, "target": dom.Target, "empty": dom.Empty,
	"placeholder-shown": dom.PlaceholderShown, "default": dom.Default, "valid": dom.Valid, "invalid": dom.Invalid,
	"user-valid": dom.UserValid, "user-invalid": dom.UserInvalid, "in-range": dom.InRange, "out-of-range": dom.OutOfRange,
	"popover-open": dom.PopoverOpen,
}

// Specificity is a selector's (ids, classes, types) weight, compared in
// that order.
type Specificity [3]int

// Less reports whether s weighs less than o.
func (s Specificity) Less(o Specificity) bool {
	for i := range s {
		if s[i] != o[i] {
			return s[i] < o[i]
		}
	}
	return false
}

// Combinator joins two compound selectors.
type Combinator uint8

const (
	Descendant Combinator = iota
	Child
	// Next is a + b, b the element right after a, and Later a ~ b, b any
	// element after a under the same parent.
	Next
	Later
)

func (c Combinator) String() string {
	return [...]string{" ", " > ", " + ", " ~ "}[c]
}

func (c Combinator) sibling() bool { return c == Next || c == Later }

type pseudoKind uint8

const (
	pseudoState pseudoKind = iota
	pseudoFirstChild
	pseudoLastChild
	pseudoRoot
	pseudoNot
	pseudoNthChild
	// pseudoLink is :link and :any-link, an element with an href, and
	// pseudoVisited :visited, which nothing is: ui keeps no history, nor
	// fills fields itself (:autofill).
	pseudoLink
	pseudoVisited
	// pseudoShadow is :host, :host(), :host-context() and :has-slotted(),
	// the pseudo-classes of shadow trees, which ui has none of: nothing
	// matches them, and a ::part() may not have them.
	pseudoShadow
	// pseudoIs is :is(), and pseudoWhere :where(), which weighs nothing.
	pseudoIs
	pseudoWhere
	// pseudoEnabled is a control that is not disabled.
	pseudoEnabled
	pseudoOnlyChild
	pseudoNthLastChild
	pseudoFirstOfType
	pseudoLastOfType
	pseudoOnlyOfType
	pseudoNthOfType
	pseudoNthLastOfType
	// pseudoHas is :has(), whose selectors start at pseudoScope, the
	// element :has() is tested on.
	pseudoHas
	pseudoScope
	pseudoLang
	pseudoReadOnly
	pseudoReadWrite
	// pseudoIndeterminate is a control in that state, or a progress with
	// no value; pseudoRequired and pseudoOptional a control by its
	// required attribute; pseudoDir an element by its direction.
	pseudoIndeterminate
	pseudoRequired
	pseudoOptional
	pseudoDir
	// pseudoListBox is ui's own :-ember-listbox, a select shown as a
	// listbox, as Chrome's :-internal-list-box.
	pseudoListBox
	// pseudoHeading is :heading, an h1 to h6, and :heading() one of the
	// levels it was given.
	pseudoHeading
)

type pseudo struct {
	kind  pseudoKind
	state dom.State
	// sels are what :not(), :is() and :where() were given, and :has()'s
	// relative selectors, each led by a compound of pseudoScope.
	sels []Selector
	// a and b are :nth-child(An+B)'s, and the other :nth-'s.
	a, b int
	// lang is the range :lang() was given, dir the direction :dir()
	// was, in lower case.
	lang, dir string
	// levels are the heading levels :heading() was given.
	levels []int
	// named is a :scope as written, which weighs as a class; the one
	// leading :has()'s selectors weighs nothing.
	named bool
}

// Attr is an attribute selector: [Name], or [Name="Value"] when HasValue.
// Op is how the value is matched: '=' the whole, '~' a word of it, '|' it
// or its start before a hyphen, '^' its start, '$' its end, '*' a part.
// Fold matches letters of either case.
type Attr struct {
	Name, Value string
	HasValue    bool
	Op          byte
	Fold        bool
	// Strict is the s flag, written back: the value compared by case on
	// an attribute HTML compares without it.
	Strict bool
	// caseless is set for the attributes whose values HTML compares
	// whatever the case on its elements.
	caseless bool
}

// matches reports whether the value v matches a, letters of either case
// when fold.
func (a Attr) matches(v string, fold bool) bool {
	if !a.HasValue {
		return true
	}
	want := a.Value
	if fold {
		v, want = asciiLower(v), asciiLower(want)
	}
	switch a.Op {
	case '~':
		return want != "" && !strings.ContainsAny(want, " \t\n\f\r") && slices.Contains(strings.Fields(v), want)
	case '|':
		return v == want || strings.HasPrefix(v, want+"-")
	case '^':
		return want != "" && strings.HasPrefix(v, want)
	case '$':
		return want != "" && strings.HasSuffix(v, want)
	case '*':
		return want != "" && strings.Contains(v, want)
	}
	return v == want
}

// Compound is a compound selector: a type (TextTag for any) with ids,
// classes, attributes and pseudo-classes, all of which must match.
type Compound struct {
	Tag     dom.Tag
	IDs     []string
	Classes []string
	Attrs   []Attr
	pseudos []pseudo
	text    string
	// name is the element name a type selector of dom.Unknown matches: one
	// ui has no tag for, in lower case.
	name string
	// nesting is set when & stands in the compound: the nesting selector,
	// read to write a nested rule's selectors as CSSOM does; the rule
	// matches by its resolved selectors, this compound nothing.
	nesting bool
}

// written is the compound as CSSOM writes it: as its parts were written,
// but for a universal selector alone before a pseudo-element, which is
// left out, as the one before another simple selector is.
func (c Compound) written(beforePseudoElement bool) string {
	if beforePseudoElement && c.text == "*" {
		return ""
	}
	return c.text
}

// Selector is a complex selector: compounds joined by combinators, read
// left to right; Combinators[i] joins Compounds[i] and Compounds[i+1].
type Selector struct {
	Compounds   []Compound
	Combinators []Combinator
	Specificity Specificity
	// PseudoElement is the selector's pseudo-element, without its colons
	// ("before" for ::before and :before, "part" for ::part(x)); Matches
	// then tests the element it belongs to.
	PseudoElement string
	// pseudoArgs is what a functional pseudo-element was given, as written.
	pseudoArgs string
	// partTail is what follows a ::part(), as written: the pseudo-classes
	// and the pseudo-element a part may have.
	partTail string
	// inactive is a ::selection's :window-inactive: it matches only while
	// the Document's window is not the active one.
	inactive bool
	// part is the states a scrollbar part's pseudo-classes ask for.
	part partState
	// native is the user agent's :-ember-native: the rule draws a
	// control's own look, and holds only while its appearance isn't none.
	native bool
	// baseSelect is the user agent's :-ember-base-select: the rule holds
	// only for a select of appearance base-select.
	baseSelect bool
}

func (s Selector) String() string {
	var b strings.Builder
	for i, c := range s.Compounds {
		if i > 0 {
			b.WriteString(s.Combinators[i-1].String())
		}
		b.WriteString(c.written(i == len(s.Compounds)-1 && s.PseudoElement != ""))
	}
	if s.PseudoElement != "" {
		b.WriteString("::" + s.PseudoElement)
		if s.pseudoArgs != "" {
			b.WriteString("(" + s.pseudoArgs + ")")
		}
		b.WriteString(s.partTail)
	}
	if s.inactive {
		b.WriteString(":window-inactive")
	}
	b.WriteString(s.part.String())
	if s.native {
		b.WriteString(":" + nativeClass)
	}
	if s.baseSelect {
		b.WriteString(":" + baseSelectClass)
	}
	return b.String()
}

// Matches reports whether the element e matches s, a :scope in it
// being the root element.
func (s Selector) Matches(e *dom.Node) bool {
	return s.matchFrom(len(s.Compounds)-1, e, nil, nil)
}

// MatchesIn reports whether the element e matches s with :scope the
// element root, as in an @scope rule rooted there.
func (s Selector) MatchesIn(e, root *dom.Node) bool {
	return s.matchFrom(len(s.Compounds)-1, e, root, nil)
}

// matchFrom reports whether e matches s's compounds up to i, :scope
// being scope (the root element for nil); ancestors are looked for no
// higher than top, a relative selector's scope's parent, under which
// all it matches lies.
func (s Selector) matchFrom(i int, e, scope, top *dom.Node) bool {
	if !s.Compounds[i].matches(e, scope) {
		return false
	}
	if i == 0 {
		return true
	}
	switch s.Combinators[i-1] {
	case Child:
		p := e.Parent()
		return p != nil && s.matchFrom(i-1, p, scope, top)
	case Next, Later:
		before := elementsBefore(e)
		for j := len(before) - 1; j >= 0; j-- {
			if before[j].IsText() {
				continue
			}
			if s.matchFrom(i-1, before[j], scope, top) {
				return true
			}
			if s.Combinators[i-1] == Next {
				return false
			}
		}
		return false
	case Descendant:
	}
	for p := e.Parent(); p != nil && p != top; p = p.Parent() {
		if s.matchFrom(i-1, p, scope, top) {
			return true
		}
	}
	return false
}

// pass remembers through one restyle pass what the tree, which stands
// still through it, answers: what has() answered for an anchor, as a
// rule's :has() on an ancestor is asked once per subject under it,
// 25,000 times for 25,000 spans; and an element's place among its
// siblings, which a sibling combinator asks of each of them, found once
// for them all. Outside a pass (a script's query between two changes)
// the tree is asked afresh.
//
//nolint:gochecknoglobals // one restyle pass runs at a time
var pass = struct {
	sync.Mutex
	depth   int
	answers map[hasKey]bool
	places  map[*dom.Node]int
	// evaluated counts the answers has() worked out, and searched the
	// places looked for one by one among many siblings outside a pass,
	// for the tests of the memo.
	evaluated int
	searched  int
}{}

// hasKey names a question to has(): its anchor and its relative selectors.
type hasKey struct {
	anchor *dom.Node
	rels   *Selector
}

// beginPass opens a restyle pass, through which the tree's answers are
// remembered; endPass closes it and forgets them.
func beginPass() {
	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		pass.answers = map[hasKey]bool{}
		pass.places = map[*dom.Node]int{}
	}
	pass.depth++
}

func endPass() {
	pass.Lock()
	defer pass.Unlock()

	pass.depth--
	if pass.depth == 0 {
		pass.answers = nil
		pass.places = nil
	}
}

// fewSiblings is the family size up to which an element's place is
// looked for among its siblings each time, cheaper than remembering it.
const fewSiblings = 8

// placeOf is e's place among kids, its parent's children: during a pass,
// once e's family is large, the places of them all are worked out at
// once and remembered.
func placeOf(kids []*dom.Node, e *dom.Node) int {
	if len(kids) <= fewSiblings {
		return slices.Index(kids, e)
	}

	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		pass.searched++
		return slices.Index(kids, e)
	}
	if place, known := pass.places[e]; known {
		return place
	}
	for i, k := range kids {
		pass.places[k] = i
	}
	return pass.places[e]
}

// hasOnce is has(rels, a), answered from the pass's memory when it was
// asked before in this restyle pass. With no selector left, each naming an
// element ui has none of, it matches nothing.
func hasOnce(rels []Selector, a *dom.Node) bool {
	if len(rels) == 0 {
		return false
	}

	key := hasKey{anchor: a, rels: &rels[0]}

	pass.Lock()
	answered, known := pass.answers[key]
	remembering := pass.depth > 0
	pass.Unlock()
	if known {
		return answered
	}

	answered = has(rels, a)

	pass.Lock()
	pass.evaluated++
	if remembering && pass.answers != nil {
		pass.answers[key] = answered
	}
	pass.Unlock()
	return answered
}

// has reports whether one of rels, relative selectors, matches an element
// below or after a.
func has(rels []Selector, a *dom.Node) bool {
	for _, r := range rels {
		last := len(r.Compounds) - 1
		match := func(e *dom.Node) bool { return r.matchFrom(last, e, a, a.Parent()) }
		if !r.Combinators[0].sibling() {
			if last == 1 && r.Combinators[0] == Child {
				if slices.ContainsFunc(a.Children(), func(c *dom.Node) bool { return !c.IsText() && match(c) }) {
					return true
				}
			} else if below(a, match) {
				return true
			}
			continue
		}
		p := a.Parent()
		if p == nil {
			continue
		}
		// The element after a that the relative selector's sibling
		// combinators lead to is the k-th, or one further on past a ~.
		k, later := 0, false
		for _, c := range r.Combinators {
			if !c.sibling() {
				break
			}
			k++
			later = later || c == Later
		}
		deep := k < len(r.Combinators)
		n := 0
		for _, c := range p.Children()[placeOf(p.Children(), a)+1:] {
			if c.IsText() {
				continue
			}
			if n++; n < k {
				continue
			}
			if match(c) || deep && below(c, match) {
				return true
			}
			if !later {
				break
			}
		}
	}
	return false
}

// below reports whether fn holds for an element under n.
func below(n *dom.Node, fn func(*dom.Node) bool) bool {
	for _, c := range n.Children() {
		if !c.IsText() && (fn(c) || below(c, fn)) {
			return true
		}
	}
	return false
}

// elementsBefore are the children of e's parent before e.
func elementsBefore(e *dom.Node) []*dom.Node {
	p := e.Parent()
	if p == nil {
		return nil
	}
	kids := p.Children()
	return kids[:max(placeOf(kids, e), 0)]
}

func (c *Compound) matches(e, scope *dom.Node) bool {
	if !c.names(e) {
		return false
	}
	for i := range c.pseudos {
		if !c.pseudos[i].matches(e, scope) {
			return false
		}
	}
	return true
}

// names reports whether e has c's type, ids, classes and attributes: all
// of c but its pseudo-classes, so what no state of e changes.
func (c *Compound) names(e *dom.Node) bool {
	if c.nesting || c.Tag != dom.TextTag && c.Tag != e.Tag() {
		return false
	}
	if c.Tag == dom.Unknown && c.name != e.TagName() {
		return false
	}
	for _, id := range c.IDs {
		if e.ID() != id {
			return false
		}
	}
	for _, cl := range c.Classes {
		if !e.HasClass(cl) {
			return false
		}
	}
	for _, a := range c.Attrs {
		v, ok := e.Attr(a.Name)
		if !ok || !a.matches(v, a.Fold || a.caseless && e.Tag() != dom.Svg) {
			return false
		}
	}
	for i := range c.pseudos {
		if !c.pseudos[i].namesOne(e) {
			return false
		}
	}
	return true
}

// namesOne reports whether e is named by the subject of one of the
// selectors an :is() or a :where() holds; any other pseudo-class names
// every element.
func (p *pseudo) namesOne(e *dom.Node) bool {
	if p.kind != pseudoIs && p.kind != pseudoWhere {
		return true
	}

	return slices.ContainsFunc(p.sels, func(s Selector) bool {
		subject := &s.Compounds[len(s.Compounds)-1]

		return subject.nesting || subject.names(e)
	})
}

//nolint:gocyclo,cyclop,funlen // one case per pseudo-class
func (p *pseudo) matches(e, scope *dom.Node) bool {
	switch p.kind {
	case pseudoState:
		return e.State().Has(p.state)
	case pseudoFirstChild:
		return edgeChild(e, 1)
	case pseudoLastChild:
		return edgeChild(e, -1)
	case pseudoRoot:
		return e.Parent() == nil
	case pseudoLink:
		_, ok := e.Attr("href")
		return ok
	case pseudoVisited, pseudoShadow:
		return false
	case pseudoNthChild:
		return nth(p.a, p.b, childIndex(e))
	case pseudoNot:
		return !matchesAny(p.sels, e, scope)
	case pseudoIs, pseudoWhere:
		return matchesAny(p.sels, e, scope)
	case pseudoEnabled:
		return slices.Contains(controls, e.Tag()) && !e.State().Has(dom.Disabled)
	case pseudoOnlyChild:
		return edgeChild(e, 1) && edgeChild(e, -1)
	case pseudoNthLastChild:
		return nth(p.a, p.b, placeAmong(e, -1, false))
	case pseudoFirstOfType:
		return placeAmong(e, 1, true) == 1
	case pseudoLastOfType:
		return placeAmong(e, -1, true) == 1
	case pseudoOnlyOfType:
		return placeAmong(e, 1, true) == 1 && placeAmong(e, -1, true) == 1
	case pseudoNthOfType:
		return nth(p.a, p.b, placeAmong(e, 1, true))
	case pseudoNthLastOfType:
		return nth(p.a, p.b, placeAmong(e, -1, true))
	case pseudoHas:
		return hasOnce(p.sels, e)
	case pseudoLang:
		return langMatches(language(e), p.lang)
	case pseudoReadOnly:
		return !editable(e)
	case pseudoReadWrite:
		return editable(e)
	case pseudoIndeterminate:
		return e.State().Has(dom.Indeterminate) || e.Tag() == dom.Progress && !hasAttr(e, "value")
	case pseudoRequired:
		return required(e)
	case pseudoOptional:
		return slices.Contains(fields, e.Tag()) && !required(e)
	case pseudoDir:
		return directionOf(e) == p.dir
	case pseudoListBox:
		return dom.ListBox(e)
	case pseudoHeading:
		return headingMatches(e, p.levels)
	case pseudoScope:
		if scope == nil {
			return e.Parent() == nil
		}
		return e == scope
	}
	return true
}

func hasAttr(e *dom.Node, name string) bool { _, ok := e.Attr(name); return ok }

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

// fields are the elements :optional is about.
//
//nolint:gochecknoglobals // lookup table
var fields = []dom.Tag{dom.Button, dom.Input, dom.Select, dom.Textarea}

// required reports whether e is :required: a select, a textarea, or an
// input of a type a value is asked of, with the required attribute.
func required(e *dom.Node) bool {
	if !hasAttr(e, "required") {
		return false
	}
	if e.Tag() == dom.Input {
		kind, _ := e.Attr("type")
		return !slices.Contains(unrequired, asciiLower(kind))
	}
	return e.Tag() == dom.Select || e.Tag() == dom.Textarea
}

// unrequired are the types of input required does not apply to.
//
//nolint:gochecknoglobals // lookup table
var unrequired = strings.Fields("hidden range color submit image reset button")

const (
	dirLTR = "ltr"
	dirRTL = "rtl"
)

// directionOf is e's direction, ltr or rtl: its dir attribute's or that
// of the nearest element above it with one, auto (and a bdi without one)
// read from its text; a telephone field without one is ltr, as HTML's
// bidi rendering has it.
func directionOf(e *dom.Node) string {
	for p := e; p != nil; p = p.Parent() {
		v, _ := p.Attr("dir")
		if v = asciiLower(v); v == dirLTR || v == dirRTL {
			return v
		}
		if dir := autoDirection(p); dir != "" {
			return dir
		}
		if kind, _ := p.Attr("type"); p.Tag() == dom.Input && asciiLower(kind) == kindTel {
			return dirLTR
		}
	}
	return dirLTR
}

// autoDirection is the direction of e read from its text when it is of
// dir="auto" or a bdi without a valid dir, "" for another element.
func autoDirection(e *dom.Node) string {
	v, _ := e.Attr("dir")
	if v = asciiLower(v); v != kwAuto && (e.Tag() != dom.Bdi || v == dirLTR || v == dirRTL) {
		return ""
	}
	if dir := textDirection(e); dir != "" {
		return dir
	}
	return dirLTR
}

// textDirection is the direction of the first strong letter in e's text,
// leaving out the elements that set their own (a bdi, a field, a valid
// dir), a field's that of its value; "" without one.
func textDirection(e *dom.Node) string {
	if e.Tag() == dom.Input || e.Tag() == dom.Textarea {
		if data := dom.Data(e); data.Shadow != nil && !data.Placeholder && textualField(e) {
			return strongDirection(data.Shadow.Text())
		}
		return ""
	}
	for _, c := range e.Children() {
		if c.IsText() {
			if dir := strongDirection(c.Text()); dir != "" {
				return dir
			}
			continue
		}
		v, _ := c.Attr("dir")
		if v = asciiLower(v); c.Tag() == dom.Bdi || c.Tag() == dom.Textarea || c.Tag() == dom.Input ||
			v == dirLTR || v == dirRTL || v == kwAuto {
			continue
		}
		if dir := textDirection(c); dir != "" {
			return dir
		}
	}
	return ""
}

// textualField reports whether a field's value is text with a direction
// of its own: a textarea's, and an input's of the text kinds, the
// buttons and hidden; not a date's, a number's, a checkbox's.
func textualField(e *dom.Node) bool {
	if e.Tag() == dom.Textarea {
		return true
	}
	kind, _ := e.Attr("type")
	switch asciiLower(kind) {
	case "", kwText, "search", kindTel, fnURL, "email", "password", "submit", "reset", "button", kwHidden:
		return true
	}
	return false
}

// kindTel is the type of a telephone field.
const kindTel = "tel"

// strongDirection is the direction of the first letter of s that has
// one, "" for none.
func strongDirection(s string) string {
	for _, r := range s {
		p, _ := bidi.LookupRune(r)
		if c := p.Class(); c == bidi.L {
			return dirLTR
		} else if c == bidi.R || c == bidi.AL {
			return dirRTL
		}
	}
	return ""
}

const (
	headingOffsetChanged = "[headingoffset"
	headingResetChanged  = "[headingreset"
	deepestHeading       = 9
)

// headingTags are the headings, h1 first: a heading's level is its place
// in them, from 1.
//
//nolint:gochecknoglobals // lookup table
var headingTags = []dom.Tag{dom.H1, dom.H2, dom.H3, dom.H4, dom.H5, dom.H6}

// headingMatches reports whether e is a heading of one of levels, of any
// level for none.
func headingMatches(e *dom.Node, levels []int) bool {
	if !slices.Contains(headingTags, e.Tag()) {
		return false
	}
	if len(levels) == 0 {
		return true
	}
	return slices.Contains(levels, headingLevel(e))
}

// headingLevel is the level of the heading e, as HTML has it: its tag's,
// plus the headingoffset of e and of each element above it up to the
// nearest one with headingreset, that one included, at most 9.
func headingLevel(e *dom.Node) int {
	level := slices.Index(headingTags, e.Tag()) + 1
	for p := e; p != nil; p = p.Parent() {
		level += headingOffset(p)
		if hasAttr(p, "headingreset") {
			break
		}
	}
	return min(level, deepestHeading)
}

// headingOffset is e's headingoffset attribute as a number from 0 to 9,
// 0 without one or for one that is no integer.
func headingOffset(e *dom.Node) int {
	v, _ := e.Attr("headingoffset")
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0
	}
	return max(0, min(n, deepestHeading))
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

// language is e's language: the lang attribute of e or of the nearest
// element above it that has one, else the Document's.
func language(e *dom.Node) string {
	for p := e; ; p = p.Parent() {
		if v, ok := p.Attr("lang"); ok {
			return v
		}
		if p.Parent() == nil {
			return dom.Data(p).Language
		}
	}
}

// langMatches reports whether the language tag is in the range :lang()
// was given, as Chrome has it: the range or it followed by a hyphen,
// whatever the case, both well formed, and a wildcard matching nothing.
func langMatches(tag, rng string) bool {
	if !wellFormed(tag) || !wellFormed(rng) || len(tag) < len(rng) || !asciiEqualFold(tag[:len(rng)], rng) {
		return false
	}
	return len(tag) == len(rng) || tag[len(rng)] == '-'
}

// wellFormed reports whether s is subtags of ASCII letters and digits
// joined by hyphens, the first of letters alone.
func wellFormed(s string) bool {
	for i, sub := range strings.Split(s, "-") {
		if sub == "" {
			return false
		}
		for _, r := range sub {
			letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			if !letter && (i == 0 || r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

// editable reports whether the user can edit e, what :read-write
// matches: a text field neither read-only nor disabled, or an element a
// contenteditable on it or above it makes editable.
func editable(e *dom.Node) bool {
	if e.Tag() == dom.Input {
		kind, _ := e.Attr("type")
		return !slices.Contains(uneditable, asciiLower(kind)) && usable(e)
	}
	if e.Tag() == dom.Textarea {
		return usable(e)
	}
	for p := e; p != nil; p = p.Parent() {
		if v, ok := p.Attr("contenteditable"); ok {
			switch asciiLower(v) {
			case "", "true", "plaintext-only":
				return true
			case "false":
				return false
			}
		}
	}
	return false
}

// usable reports whether a field is neither read-only nor disabled.
func usable(e *dom.Node) bool {
	_, ro := e.Attr("readonly")
	_, off := e.Attr("disabled")
	return !ro && !off && !e.State().Has(dom.Disabled)
}

// uneditable are the types of input no text is typed in.
//
//nolint:gochecknoglobals,goconst // lookup table
var uneditable = []string{"checkbox", "radio", "range", "color", "file", "hidden", "submit", "reset", "button", "image"}

// controls are the elements :enabled is about.
//
//nolint:gochecknoglobals // lookup table
var controls = []dom.Tag{dom.Button, dom.Input, dom.Select, dom.Textarea, dom.Option, dom.Optgroup, dom.Fieldset}

func matchesAny(sels []Selector, e, scope *dom.Node) bool {
	for _, s := range sels {
		if s.matchFrom(len(s.Compounds)-1, e, scope, nil) {
			return true
		}
	}
	return false
}

// placeAmong is e's place among its parent's element children, of its
// type only when sameType, counted from the first (dir 1) or the last
// (dir -1), from 1; 0 without a parent.
func placeAmong(e *dom.Node, dir int, sameType bool) int {
	p := e.Parent()
	if p == nil {
		return 0
	}
	kids := p.Children()
	i, end := 0, len(kids)
	if dir < 0 {
		i, end = len(kids)-1, -1
	}
	n := 0
	for ; i != end; i += dir {
		c := kids[i]
		if c.IsText() || sameType && c.Tag() != e.Tag() {
			continue
		}
		n++
		if c == e {
			return n
		}
	}
	return 0
}

// nth reports whether the element child at place i, from 1, is a·n+b for
// some n ≥ 0.
func nth(a, b, i int) bool {
	if i < 1 {
		return false
	}
	if a == 0 {
		return i == b
	}
	return (i-b)%a == 0 && (i-b)/a >= 0
}

// childIndex is e's place among its parent's element children, from 1; 0
// without a parent.
func childIndex(e *dom.Node) int {
	p := e.Parent()
	if p == nil {
		return 0
	}
	i := 0
	for _, c := range p.Children() {
		if c.IsText() {
			continue
		}
		i++
		if c == e {
			return i
		}
	}
	return 0
}

// edgeChild reports whether e is its parent's first (dir 1) or last (dir
// -1) element child; text nodes don't count.
func edgeChild(e *dom.Node, dir int) bool {
	p := e.Parent()
	if p == nil {
		return false
	}
	kids := p.Children()
	i, end := 0, len(kids)
	if dir < 0 {
		i, end = len(kids)-1, -1
	}
	for ; i != end; i += dir {
		if !kids[i].IsText() {
			return kids[i] == e
		}
	}
	return false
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
			at := Component{Token: Token{Pos: Pos{1, 1}}}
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

func parseComplex(cs []Component) (Selector, *SelectorError) {
	var s Selector
	cs, s.native = nativeOf(cs)
	cs, s.baseSelect = baseSelectOf(cs)
	cs, s.partTail = partTailOf(cs)
	cs, s.part = partStatesOf(cs)
	cs, s.inactive = windowInactive(cs)
	s.part, s.inactive = s.part&^partWindowInactive, s.inactive || s.part&partWindowInactive != 0
	cs, err := s.takePseudoElement(cs)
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
		comb := Descendant
		if t := cs[i]; t.Kind == Delim {
			switch t.Text {
			case ">":
				comb = Child
				i++
			case "+":
				comb = Next
				i++
			case "~":
				comb = Later
				i++
			}
		}
		if comb == Descendant && !sawSpace {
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
	s.Specificity = s.specificity()
	return s, nil
}

// takePseudoElement moves a trailing pseudo-element of cs onto s and
// returns what stands before it, a universal selector in its place when
// nothing does.
func (s *Selector) takePseudoElement(cs []Component) ([]Component, *SelectorError) {
	name, n, err := pseudoElementAt(cs)
	if err != nil || n == 0 {
		return cs, err
	}
	s.PseudoElement = name
	if last := cs[len(cs)-1]; last.Kind == Function {
		s.pseudoArgs = selectorText(trim(last.Args))
	}
	cs = cs[:len(cs)-n]
	if len(cs) == 0 || cs[len(cs)-1].Kind == Whitespace || cs[len(cs)-1].Kind == Delim && cs[len(cs)-1].Text != "*" {
		cs = append(slices.Clip(cs), Component{Token: Token{Kind: Delim, Text: "*", Pos: cs0Pos(cs)}})
	}
	return cs, nil
}

// specificity is the selector's: its compounds', a pseudo-element's, and
// a ::selection's :window-inactive.
func (s *Selector) specificity() Specificity {
	var sp Specificity
	for _, c := range s.Compounds {
		sp = sp.add(c.specificity())
	}
	if s.PseudoElement != "" {
		sp[2]++
	}
	if s.inactive {
		sp[1]++
	}
	sp[1] += bits.OnesCount16(uint16(s.part))
	if s.native {
		sp[1]++
	}
	if s.baseSelect {
		sp[1]++
	}
	if s.PseudoElement == beforeMarker || s.PseudoElement == afterMarker {
		sp[2]++
	}
	return sp
}

func cs0Pos(cs []Component) Pos {
	if len(cs) > 0 {
		return cs[len(cs)-1].Pos
	}
	return Pos{1, 1}
}

func (s Specificity) add(o Specificity) Specificity {
	return Specificity{s[0] + o[0], s[1] + o[1], s[2] + o[2]}
}

func (c *Compound) specificity() Specificity {
	sp := Specificity{len(c.IDs), len(c.Classes) + len(c.Attrs), 0}
	if c.Tag != dom.TextTag {
		sp[2]++
	}
	for _, p := range c.pseudos {
		switch p.kind {
		case pseudoWhere:
		case pseudoScope:
			if p.named {
				sp[1]++
			}
		case pseudoNot, pseudoIs, pseudoHas:
			var most Specificity
			for _, s := range p.sels {
				if most.Less(s.Specificity) {
					most = s.Specificity
				}
			}
			sp = sp.add(most)
		case pseudoState, pseudoFirstChild, pseudoLastChild, pseudoRoot, pseudoNthChild, pseudoLink, pseudoVisited,
			pseudoShadow,
			pseudoEnabled, pseudoOnlyChild, pseudoNthLastChild, pseudoFirstOfType, pseudoLastOfType, pseudoOnlyOfType,
			pseudoNthOfType, pseudoNthLastOfType, pseudoLang, pseudoReadOnly, pseudoReadWrite, pseudoIndeterminate,
			pseudoRequired, pseudoOptional, pseudoDir, pseudoListBox, pseudoHeading:
			sp[1]++
		}
	}
	return sp
}

// parseCompound reads the compound cs starts with and how many of its
// components it takes. One naming an element ui has none of is read to
// its end all the same, and then is unmatched: anything else wrong in it
// is the error.
func parseCompound(cs []Component) (Compound, int, *SelectorError) {
	var c Compound
	written := slices.Clone(cs)
	typeEnd, universal, unknown := c.typeSelector(cs)
	if unknown != nil && !unknown.unmatched {
		return c, 0, unknown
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
				return c, 0, selErr(t, "expected a class name after '.'")
			}
			c.Classes = append(c.Classes, cs[i+1].Text)
			i += 2
		case t.Kind == Colon:
			p, n, err := parsePseudo(cs[i:])
			if err != nil {
				return c, 0, err
			}
			written[i+1] = pseudoWritten(cs[i+1], p)
			c.pseudos = append(c.pseudos, p)
			i += n
		case t.Kind == LBracket:
			a, err := parseAttr(t)
			if err != nil && !err.unmatched {
				return c, 0, err
			}
			unknown = cmp.Or(unknown, err)
			c.Attrs = append(c.Attrs, a)
			written[i] = attrWritten(t, a)
			i++
		case t.Kind == Delim && t.Text == "&":
			c.nesting = true
			i++
		case t.Kind == Ident || t.Kind == Delim && t.Text == "*":
			return c, 0, selErr(t, "a type selector must come first in a compound")
		default:
			if i == 0 {
				return c, 0, selErr(t, "unexpected %q in selector", t.String())
			}
			c.text = compoundText(written[:i], typeEnd, universal)
			return c, i, unknown
		}
	}
	c.text = compoundText(written[:i], typeEnd, universal)
	return c, i, unknown
}

// typeSelector reads the type selector cs starts with, its namespace
// too, into c: where it ends, whether it is the universal selector, and
// the error for an element ui has none of, unmatched, or a namespace
// without a name after it.
func (c *Compound) typeSelector(cs []Component) (int, bool, *SelectorError) {
	i, unknown := typeNamespace(cs)
	if i >= len(cs) {
		return i, false, unknown
	}
	switch t := cs[i]; {
	case t.Kind == Ident:
		tag, ok := dom.TagNamed(asciiLower(t.Text))
		if !ok {
			tag, c.name = dom.Unknown, asciiLower(t.Text)
		}
		c.Tag = tag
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
func attrWritten(b Component, a Attr) Component {
	text := identifier(a.Name)
	if anyNamespace(trim(b.Args)) {
		text = "*|" + text
	}
	if a.HasValue {
		op := string(a.Op) + "="
		if a.Op == '=' {
			op = "="
		}
		text += op + inQuotes(a.Value)
	}
	switch {
	case a.Fold:
		text += " i"
	case a.Strict:
		text += " s"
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

// inQuotes is s as a CSS string in double quotes, its quotes and
// backslashes escaped.
func inQuotes(s string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
	return `"` + escaped + `"`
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
			b.WriteString(identifier(c.Text))
		case Hash:
			b.WriteString("#" + identifier(c.Text))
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
func isNth(kind pseudoKind) bool {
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
func pseudoWritten(after Component, p pseudo) Component {
	switch {
	case isNth(p.kind):
		return nthWritten(after, p)
	case after.Kind == Function && listsSelectors(p.kind):
		return listWritten(after, p)
	}
	return after
}

// listsSelectors reports whether kind is a pseudo-class given selectors,
// which CSSOM writes from them: :is(), :where(), :not() and :has().
func listsSelectors(kind pseudoKind) bool {
	return kind == pseudoIs || kind == pseudoWhere || kind == pseudoNot || kind == pseudoHas
}

// listWritten is the function fn of :is() or its kin as a selector is
// written back: its name in lower case, its selectors each written and
// joined by ", "; :has()'s relative selectors without their scope.
func listWritten(fn Component, p pseudo) Component {
	forgiving := p.kind == pseudoIs || p.kind == pseudoWhere
	written := make([]string, len(p.sels))
	for i, sel := range p.sels {
		if p.kind == pseudoHas {
			written[i] = relativeText(sel)
		} else {
			written[i] = sel.String()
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
		s, err := parseComplex(part)
		if err == nil && s.PseudoElement == "" {
			written = append(written, s.String())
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
	rest := Selector{Compounds: sel.Compounds[1:], Combinators: sel.Combinators[1:], PseudoElement: sel.PseudoElement}
	lead := strings.TrimSpace(sel.Combinators[0].String())
	if lead == "" {
		return rest.String()
	}
	return lead + " " + rest.String()
}

// nthWritten is the function fn of :nth-child() or its kin as a selector
// is written back: its name in lower case, its argument in the shortest
// form of p's A and B.
func nthWritten(fn Component, p pseudo) Component {
	argument := Component{Token: Token{Kind: Delim, Text: anPlusBText(p.a, p.b)}}
	fn.Text = asciiLower(fn.Text)
	fn.Args = []Component{argument}
	return fn
}

func parsePseudo(cs []Component) (pseudo, int, *SelectorError) {
	if len(cs) < 2 {
		return pseudo{}, 0, selErr(cs[0], "expected a pseudo-class after ':'")
	}
	t := cs[1]
	switch t.Kind {
	case Colon:
		if len(cs) > 2 && (cs[2].Kind == Ident || cs[2].Kind == Function) {
			name := asciiLower(cs[2].Text)
			if _, ok := pseudoElements[name]; ok {
				return pseudo{}, 0, selErr(t, "::%s must end its selector: nothing may follow a pseudo-element", name)
			}
			return pseudo{}, 0, selErr(t, "unknown pseudo-element ::%s", name)
		}
		return pseudo{}, 0, selErr(t, "expected a pseudo-element after '::'")
	case Ident:
		return pseudoClass(t)
	case Function:
		return pseudoFunction(t)
	case EOF, AtKeyword, Hash, String, BadString, URL, BadURL, Delim, Number, Percentage, Dimension, Whitespace, CDO, CDC,
		Semicolon, Comma, LBracket, RBracket, LParen, RParen, LBrace, RBrace:
		// nothing special for these tokens
	}
	return pseudo{}, 0, selErr(t, "expected a pseudo-class after ':'")
}

// pseudoClass reads the pseudo-class a name after ':' is.
func pseudoClass(t Component) (pseudo, int, *SelectorError) {
	name := asciiLower(t.Text)
	if pseudoElements[name].legacy {
		return pseudo{}, 0, selErr(t, ":%s must end its selector: nothing may follow a pseudo-element", name)
	}
	if st, ok := stateNames[name]; ok {
		return pseudo{kind: pseudoState, state: st}, 2, nil
	}
	switch name {
	case "first-child":
		return pseudo{kind: pseudoFirstChild}, 2, nil
	case "last-child":
		return pseudo{kind: pseudoLastChild}, 2, nil
	case "root":
		return pseudo{kind: pseudoRoot}, 2, nil
	case kwScope:
		return pseudo{kind: pseudoScope, named: true}, 2, nil
	case "link", classAnyLink:
		return pseudo{kind: pseudoLink}, 2, nil
	case "visited":
		return pseudo{kind: pseudoVisited}, 2, nil
	case "enabled":
		return pseudo{kind: pseudoEnabled}, 2, nil
	case "only-child":
		return pseudo{kind: pseudoOnlyChild}, 2, nil
	case "first-of-type":
		return pseudo{kind: pseudoFirstOfType}, 2, nil
	case "last-of-type":
		return pseudo{kind: pseudoLastOfType}, 2, nil
	case "only-of-type":
		return pseudo{kind: pseudoOnlyOfType}, 2, nil
	case "read-only":
		return pseudo{kind: pseudoReadOnly}, 2, nil
	case "read-write":
		return pseudo{kind: pseudoReadWrite}, 2, nil
	case "indeterminate":
		return pseudo{kind: pseudoIndeterminate}, 2, nil
	case "required":
		return pseudo{kind: pseudoRequired}, 2, nil
	case "optional":
		return pseudo{kind: pseudoOptional}, 2, nil
	case listBoxClass:
		return pseudo{kind: pseudoListBox}, 2, nil
	case "heading":
		return pseudo{kind: pseudoHeading}, 2, nil
	case "autofill", "-webkit-autofill", "window-inactive":
		// matching nothing: no field is filled in, and an element is never
		// inactive, only its ::selection
		return pseudo{kind: pseudoVisited}, 2, nil
	case hostClass, hasSlottedClass:
		// matching nothing: ui has no shadow trees, so no host and no slot
		return pseudo{kind: pseudoShadow}, 2, nil
	}
	return pseudo{}, 0, selErr(t, "the :%s pseudo-class is not supported", name)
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
func shadowPseudo(t Component, name string) (pseudo, int, *SelectorError) {
	args := trim(t.Args)
	if len(args) == 0 {
		return pseudo{}, 0, selErr(t, ":%s() is empty", name)
	}
	if name == stateClass {
		if len(args) != 1 || args[0].Kind != Ident {
			return pseudo{}, 0, selErr(t, ":state() takes one identifier")
		}
		return pseudo{kind: pseudoVisited}, 2, nil
	}
	sels, err := parseSelectors(args)
	if err != nil && !err.unmatched {
		return pseudo{}, 0, err
	}
	single := name != hasSlottedClass
	if single && len(sels) != 1 {
		return pseudo{}, 0, selErr(t, ":%s() takes one compound selector", name)
	}
	for _, sel := range sels {
		if sel.PseudoElement != "" || len(sel.Compounds) != 1 || single && !compoundWithin(sel.Compounds[0]) {
			return pseudo{}, 0, selErr(t, ":%s() takes compound selectors", name)
		}
	}
	return pseudo{kind: pseudoShadow}, 2, nil
}

// compoundWithin reports whether the pseudo-classes of c hold compound
// selectors alone, as :host()'s argument must: a forgiving :is() or
// :where() may hold a complex one, which it drops, a :not() may not.
func compoundWithin(c Compound) bool {
	for _, p := range c.pseudos {
		if p.kind == pseudoIs || p.kind == pseudoWhere {
			continue
		}
		for _, sel := range p.sels {
			if len(sel.Compounds) != 1 || !compoundWithin(sel.Compounds[0]) {
				return false
			}
		}
	}
	return true
}

// pseudoFunction reads the pseudo-class a function after ':' is.
func pseudoFunction(t Component) (pseudo, int, *SelectorError) {
	name := asciiLower(t.Text)
	if kind, counts := nthKinds[name]; counts {
		a, b, ok := anPlusB(t.Args)
		if !ok {
			return pseudo{}, 0, selErr(t, ":%s() takes odd, even or An+B", name)
		}
		return pseudo{kind: kind, a: a, b: b}, 2, nil
	}
	switch name {
	case "is":
		return pseudo{kind: pseudoIs, sels: forgiving(t.Args)}, 2, nil
	case "where":
		return pseudo{kind: pseudoWhere, sels: forgiving(t.Args)}, 2, nil
	case "has":
		rels, err := relatives(t)
		return pseudo{kind: pseudoHas, sels: rels}, 2, err
	case "lang":
		if v := trim(t.Args); len(v) == 1 && v[0].Kind == Ident {
			return pseudo{kind: pseudoLang, lang: v[0].Text}, 2, nil
		}
		return pseudo{}, 0, selErr(t, ":lang() takes one language range, as an identifier")
	case "dir":
		if v := trim(t.Args); len(v) == 1 && v[0].Kind == Ident {
			return pseudo{kind: pseudoDir, dir: asciiLower(v[0].Text)}, 2, nil
		}
		return pseudo{}, 0, selErr(t, ":dir() takes ltr or rtl")
	case "heading":
		levels, ok := headingLevels(t.Args)
		if !ok {
			return pseudo{}, 0, selErr(t, ":heading() takes integers, separated by commas")
		}
		return pseudo{kind: pseudoHeading, levels: levels}, 2, nil
	case stateClass, hostClass, hostContextClass, hasSlottedClass:
		return shadowPseudo(t, name)
	case "not":
	default:
		return pseudo{}, 0, selErr(t, "the :%s() pseudo-class is not supported", name)
	}
	if len(trim(t.Args)) == 0 {
		return pseudo{}, 0, selErr(t, ":not() is empty")
	}
	sels, err := parseSelectors(t.Args)
	if err != nil {
		err.unmatched = false
		return pseudo{}, 0, err
	}
	for _, s := range sels {
		if s.PseudoElement != "" {
			return pseudo{}, 0, selErr(t, "::%s in :not()", s.PseudoElement)
		}
	}
	return pseudo{kind: pseudoNot, sels: sels}, 2, nil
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
		lead := Descendant
		if c := part[0]; c.Kind == Delim {
			switch c.Text {
			case ">":
				lead = Child
			case "+":
				lead = Next
			case "~":
				lead = Later
			}
			if lead != Descendant {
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
		case s.PseudoElement != "":
			return nil, selErr(t, "::%s in :has()", s.PseudoElement)
		}
		if err = dropHas(s, t); err != nil {
			return nil, err
		}
		s.Compounds = append([]Compound{{pseudos: []pseudo{{kind: pseudoScope}}}}, s.Compounds...)
		s.Combinators = append([]Combinator{lead}, s.Combinators...)
		out = append(out, s)
	}
	return out, nil
}

// dropHas leaves the selectors holding a :has() out of the :is() and
// :where() of s, a selector :has() was given, and refuses one that stands
// elsewhere in it.
func dropHas(s Selector, at Component) *SelectorError {
	for i := range s.Compounds {
		c := &s.Compounds[i]
		for j := range c.pseudos {
			p := &c.pseudos[j]
			switch p.kind {
			case pseudoHas:
				return selErr(at, ":has() inside :has()")
			case pseudoIs, pseudoWhere:
				p.sels = slices.DeleteFunc(p.sels, func(n Selector) bool { return dropHas(n, at) != nil })
			case pseudoNot:
				for _, n := range p.sels {
					if err := dropHas(n, at); err != nil {
						return err
					}
				}
			case pseudoState, pseudoFirstChild, pseudoLastChild, pseudoRoot, pseudoNthChild, pseudoLink, pseudoVisited,
				pseudoShadow,
				pseudoEnabled, pseudoOnlyChild, pseudoNthLastChild, pseudoFirstOfType, pseudoLastOfType, pseudoOnlyOfType,
				pseudoNthOfType, pseudoNthLastOfType, pseudoScope, pseudoLang, pseudoReadOnly, pseudoReadWrite,
				pseudoIndeterminate, pseudoRequired, pseudoOptional, pseudoDir, pseudoListBox, pseudoHeading:
			}
		}
	}
	return nil
}

// caselessAttrs are the attributes whose values a selector compares
// whatever the case on an HTML element: Chrome's list, HTML 4's.
//
//nolint:gochecknoglobals // lookup table
var caselessAttrs = func() map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields(`accept accept-charset align alink axis bgcolor charset checked clear codetype
		color compact declare defer dir direction disabled enctype face frame hreflang http-equiv lang language link
		media method multiple nohref noresize noshade nowrap readonly rel rev rules scope scrolling selected shape
		target text type valign valuetype vlink`) {
		set[name] = true
	}
	return set
}()

//nolint:gochecknoglobals // lookup table
var nthKinds = map[string]pseudoKind{
	"nth-child": pseudoNthChild, "nth-last-child": pseudoNthLastChild,
	"nth-of-type": pseudoNthOfType, "nth-last-of-type": pseudoNthLastOfType,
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
		if s, err := parseComplex(part); err == nil && s.PseudoElement == "" {
			out = append(out, s)
		}
	}
	return out
}

// parseAttr reads [name], [name="value"] and the other matchers (~=, |=,
// ^=, $=, *=), with the i flag or the s flag, which compares an
// attribute HTML compares whatever the case with it, as CSS has it.
func parseAttr(b Component) (Attr, *SelectorError) {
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

func parseAttrName(b Component, v []Component) (Attr, *SelectorError) {
	if len(v) == 0 || v[0].Kind != Ident {
		return Attr{}, selErr(b, "expected an attribute name in [ ]")
	}
	a := Attr{Name: asciiLower(v[0].Text), Op: '='}
	a.caseless = caselessAttrs[a.Name]
	if len(v) == 1 {
		return a, nil
	}
	i := 1
	if v[i].Kind == Delim && len(v[i].Text) == 1 && strings.ContainsAny(v[i].Text, "^$*|~") {
		a.Op = v[i].Text[0]
		i++
	}
	if i >= len(v) || v[i].Kind != Delim || v[i].Text != "=" {
		at := v[min(i, len(v)-1)]
		return Attr{}, selErr(at, "unexpected %q in [ ]", at.String())
	}
	i++
	if i >= len(v) || v[i].Kind != Ident && v[i].Kind != String {
		return Attr{}, selErr(b, "expected [%s=value]", a.Name)
	}
	a.Value, a.HasValue = v[i].Text, true
	switch rest := v[i+1:]; {
	case len(rest) == 0:
	case len(rest) == 1 && isWord(rest[0], "i"):
		a.Fold = true
	case len(rest) == 1 && isWord(rest[0], "s"):
		a.caseless, a.Strict = false, true
	default:
		return Attr{}, selErr(rest[0], "unexpected %q in [ ]", rest[0].String())
	}
	return a, nil
}

// stateRead is a state a selector reads on an element other than its
// subject, :not(), :is() and :where() included: a change of it there may
// change what the selector matches.
type stateRead struct {
	states dom.State
	// on is the compound that reads it, after those holding it in a
	// pseudo-class of theirs on the same element, and subject the
	// selector's last.
	on      []*Compound
	subject *Compound
	// beside is set when the first combinator from on toward the subject
	// is a sibling's: the selector then matches among the elements after
	// the one in the state and under them, else under that one.
	beside bool
	rule   int
}

// names reports whether e has what the compounds reading the state name.
func (r *stateRead) names(e *dom.Node) bool {
	return !slices.ContainsFunc(r.on, func(c *Compound) bool { return !c.names(e) })
}

// stateReads calls add for each compound of s, and of the selectors its
// pseudo-classes hold, that reads states on an element other than s's
// subject, with on and beside as stateRead has them.
func (s Selector) stateReads(add func(on []*Compound, states dom.State, beside bool)) {
	s.readsFrom(nil, false, false, add)
}

// readsFrom is stateReads for a selector the compounds outer hold, whose
// subject stands above the one asked about (apart), or before it (apart
// and beside).
func (s Selector) readsFrom(outer []*Compound, apart, beside bool,
	add func(on []*Compound, states dom.State, beside bool)) {
	for i := range s.Compounds {
		c := &s.Compounds[i]
		on, away, before := append(slices.Clip(outer), c), apart, beside
		if i < len(s.Combinators) {
			on, away, before = on[len(outer):], true, s.Combinators[i].sibling()
		}
		var states dom.State
		for j := range c.pseudos {
			p := &c.pseudos[j]
			states |= p.reads()
			for _, n := range p.nested() {
				n.readsFrom(on, away, before, add)
			}
		}
		if away && states != 0 {
			add(on, states, before)
		}
	}
}

// reads is the state p itself tests.
func (p *pseudo) reads() dom.State {
	switch p.kind {
	case pseudoState:
		return p.state
	case pseudoEnabled, pseudoReadOnly, pseudoReadWrite:
		return dom.Disabled
	case pseudoIndeterminate:
		return dom.Indeterminate
	case pseudoFirstChild, pseudoLastChild, pseudoRoot, pseudoNot, pseudoNthChild, pseudoLink, pseudoVisited,
		pseudoShadow, pseudoIs,
		pseudoWhere, pseudoOnlyChild, pseudoNthLastChild, pseudoFirstOfType, pseudoLastOfType, pseudoOnlyOfType,
		pseudoNthOfType, pseudoNthLastOfType, pseudoHas, pseudoScope, pseudoLang, pseudoRequired, pseudoOptional,
		pseudoDir, pseudoListBox, pseudoHeading:
	}
	return 0
}

// nested are the selectors p holds that read the element p is on, or
// elements round it: those of :not(), :is() and :where(), not :has()'s,
// whose elements are below or after it.
func (p *pseudo) nested() []Selector {
	if p.kind == pseudoHas {
		return nil
	}
	return p.sels
}

// beside reports whether the compound at i stands before a sibling
// combinator: what it reads on an element says what the elements after
// that one match.
func (s Selector) beside(i int) bool {
	return i < len(s.Combinators) && s.Combinators[i].sibling()
}

// besideKeys are the classes, ids and attributes s reads on an element
// before a sibling combinator, keyed as dom.Pipeline.Changed.
func (s Selector) besideKeys(add func(string)) {
	for i, c := range s.Compounds {
		if s.beside(i) {
			c.keys(add)
		}
		for _, p := range c.pseudos {
			for _, n := range p.nested() {
				n.besideKeys(add)
				if s.beside(i) {
					for _, nc := range n.Compounds {
						nc.keys(add)
					}
				}
			}
		}
	}
}

// Places are which reads of a child's place among its siblings some
// selector makes above its subject: placeAfter what a change before a
// child moves (:first-child, :nth-child(), :first-of-type,
// :nth-of-type()), placeLast whether it is last (:last-child), placeOnly
// whether it is alone (:only-child), and placeBefore what a change after
// a child moves (:nth-last-child(), the last and only of a type).
type places uint8

const (
	placeAfter places = 1 << iota
	placeLast
	placeOnly
	placeBefore
)

// placesAbove are the reads of a child's place s makes on an element other
// than its subject: in a compound above it, or in one a pseudo-class of
// those holds.
func (s Selector) placesAbove() places {
	var out places
	for i, c := range s.Compounds {
		above := i < len(s.Compounds)-1
		for _, p := range c.pseudos {
			if above {
				out |= p.place()
			}
			for _, n := range p.nested() {
				if above {
					for _, nc := range n.Compounds {
						out |= nc.places()
					}
				}
				out |= n.placesAbove()
			}
		}
	}
	return out
}

// lastAbove calls add with each compound of s that reads :last-child on
// an element other than its subject: above it, or in a pseudo-class of
// a compound above it or of its own.
func (s Selector) lastAbove(add func(*Compound)) {
	for i := range s.Compounds {
		c := &s.Compounds[i]
		above := i < len(s.Compounds)-1
		if above && c.places()&placeLast != 0 {
			add(c)
		}
		for _, p := range c.pseudos {
			for _, n := range p.nested() {
				if above {
					for j := range n.Compounds {
						if n.Compounds[j].places()&placeLast != 0 {
							add(&n.Compounds[j])
						}
					}
				}
				n.lastAbove(add)
			}
		}
	}
}

// places are the reads of its element's place among its siblings c makes.
func (c Compound) places() places {
	var out places
	for _, p := range c.pseudos {
		out |= p.place()
	}
	return out
}

// place is the read of its element's place among its siblings p makes.
func (p *pseudo) place() places {
	switch p.kind {
	case pseudoFirstChild, pseudoNthChild, pseudoFirstOfType, pseudoNthOfType:
		return placeAfter
	case pseudoLastChild:
		return placeLast
	case pseudoOnlyChild:
		return placeOnly
	case pseudoNthLastChild, pseudoLastOfType, pseudoOnlyOfType, pseudoNthLastOfType:
		return placeBefore
	case pseudoState, pseudoRoot, pseudoNot, pseudoLink, pseudoVisited, pseudoShadow, pseudoIs, pseudoWhere,
		pseudoEnabled, pseudoReadOnly, pseudoReadWrite, pseudoIndeterminate, pseudoHas, pseudoScope, pseudoLang,
		pseudoRequired, pseudoOptional, pseudoDir, pseudoListBox, pseudoHeading:
	}
	return 0
}

// siblings reports whether s has a sibling combinator.
func (s Selector) siblings() bool {
	for i, c := range s.Compounds {
		if s.beside(i) {
			return true
		}
		for _, p := range c.pseudos {
			if slices.ContainsFunc(p.nested(), Selector.siblings) {
				return true
			}
		}
	}
	return false
}

// aboveKeys adds the classes, ids and attributes s reads in a compound
// above its subject, keyed as dom.Pipeline.Changed: a change of those
// on an element can restyle its descendants.
func (s Selector) aboveKeys(add func(string)) {
	for i, c := range s.Compounds {
		above := i < len(s.Compounds)-1
		if above {
			c.keys(add)
		}
		for _, p := range c.pseudos {
			for _, n := range p.nested() {
				if above {
					for _, nc := range n.Compounds {
						nc.keys(add)
					}
				} else {
					n.aboveKeys(add)
				}
			}
		}
	}
}

func (c Compound) keys(add func(string)) {
	for _, id := range c.IDs {
		add("#" + id)
	}
	for _, cl := range c.Classes {
		add("." + cl)
	}
	for _, a := range c.Attrs {
		add("[" + a.Name)
	}
	for _, p := range c.pseudos {
		for _, k := range p.attrs() {
			add(k)
		}
	}
}

// attrs are the attributes p reads, keyed as dom.Pipeline.Changed.
func (p *pseudo) attrs() []string {
	switch p.kind {
	case pseudoLang:
		return []string{langChanged}
	case pseudoReadOnly, pseudoReadWrite:
		return []string{"[readonly", "[disabled", "[type", "[contenteditable"}
	case pseudoIndeterminate:
		return []string{"[value"}
	case pseudoRequired, pseudoOptional:
		return []string{"[required", "[type"}
	case pseudoDir:
		return []string{"[dir"}
	case pseudoListBox:
		return []string{"[multiple", "[size"}
	case pseudoHeading:
		return []string{headingOffsetChanged, headingResetChanged}
	case pseudoState, pseudoFirstChild, pseudoLastChild, pseudoRoot, pseudoNot, pseudoNthChild, pseudoLink, pseudoShadow,
		pseudoVisited, pseudoIs, pseudoWhere, pseudoEnabled, pseudoOnlyChild, pseudoNthLastChild, pseudoFirstOfType,
		pseudoLastOfType, pseudoOnlyOfType, pseudoNthOfType, pseudoNthLastOfType, pseudoHas, pseudoScope:
	}
	return nil
}

// walk calls fn for each compound of s and of the selectors its
// pseudo-classes hold, :has()'s included.
func (s Selector) walk(fn func(c *Compound)) {
	for i := range s.Compounds {
		c := &s.Compounds[i]
		fn(c)
		for _, p := range c.pseudos {
			for _, n := range p.sels {
				n.walk(fn)
			}
		}
	}
}

// awayReads calls key and state for what s, a selector a pseudo-class
// holds, reads on an element other than its subject (its compounds before
// the last, and what they hold), and for what the selectors its subject's
// pseudo-classes hold read so: in a :has(), those may be elements above
// or beside the one the :has() is on.
func (s Selector) awayReads(key func(string), state func(dom.State)) {
	last := len(s.Compounds) - 1
	for i := range s.Compounds {
		c := &s.Compounds[i]
		if i < last {
			Selector{Compounds: s.Compounds[i : i+1]}.walk(func(c *Compound) {
				c.keys(key)
				for j := range c.pseudos {
					state(c.pseudos[j].reads())
				}
			})
			continue
		}
		for j := range c.pseudos {
			for _, n := range c.pseudos[j].nested() {
				n.awayReads(key, state)
			}
		}
	}
}

// hasReads calls add for each :has() of s, and of the selectors its
// pseudo-classes hold, with the compounds the element it is tested on
// must name (as stateRead's on), and whether that element stands above
// s's subject (away) or before it (away and beside).
func (s Selector) hasReads(add func(on []*Compound, rels []Selector, away, beside bool)) {
	s.hasFrom(nil, false, false, add)
}

// hasFrom is hasReads for a selector the compounds outer hold, as
// readsFrom.
func (s Selector) hasFrom(outer []*Compound, apart, beside bool,
	add func(on []*Compound, rels []Selector, away, beside bool)) {
	for i := range s.Compounds {
		c := &s.Compounds[i]
		on, away, before := append(slices.Clip(outer), c), apart, beside
		if i < len(s.Combinators) {
			on, away, before = on[len(outer):], true, s.Combinators[i].sibling()
		}
		for j := range c.pseudos {
			p := &c.pseudos[j]
			if p.kind == pseudoHas {
				add(on, p.sels, away, before)
			}
			for _, n := range p.nested() {
				n.hasFrom(on, away, before, add)
			}
		}
	}
}

// asciiLower is s with its ASCII letters lowered, as CSS folds the case of
// names: no other letter, such as the Kelvin sign, stands for one of them.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// asciiEqualFold reports whether a and b are equal but for the case of
// their ASCII letters.
func asciiEqualFold(a, b string) bool { return asciiLower(a) == asciiLower(b) }
