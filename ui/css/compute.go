package css

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"unique"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/counterstyles"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/selectors"
)

//nolint:gochecknoglobals // the user agent sheet and initial style, built once and shared
var (
	agentOnce    sync.Once
	agentSheet   *Sheet
	browserOnce  sync.Once
	browserSheet *Sheet
	// ownFamilySheets are the two sheets of a Document whose initial family is
	// its own, plain and a browser's.
	ownFamilyOnce   [2]sync.Once
	ownFamilySheets [2]*Sheet
	initial         = initialStyle()
)

// initialStyle is style.Initial with the initial values it leaves out:
// border widths are medium, used only under a border-style (finish),
// outline-width is medium whatever outline-style says, as in Chrome,
// corners are 0, the transform and object origins are percentages, and
// the gap rules' insets 0px.
func initialStyle() *computed.Computed {
	c := computed.Initial()
	c.Border = computed.Sides[float32]{Top: 3, Right: 3, Bottom: 3, Left: 3}
	c.BorderWidth = c.Border
	c.OutlineWidth = 3
	c.ColumnRuleWidth = 3
	c.RowRuleWidth = 3
	c.OwnGrid().Lanes.Normal = true
	c.OwnGrid().FitTolerance.Normal = true
	zero := computed.Size[computed.Length]{Width: computed.Px(0), Height: computed.Px(0)}
	c.Radius = computed.Corners[computed.Size[computed.Length]]{TopLeft: zero, TopRight: zero, BottomRight: zero,
		BottomLeft: zero}
	half := computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}
	c.TransformOrigin = computed.Size[computed.Length]{Width: half, Height: half}
	c.PerspectiveOrigin = c.TransformOrigin
	c.AccentAuto, c.CaretAuto = true, true
	c.ObjectPosition = computed.BackgroundPosition{X: half, Y: half}
	c.CornerShapes = computed.Corners[float32]{TopLeft: 1, TopRight: 1, BottomRight: 1, BottomLeft: 1}
	noInset := computed.RuleInset{Length: computed.Px(0)}
	insets := computed.RuleInsets{CapStart: noInset, CapEnd: noInset, JunctionStart: noInset, JunctionEnd: noInset}
	c.ColumnRuleInsets = insets
	c.RowRuleInsets = insets
	c.OwnRare().BorderImage.Text = kwNone
	c.OwnRare().MaskBorder.Image.Text = kwNone
	return c
}

func userAgent() *Sheet {
	agentOnce.Do(func() {
		s, warns := Parse("user-agent.css", Default)
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the user-agent sheet: ", warns))
		}
		agentSheet = s
	})
	return agentSheet
}

// rootFamily is the family the user-agent sheet gives html, ember's Go.
const rootFamily = `font-family: "Go", sans-serif; `

// ownFamilyAgent is the user-agent sheet of a Document whose initial
// font-family is its own: without rootFamily, as Chrome's names no
// family, so a page that names none draws in it.
func ownFamilyAgent(browser bool) *Sheet {
	i := 0
	text := Default
	if browser {
		i = 1
		text += BrowserDefault
	}
	ownFamilyOnce[i].Do(func() {
		text = strings.Replace(text, rootFamily, "", 1)
		s, warns := Parse("user-agent.css", text)
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the user-agent sheet without its family: ", warns))
		}
		ownFamilySheets[i] = s
	})
	return ownFamilySheets[i]
}

// browserAgent is the user-agent sheet of a Document whose sheets are
// read as a browser's: Default, then BrowserDefault.
func browserAgent() *Sheet {
	browserOnce.Do(func() {
		s, warns := Parse("user-agent.css", Default+BrowserDefault)
		if len(warns) > 0 {
			panic(fmt.Sprint("css: the browser's user-agent sheet: ", warns))
		}
		browserSheet = s
	})
	return browserSheet
}

// Compute restyles the elements under root that changed since the last
// call: those flagged DirtyStyle, the subtrees under DirtyTree, and the
// descendants of any element whose style changed. Each gets
// dom.Data(n).Style, a text node its parent's, and loses both flags; an
// element whose style changed is flagged DirtyLayout. sheets are the
// author's, after Default. The warnings are the style attributes'. Their
// @media rules are answered for a viewport of no size: a Document's are
// answered for its own, through Transitions.
func Compute(root *dom.Node, sheets []*Sheet) []Warning {
	all := append([]*Sheet{userAgent()}, sheets...)
	env := &measures{props: newRegistry(all, nil)}
	m := &matcher{off: mediaOff(all, Media{}), ranks: layerRanks(all), env: env}
	pm := &matcher{off: m.off, ranks: m.ranks, env: env}
	r := restyler{sheets: all, m: m, pm: pm, computed: new(int), env: env}
	r.run(root, false)
	return r.warns
}

type restyler struct {
	sheets []*Sheet
	// env is what lengths are measured against besides font sizes.
	env *measures
	// m matches and cascades elements, pm their pseudo-elements.
	m, pm *matcher
	// treeStates are the states some selector reads above its subject,
	// and besideStates those read before a sibling combinator: only a
	// change of those restyles an element's descendants, or the elements
	// after it and theirs, and of them the ones in reach.
	treeStates, besideStates dom.State
	// reach are the subjects of the selectors that read a state that
	// moved on an element above the one visited, or before one above.
	reach []*selectors.Compound
	// named are what the subjects can be of the selectors that read a
	// class, an id or an attribute that changed on an element above the
	// one visited (subjects).
	named []*subjects
	// siblings is set when some selector has a sibling combinator: a
	// change of what an element reads there (movesSiblings) or of its
	// parent's children restyles the elements after it and their subtrees.
	siblings bool
	// places are the reads of a child's place the selectors make above
	// their subjects (index.places).
	places selectors.Places
	// lastOn are what the elements can be whose being the last child a
	// selector reads above its subject (index.lastOn).
	lastOn []*subjects
	// anchors is set when some selector has a :has(), and hasBeside when
	// one reads after the element it is on: a change below or after an
	// element then flags it before the tree is visited (anchor).
	// hasStates are the states the :has() read, and empty is set when
	// some selector reads :empty, whose change on an element restyles it.
	anchors, hasBeside, empty bool
	hasStates, hasAwayStates  dom.State
	// computed counts the elements whose style was worked out.
	computed *int
	// la and lb are scratch styles for comparing what layout or
	// inheritance reads of two.
	la, lb *computed.Computed
	// spare is a style worked out and dropped, equal to the one its
	// element kept, which nothing holds: the next one worked out is
	// written over it (blank).
	spare *computed.Computed
	// ps is where the style of a pseudo-element that colours its
	// element's box (::placeholder, ::selection, ::backdrop) is worked
	// out, read, then dropped.
	ps *computed.Computed
	// ctxs are the contexts compute works elements out in, kept from one
	// element to the next, the first depth of them in use.
	ctxs  []*ctx
	depth int
	warns []Warning
	// changed, when set, is told of every element whose style changed
	// from an earlier one, and sets its Shown.
	changed func(n *dom.Node, old, next *computed.Computed)
	// over, when set, is what an element's animations set on its style;
	// keyframe, when set, are a keyframe's declarations to compute over
	// the cascade, under its !important declarations.
	over     func(n *dom.Node) []override
	keyframe []Declaration
	// transit, when set, is told of the style worked out with its
	// animations of every element that declares transitions or runs some
	// (transits), and returns what its transitions set on it.
	transit  func(n *dom.Node, next *computed.Computed) []override
	transits func(n *dom.Node) bool
	// afterChange, when set, is the style an element's transitions on Style run
	// to, nil while none runs: what its children's transitions read.
	afterChange func(n *dom.Node) *computed.Computed
	// overlay has scrolling boxes keep no gutter for their bars
	// (Transitions.OverlayScrollbars).
	overlay bool
	// viewport has the root's overflow, or body's, go to the viewport
	// (Transitions.ScrollingViewport).
	viewport bool
	// browser reads style attributes as a browser does
	// (Transitions.BrowserSheets).
	browser bool
	// shown, when set, is a text node's text as layout shows it, which
	// its first letter is taken from (Transitions.ShowText).
	shown func(text *dom.Node) string
	// before, after, marker, firstLine and firstLetter are set when some
	// sheet has a rule for the pseudo-element: only then is one looked for.
	before, after, marker, firstLine, firstLetter bool
	// styles are the sheets' counter styles, worked out when first asked
	// for (counterStyles).
	styles *counterstyles.Set
	// counts is set once an element counts: a numbered list item, a
	// counter property, or generated content of counters or quotes; and
	// recount when what the counters read may have changed.
	counts, recount bool
	// cache answers an element like one computed before (stylecache.go);
	// inCache is set by compute when the style it gives is the cache's,
	// answered or stored, which restyle never recycles, and stored is the
	// entry it stored it in, nil when answered.
	cache   *styleCache
	inCache bool
	stored  *cacheEntry
	// inlines keeps the parsed style attributes (inlineOf), and vars the
	// custom property maps of the elements alike (varscache.go).
	inlines *inlineCache
	vars    *varsCache
}

// run restyles the tree under root, all of it when stale, then counts
// its counters again where they may have moved.
// counterStyles are the counter styles of r's sheets.
func (r *restyler) counterStyles() *counterstyles.Set {
	if r.styles == nil {
		r.styles = authorStyles(r.sheets, Media{})
	}
	return r.styles
}

func (r *restyler) run(root *dom.Node, stale bool) {
	selectors.BeginPass()
	defer selectors.EndPass()
	defer r.dropAncestors()

	for _, s := range r.sheets {
		x := s.indexed()
		r.before = r.before || x.pseudos["before"] != nil
		r.after = r.after || x.pseudos["after"] != nil
		r.marker = r.marker || x.pseudos["marker"] != nil
		r.firstLine = r.firstLine || x.pseudos["first-line"] != nil
		r.firstLetter = r.firstLetter || x.pseudos["first-letter"] != nil
		r.siblings = r.siblings || x.siblings
		r.places |= x.places
		r.lastOn = append(r.lastOn, &x.lastOn)
		r.treeStates |= x.aboveStates
		r.besideStates |= x.besideStates
		r.anchors = r.anchors || len(x.has) > 0
		r.hasBeside = r.hasBeside || slices.ContainsFunc(x.has, func(h hasRead) bool { return h.beside })
		r.hasStates |= x.hasStates
		r.hasAwayStates |= x.hasAwayStates
		r.empty = r.empty || x.empty
	}
	if r.env == nil {
		r.env = &measures{}
	}
	r.env.root, r.env.browser = root, r.browser
	if stale {
		r.env.used, r.env.prefersRead, r.env.titleBarRead, r.env.inactiveRead = 0, false, false, false
		r.env.mediaRead = false
		clear(r.env.viewportReaders)
		r.env.viewportUnplaced = false
	} else if r.anchors && dom.Data(root).Style != nil {
		r.anchor(root)
	}
	r.walkAncestors(root)
	r.visit(root, nil, 0, stale, stale)
	r.dropAncestors()
	r.recount = r.recount || stale
	r.count(root)
	r.firsts(root)
}

// walkAncestors has r's matchers turn down, while the tree under root
// is visited, the selectors naming an ancestor no element above the one
// matched has: root's own ancestors are filed first.
func (r *restyler) walkAncestors(root *dom.Node) {
	if !filterAncestors {
		return
	}
	a := &ancestors{}
	var above []*dom.Node
	for p := root.Parent(); p != nil; p = p.Parent() {
		above = append(above, p)
	}
	for i := len(above) - 1; i >= 0; i-- {
		a.push(above[i])
	}
	r.m.anc = a
	if r.pm != nil {
		r.pm.anc = a
	}
}

// dropAncestors has r's matchers match without a filter again.
func (r *restyler) dropAncestors() {
	r.m.anc = nil
	if r.pm != nil {
		r.pm.anc = nil
	}
}

// countsOn reports a change of an element, as dom.Pipeline.Changed names
// it, that moves the counters: a child added or removed, or one of the
// attributes a list counts from.
func countsOn(key string) bool {
	return key == dom.Children || key == "[start" || key == "[reversed" || key == "[value"
}

// visit restyles n where it needs it, and its subtree, and reports
// whether n or a node below needs layout. Only then does n keep
// DirtyDescendant: a change paint alone shows leaves layout clean. force
// restyles n; deep restyles its whole subtree, as a change of an id, a
// class or an attribute some selector reads above its subject asks (one
// no selector reads there restyles n alone). Children added or removed
// restyle the children only. A state that moved restyles, of the elements
// under n, those the selectors reading it on n can match (reach).
func (r *restyler) visit(n *dom.Node, parent *computed.Computed, rem float32, force, deep bool) bool {
	data := dom.Data(n)
	if n.IsText() {
		data.Style = parent
		data.Shown = dom.Data(n.Parent()).Shown
		data.Dirty &^= dom.DirtyStyle | dom.DirtyTree
		return data.Dirty&dom.DirtyLayout != 0
	}
	dirty := data.Dirty
	moved := movedStates(n)
	if dirMoved(n, data) {
		force, deep = true, true
	}
	inherits := false
	if force || deep || r.unstyled(n, data, moved) {
		inherits = r.restyle(n, data, parent, rem)
		data.StyledDir = selectors.AutoDirection(n)
	}
	data.StyledState = n.State()
	data.Dirty &^= dom.DirtyStyle | dom.DirtyTree | dom.DirtyState
	if parent == nil {
		rem = data.Style.Font.Size
	}
	tree := dirty&dom.DirtyTree != 0
	if tree && slices.ContainsFunc(data.Changed, countsOn) {
		r.recount = true
	}
	kidsChanged := tree && slices.Contains(data.Changed, dom.Children)
	// A container Requery found resized restyles what it holds.
	requeried := r.env.requery[n]
	if requeried {
		delete(r.env.requery, n)
	}
	kidsDeep := deep || tree && r.readAbove(data.Changed) || kidsChanged && r.movesAll(n) || requeried
	deepFrom := r.deepFrom(n, data, kidsChanged && !kidsDeep)
	slotted := reopened(n, moved, tree, data.Changed)
	kidsForce := inherits || kidsDeep || kidsChanged || slotted
	named := len(r.named)
	if tree && !kidsDeep {
		r.names(data.Changed)
	}
	data.Changed = data.Changed[:0]
	reach := len(r.reach)
	if moved&r.treeStates != 0 {
		r.reaches(n, moved, false)
	}
	if !kidsForce && dirty&dom.DirtyDescendant == 0 && !force && len(r.reach) == 0 && len(r.named) == 0 {
		return data.Dirty&dom.DirtyLayout != 0
	}
	below := r.children(n, data.Style, rem, kidsForce, kidsDeep, deepFrom)
	r.reach = r.reach[:reach]
	r.named = r.named[:named]
	if below {
		data.Dirty |= dom.DirtyDescendant
	} else {
		data.Dirty &^= dom.DirtyDescendant
	}
	return below || data.Dirty&dom.DirtyLayout != 0
}

// reopened reports whether n is a details opened or closed, by its state
// or its open attribute: its content shows by that (closedSlot), whatever
// the sheets read.
func reopened(n *dom.Node, moved dom.State, tree bool, changed []string) bool {
	opened := moved&dom.Open != 0 || tree && slices.Contains(changed, "[open")
	return opened && n.Behaviour() == dom.Disclosure
}

// unstyled reports whether n, of pipeline data, whose states moved, needs
// its style worked out again for itself.
func (r *restyler) unstyled(n *dom.Node, data *dom.Pipeline, moved dom.State) bool {
	return data.Dirty&dom.DirtyStyle != 0 || data.Style == nil || r.reached(n) || r.namedBy(n) ||
		r.empty && moved&dom.Empty != 0
}

// dirMoved reports whether n, of dir="auto" or a bdi, reads another
// direction from the text below it than when it was styled: what :dir()
// answers in its subtree changed.
func dirMoved(n *dom.Node, data *dom.Pipeline) bool {
	return data.StyledDir != "" && data.Dirty&(dom.DirtyDescendant|dom.DirtyTree) != 0 &&
		selectors.AutoDirection(n) != data.StyledDir
}

// children visits n's children, whose parent's style is parent, and
// reports whether one or a node below needs layout. What a sibling
// combinator reads on one restyles those after it: all of them and
// their subtrees for an id, a class or an attribute, those in reach for
// a state.
func (r *restyler) children(n *dom.Node, parent *computed.Computed, rem float32, force, deep bool, deepFrom int) bool {
	if a := r.m.anc; a != nil {
		a.push(n)
		defer a.pop()
	}
	below := false
	for i, c := range n.Children() {
		if i == deepFrom {
			force, deep = true, true
		}
		after := r.siblings && r.movesSiblings(c)
		beside := movedStates(c) & r.besideStates
		if r.visit(c, parent, rem, force, deep) {
			below = true
		}
		if after {
			force, deep = true, true
		}
		if beside != 0 {
			r.reaches(c, beside, true)
		}
	}
	return below
}

// restyle computes n's style again, and reports whether what its
// children inherit changed.
func (r *restyler) restyle(n *dom.Node, data *dom.Pipeline, parent *computed.Computed, rem float32) bool {
	s := r.compute(n, parent, rem)
	*r.computed++
	if s.ContainerType != computed.ContainerNormal || s.ContainerScrollState {
		r.env.contain(n)
	}
	old := data.Style
	if old != nil && old.Equal(s) {
		switch {
		case r.stored != nil:
			r.stored.style, r.spare = old, s
		case !r.inCache:
			r.spare = s
		}
		r.generate(n, data, rem)
		return false
	}
	data.Style = s
	if r.changed != nil {
		r.changed(n, old, s)
	} else {
		data.Shown = s
	}
	inherits := old == nil || r.inheritedChanged(old, s) || old.OverflowPropagated != s.OverflowPropagated
	if old == nil || r.layoutChanged(old, s) {
		data.Dirty |= dom.DirtyLayout
		r.recount = true
	}
	r.generate(n, data, rem)
	return inherits
}

// layoutChanged reports whether a and b differ in what layout reads: not
// in colours, backgrounds, borders' looks, shadows or opacity, which
// paint reads through Shown. Transforms are read by both: their own
// values grow a scroller's overflow, and their animations repaint. So is
// image-orientation: none swaps a turned picture's sides, and
// object-view-box is a picture's natural size.
func (r *restyler) layoutChanged(a, b *computed.Computed) bool {
	return !a.LayoutEqual(b)
}

// inheritedChanged reports whether a and b differ in what an element's
// children take from it: its inherited properties and custom properties,
// the longhands some declaration inherits explicitly, or anything at all
// where a shorthand does.
func (r *restyler) inheritedChanged(a, b *computed.Computed) bool {
	if explicitInherit(r.sheets) {
		return true
	}
	if a.Text != b.Text && !a.Text.Equal(b.Text) {
		return true
	}
	if (a.CurrentColor^b.CurrentColor)&inheritedCurrent != 0 || !maps.Equal(a.Vars, b.Vars) ||
		!maps.Equal(a.Tainted, b.Tainted) {
		return true
	}
	return r.explicitlyInheritedChanged(a, b)
}

// explicitlyInheritedChanged reports whether a and b differ in a longhand
// that isn't inherited and that some sheet sets to inherit, which a
// child reads off its parent as if it were.
func (r *restyler) explicitlyInheritedChanged(a, b *computed.Computed) bool {
	started := false
	for _, s := range r.sheets {
		for _, name := range s.indexed().inherited {
			if !started {
				computed.Reset(&r.la)
				computed.Reset(&r.lb)
				started = true
			}
			p := props[name]
			p.inherit(r.la, a)
			p.inherit(r.lb, b)
		}
	}
	return started && !r.la.Equal(r.lb)
}

// explicitInherit reports whether some declaration in sheets (the user
// agent's first) sets a shorthand or a custom property to inherit.
func explicitInherit(sheets []*Sheet) bool {
	return slices.ContainsFunc(sheets, func(s *Sheet) bool { return s.indexed().inherits })
}

// ctx is one element's computation.
type ctx struct {
	c, parent *computed.Computed
	em, rem   float32
	// randomProp is the property whose declaration is being
	// substituted, and earlyAt how many random()s its typed attr()s
	// gave, keyed ua-early-<property>-<n>.
	randomProp string
	earlyAt    int
	// calls counts the custom functions the declaration calls, and
	// invocation names the one being called, which an element-scoped
	// random() in it is keyed to besides the element.
	calls      int
	invocation string
	// randomAt counts the random()s the declaration's if() conditions
	// read.
	randomAt int
	// wrapNumbers has a random() worked out to a number other than an
	// integer written in calc(), for a grammar of integers.
	wrapNumbers bool
	// env is what the units of a font and of the viewport are measured
	// against, and u those of the length being read.
	env *measures
	u   Units
	// sized and lined are set once the element's font-size and its
	// line-height are known: until then the units of the font and lh read
	// the parent's. root is set for the root, whose root units are its own.
	sized, lined, root bool
	// fontRead is set once a registered custom property read a unit of
	// the element's font, lineRead once one read lh.
	fontRead, lineRead bool
	vars               map[string][]Component
	// frames are the custom functions being called, the innermost last.
	frames []*frame
	// inContent is set while content's value is substituted, whose attr()
	// of a name alone content reads itself.
	inContent bool
	// readTainted is set while an if() is answered once one of its
	// conditions read a tainted value (taint.go).
	readTainted bool
	// inherited are the custom properties the element starts from.
	inherited map[string]string
	resolving map[string]bool
	// stack are the custom properties being resolved, the innermost last,
	// after font-size or line-height while their var()s are; cyclic are
	// those found in a cycle, which compute as invalid.
	stack     []string
	cyclic    map[string]bool
	raw       map[string]*Declaration
	trans     [5][]Component
	anims     [8][]Component
	composite []Component
	// over is what the element's animations set on its style; transit is
	// the restyler's, for moving, which runs transitions when transits is
	// set.
	over     []override
	transit  func(n *dom.Node, next *computed.Computed) []override
	moving   *dom.Node
	transits bool
	// afterParent is the style the parent's transitions run to, while
	// some run on what its children inherit: their own transitions start
	// from the style worked out under it.
	afterParent *computed.Computed
	// base is where the sheet the declaration being applied came from is.
	base     *rules.Origin
	expanded map[*Declaration]map[string][]Component
	// beyondVars is set while a substitution reads something else than
	// the element's custom properties (env(), if(), attr(), a custom
	// function): its result is the element's own (substituted).
	beyondVars bool
	// overlay is the restyler's: scrollbars keep no gutter.
	overlay bool
	// late is what the element noted of the questions a late value asked
	// while it was settled (late.go).
	late lateAsks
	// cacheable is set for an element the cache may hold, key its key,
	// and perNode once its style read something of the element itself
	// (attr(), container units…), which keeps it out. pending are the
	// overrides its transitions gave on the cached style, applied in
	// place of asking again.
	cacheable, perNode bool
	key                cacheKey
	pending            []override
	// kept is the context's scratch style: where cascaded keeps the style
	// before the longhands, to apply them again with what the
	// transitions give (one for each depth, kept from one element to the
	// next by takeCtx).
	kept *computed.Computed
	// varsCache shares the custom property maps (varscache.go); varsKey
	// is the element's key in it once varsKeyed.
	varsCache *varsCache
	varsKey   varsKey
	varsKeyed bool
	// toViewport is set for the root and for its body where the viewport
	// scrolls: the two whose overflow it may take.
	toViewport bool
	// node is the element, which attr() reads, and self is set for its
	// pseudo-element, whose container may be the element itself.
	node *dom.Node
	self bool
	// flow is the cascade's: the writing-mode and direction the
	// element's logical declarations are placed by.
	flow flow
}

// leading are the longhands the others read, in the order they are
// applied before them: writing-mode and direction, the sides the logical
// ones stand on, color-scheme, which resolves the colours, the
// font's family, style and weight, which its own units measure, then
// font-size (em), line-height (lh) and color (currentcolor).
//
//nolint:gochecknoglobals,goconst // a fixed list
var leading = []string{
	propWritingMode, propDirection, propColorScheme, "font-family", "font-style", "font-weight", "font-stretch",
	propFontSize, "line-height", "color",
}

// colored are the longhands whose values take colours, where a system
// colour's name and light-dark() are resolved in the element's scheme: by
// the longhand itself where it is described (the colour longhands), by a
// rewrite of the value before it is set where it is not.
//
//nolint:gochecknoglobals,goconst // a fixed set
var colored = map[string]bool{
	"color": true, "background-color": true, "background-image": true, "border-top-color": true,
	"border-right-color": true, "border-bottom-color": true, "border-left-color": true, "border-image-source": true,
	"outline-color": true, "text-decoration-color": true, "column-rule-color": true, "row-rule-color": true,
	"accent-color": true, propEmphasisColor: true,
	"caret-color": true, "box-shadow": true, "text-shadow": true, "mask-image": true, "filter": true,
	"backdrop-filter": true, "-webkit-text-stroke-color": true, "-webkit-text-fill-color": true,
}

//nolint:gochecknoglobals // a fixed value every element shares
var canvasText = []Component{word("canvastext")}

// order puts the leading longhands first, then the rest.
//
//nolint:gochecknoglobals // derived from the properties
var order, orderIndex = func() ([]string, map[string]int) {
	names := make([]string, 0, len(properties))
	for n := range properties {
		if !slices.Contains(leading, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	names = append(slices.Clone(leading), names...)
	index := make(map[string]int, len(names))
	for i, n := range names {
		index[n] = i
	}
	return names, index
}()

// longhand is one of order's longhands with what every element's
// computation reads of it, looked up once: how it is set and inherited,
// whether it is inherited, whether its initial value is currentcolor, and
// whether its value is rewritten in the element's scheme before it is set
// (colored), which a described longhand does itself.
type longhand struct {
	name                        string
	prop                        prop
	inherited, current, colored bool
}

// longhands are order's, in its order.
//
//nolint:gochecknoglobals // derived from the properties
var longhands = func() []longhand {
	out := make([]longhand, len(order))
	for i, name := range order {
		p := properties[name]
		out[i] = longhand{name: name, prop: props[name], inherited: p.inherited, current: p.initial == kwCurrentColor,
			colored: colored[name] && props[name].read == nil}
	}
	return out
}()

//nolint:gochecknoglobals // a fixed value every element shares
var currentColor = []Component{word(kwCurrentColor)}

// setLanguage gives c the element's language: its lang attribute, the
// Document's on the root, else the parent's, which its text group holds
// already.
func setLanguage(c *computed.Computed, n *dom.Node, parent *computed.Computed, root bool) {
	lang := parent.Font.Lang
	if v, ok := n.Attr("lang"); ok {
		lang = v
	} else if root {
		lang = dom.Data(n).Language
	}
	if lang == c.Font.Lang {
		return
	}
	c.OwnText()
	c.Font.Lang = lang
}

// blank is a style set to the initial values, its text group the
// parent's, shared until a write to it (decision 0285); the spare style
// when there is one: a whole restyle mostly works out styles equal to
// those kept, so it allocates few.
func (r *restyler) blank(parent *computed.Computed) *computed.Computed {
	c := r.take()
	c.Start(initial, parent)
	return c
}

// take is the spare style, or a new one, to be written over whole.
func (r *restyler) take() *computed.Computed {
	c := r.spare
	r.spare = nil
	if c == nil {
		c = computed.Bare()
	}
	return c
}

// takeCtx is a context to work an element out in, set to x, free until
// dropCtx.
func (r *restyler) takeCtx(x ctx) *ctx {
	if r.depth == len(r.ctxs) {
		r.ctxs = append(r.ctxs, new(ctx))
	}
	r.depth++
	c := r.ctxs[r.depth-1]
	kept := c.kept
	*c = x
	c.kept = kept
	return c
}

func (r *restyler) dropCtx() { r.depth-- }

func (r *restyler) compute(n *dom.Node, parent *computed.Computed, rem float32) *computed.Computed {
	inline := r.inlineOf(n)
	r.m.hints = r.hintsOf(n)
	r.inCache, r.stored = false, nil
	root := parent == nil
	if root {
		parent = r.env.initialStyle()
		rem = initial.Font.Size
	}
	casc := r.m.cascade(r.m.matched(n, r.sheets, inline), parent)
	c := r.blank(parent)
	setLanguage(c, n, parent, root)
	x := r.takeCtx(ctx{c: c, parent: parent, em: parent.Font.Size, rem: rem, env: r.env, root: root,
		overlay: r.overlay, toViewport: r.viewport && (root || rootBody(n)), node: n, varsCache: r.vars})
	defer r.dropCtx()
	if r.m.native && !x.appearance(casc).Native() {
		r.m.bare = true
		casc = r.m.cascade(r.m.matched(n, r.sheets, inline), parent)
		r.m.bare = false
	}
	casc = r.baseSelect(x, n, casc, inline, parent)
	r.overKeyframe(&casc)
	if r.over != nil {
		x.over = r.over(n)
	}
	r.transitOf(x, n)
	if s, ok := r.cached(x, n, casc, inline); ok {
		r.spare = c
		r.counting(s)
		return s
	}
	x.cascaded(casc, root)
	r.tries(x, c, casc, root)
	byNode(c, n)
	c.EllipsisStart = slices.Contains(n.Classes(), "truncate-start")
	if _, shows := n.Attr("placeholder"); shows && r.may(n, "placeholder") {
		r.ps = computed.Ensure(r.ps)
		if ph, ok := x.pseudo(r.pm, n, r.sheets, "placeholder", r.ps); ok {
			c.PlaceholderColor, c.HasPlaceholder = fadeColor(ph.Color, ph.Opacity), true
		}
	}
	inheritSelection(c, parent)
	if r.may(n, "selection") {
		r.selection(x, n)
	}
	r.scrollbars(c, n, rem, x.toViewport, parent)
	r.controlParts(c, n, rem)
	r.counting(c)
	r.remember(x, casc, c)
	return c
}

// inheritSelection has c's ::selection inherit from the parent's,
// property by property, as Chrome's highlight pseudo-elements do.
func inheritSelection(c, parent *computed.Computed) {
	c.SelectionColor, c.HasSelection = parent.SelectionColor, parent.HasSelection
	c.SelectionText, c.HasSelectionText = parent.SelectionText, parent.HasSelectionText
	c.SelectionShadows, c.HasSelectionShadows = parent.SelectionShadows, parent.HasSelectionShadows
	c.SelectionDecoration, c.HasSelectionDecoration = parent.SelectionDecoration, parent.HasSelectionDecoration
	c.SelectionStroke, c.HasSelectionStroke = parent.SelectionStroke, parent.HasSelectionStroke
}

// inlineOf is the declarations of n's style attribute, parsed once for
// each text when the restyler keeps them (inlines): a page repeats the
// same attribute on many elements, and restyles them many times. The
// warnings are the element's each time.
func (r *restyler) inlineOf(n *dom.Node) []Declaration {
	src := n.Style()
	if src == "" {
		return nil
	}
	var decls []Declaration
	var warns []Warning
	if r.inlines != nil {
		if p, ok := r.inlines.parsed[src]; ok {
			decls, warns = p.decls, p.warns
		}
	}
	if decls == nil && warns == nil {
		p := parser{toks: Tokenize(src), browser: r.browser}
		decls, warns = p.inline()
		if r.inlines != nil {
			r.inlines.keep(src, decls, warns)
		}
	}
	for _, w := range warns {
		w.File = describe(n) + " style"
		r.warns = append(r.warns, w)
	}
	return decls
}

// hintsOf is the declarations of n's presentational attributes (hints),
// parsed once for each text when the restyler keeps them, as the style
// attributes are.
func (r *restyler) hintsOf(n *dom.Node) []Declaration {
	src := hintSource(n)
	if src == "" {
		return nil
	}
	if r.inlines == nil {
		decls, _ := ParseInline(src)
		return decls
	}
	if p, ok := r.inlines.parsed[src]; ok {
		return p.decls
	}
	decls, warns := ParseInline(src)
	r.inlines.keep(src, decls, warns)
	return decls
}

// inlineCache keeps the declarations of style attributes by their text.
type inlineCache struct {
	parsed map[string]inlineParsed
}

type inlineParsed struct {
	decls []Declaration
	warns []Warning
}

// inlineCap is how many attribute texts the cache keeps before it starts
// over.
const inlineCap = 4096

func (c *inlineCache) keep(src string, decls []Declaration, warns []Warning) {
	if c.parsed == nil || len(c.parsed) >= inlineCap {
		c.parsed = map[string]inlineParsed{}
	}
	c.parsed[src] = inlineParsed{decls: decls, warns: warns}
}

// counting notes that the element of style c counts, when it does.
func (r *restyler) counting(c *computed.Computed) {
	if c.ListItem && (c.ListStyle == computed.ListCounter || c.ListStyle == computed.ListString) ||
		len(c.CounterReset)+len(c.CounterIncrement)+len(c.CounterSet) > 0 {
		r.counts = true
	}
}

// appearance is the appearance casc gives x's element, read before the
// rest: the rules of a control's own look hold only while it isn't none.
func (x *ctx) appearance(casc cascaded) computed.Appearance {
	c := computed.Starting(initial, x.parent)
	y := *x
	y.c = c
	y.customs(casc)
	i := orderIndex["appearance"]
	y.apply(&longhands[i], casc.longhands[i])
	return c.Appearance
}

// baseSelect is casc, or for a select of appearance base-select the
// cascade again with the rules of :-ember-base-select taken in.
func (r *restyler) baseSelect(x *ctx, n *dom.Node, casc cascaded, inline []Declaration,
	parent *computed.Computed) cascaded {
	if n.Tag() != dom.Select || x.appearance(casc) != computed.AppearanceBaseSelect {
		return casc
	}

	r.m.baseSelect = true
	defer func() { r.m.baseSelect = false }()

	matched := r.m.matched(n, r.sheets, inline)
	return r.m.cascade(matched, parent)
}

// transitOf has x tell r's transit of n's style.
func (r *restyler) transitOf(x *ctx, n *dom.Node) {
	if r.transit != nil {
		x.transit, x.moving, x.transits = r.transit, n, r.transits(n)
		if p := n.Parent(); p != nil && r.afterChange != nil {
			x.afterParent = r.afterChange(p)
		}
	}
}

// overKeyframe puts the keyframe's declarations in casc where no
// !important one won, as animations stand in the cascade.
func (r *restyler) overKeyframe(casc *cascaded) {
	for i := range r.keyframe {
		d := &r.keyframe[i]
		if strings.HasPrefix(d.Name(), "--") {
			if !slices.ContainsFunc(casc.custom, func(c *Declaration) bool { return c.Name() == d.Name() && c.Important() }) {
				casc.custom = append(casc.custom, d)
			}
			continue
		}
		for _, name := range longhandsOf(d.Name()) {
			name = casc.flow.place(name, d)
			if w := casc.longhands[orderIndex[name]]; w == nil || !w.Important() {
				casc.longhands[orderIndex[name]] = d
			}
		}
	}
}

// selection gives x's style what n's own ::selection declares.
func (r *restyler) selection(x *ctx, n *dom.Node) {
	r.ps = computed.Ensure(r.ps)
	sel, ok := x.pseudo(r.pm, n, r.sheets, "selection", r.ps)
	if !ok {
		return
	}
	if r.pm.declared("background-color") {
		x.c.SelectionColor, x.c.HasSelection = sel.Background, true
	}
	if r.pm.declared("color") {
		x.c.SelectionText, x.c.HasSelectionText = sel.Color, true
	}
	if r.pm.declared("text-shadow") {
		x.c.SelectionShadows, x.c.HasSelectionShadows = sel.TextShadows, true
	}
	if slices.ContainsFunc(shorthands[shortDecoration], r.pm.declared) {
		x.c.SelectionDecoration, x.c.HasSelectionDecoration = sel.TextDecoration, true
	}
	width, colour := r.pm.declared("-webkit-text-stroke-width"), r.pm.declared("-webkit-text-stroke-color")
	if width || colour {
		if !x.c.HasSelectionStroke {
			x.c.SelectionStroke = x.c.TextStroke
		}
		if width {
			x.c.SelectionStroke.Width = sel.TextStroke.Width
		}
		if colour {
			x.c.SelectionStroke.Color = sel.TextStroke.Color
		}
		x.c.HasSelectionStroke = true
	}
}

// cascaded applies every longhand's winner, then what depends on several.
func (x *ctx) cascaded(casc cascaded, root bool) {
	x.flow = casc.flow
	x.customs(casc)
	x.fontFirst(casc, root)
	if !x.transitioning(casc) {
		x.longhands(casc, root, x.over)
		x.finish(root)
		return
	}
	x.kept = computed.Ensure(x.kept)
	x.kept.Assign(x.c)
	start, c := *x, x.kept
	x.longhands(casc, root, x.over)
	x.finish(root)
	next := x.c
	if x.afterParent != nil {
		y, yc := start, c.Clone()
		yc.ShareText(x.afterParent)
		if yc.Font.Lang != c.Font.Lang {
			yc.OwnText()
			yc.Font.Lang = c.Font.Lang
		}
		y.c, y.parent, y.em = yc, x.afterParent, x.afterParent.Font.Size
		y.customs(casc)
		y.longhands(casc, root, y.over)
		y.finish(root)
		next = y.c
	}
	over := x.pending
	if over == nil {
		over = x.transit(x.moving, next)
	}
	if len(over) > 0 {
		*x = start
		x.c.Assign(c)
		// the style holds the element's own transitions' values: another
		// element's, with the same declarations, starts from its own
		x.perNode = true
		all := append(slices.Clip(x.over), over...)
		if slices.ContainsFunc(over, func(o override) bool { return o.custom != "" }) {
			x.over = all
			x.customs(casc)
		}
		x.longhands(casc, root, all)
		x.finish(root)
	}
}

// fontFirst works the element's font out before its custom properties
// again when a registered one read a unit of it, and then its line
// height when one read lh, so that unit is the element's own, as in
// Chrome.
func (x *ctx) fontFirst(casc cascaded, root bool) {
	if !x.fontRead || x.sized {
		return
	}
	x.c.OwnText()
	y, c := *x, x.c.Clone()
	y.c = c
	for i := range longhands[:orderIndex[propFontSize]+1] {
		y.apply(&longhands[i], casc.longhands[i])
	}
	x.em, x.sized = c.Font.Size, true
	if root {
		x.rem = c.Font.Size
	}
	saved, savedLine := x.c.Font, x.c.LineHeight
	x.c.Font = c.Font
	x.customs(casc)
	if x.lineRead {
		y = *x
		y.c = c
		i := orderIndex[propLineHeight]
		y.apply(&longhands[i], casc.longhands[i])
		x.c.LineHeight, x.lined = c.LineHeight, true
		x.customs(casc)
	}
	x.c.Font, x.c.LineHeight = saved, savedLine
	x.em, x.sized, x.lined, x.fontRead, x.lineRead = x.parent.Font.Size, false, false, false, false
	if root {
		x.rem = initial.Font.Size
	}
}

// transitioning reports whether x's element declares transitions or
// runs some.
func (x *ctx) transitioning(casc cascaded) bool {
	return x.transit != nil && (x.transits || slices.ContainsFunc(transitionLonghands, func(i int) bool {
		return casc.longhands[i] != nil
	}))
}

//nolint:gochecknoglobals // derived from the properties
var transitionLonghands = func() []int {
	var out []int
	for _, name := range shorthands[shortTransition] {
		out = append(out, orderIndex[name])
	}
	return out
}()

// longhands computes the element's longhands: the leading ones each in
// turn, set or not, as the others read them; then, of the rest, the
// ones whose initial value is currentcolor set to it, and only those a
// declaration sets (decision 0285), the style starting as the initial
// values with the parent's text group, which holds the inherited ones
// already. Each is followed by what over sets on it, so the units of
// the font and currentColor read the animated font and colour. The
// root, which inherits nothing, has every longhand applied.
func (x *ctx) longhands(casc cascaded, root bool, over []override) {
	if root || applyEvery {
		x.c.OwnText()
		for i := range longhands {
			x.applyLeading(i, casc, root, over)
		}
		return
	}
	x.c.CurrentColor = x.c.CurrentColor&^inheritedCurrent | x.parent.CurrentColor&inheritedCurrent
	for i := range leading {
		x.applyLeading(i, casc, root, over)
	}

	for _, i := range currentRest {
		x.reset(&longhands[i])
	}
	for i := len(leading); i < len(longhands); i++ {
		if d := casc.longhands[i]; d != nil {
			x.apply(&longhands[i], d)
		}
	}
	for _, o := range over {
		if o.index >= len(leading) {
			if longhands[o.index].inherited {
				x.c.OwnText()
			}
			o.apply(x.c)
		}
	}
}

// applyEvery has longhands apply every longhand, set or not, as it did
// before decision 0285: the tests compare both ways.
var applyEvery = false //nolint:gochecknoglobals // tests swap it to compare the two ways

// applyLeading applies the longhand at i, set or not, then what over
// sets on it, and notes what the ones after it read: the font size (em),
// the line height (lh) and the colour scheme.
func (x *ctx) applyLeading(i int, casc cascaded, root bool, over []override) {
	l := &longhands[i]
	x.apply(l, casc.longhands[i])
	for _, o := range over {
		if o.index == i {
			if l.inherited {
				x.c.OwnText()
			}
			o.apply(x.c)
		}
	}
	switch l.name {
	case propFontSize:
		x.em, x.sized = x.c.Font.Size, true
		if root {
			x.rem = x.c.Font.Size
		}
	case "line-height":
		x.lined = true
	case propColorScheme:
		if dark := x.c.ColorScheme.Dark(x.env.dark); dark != x.c.Dark {
			x.c.OwnText()
			x.c.Dark = dark
		}
		if x.c.ColorScheme&(computed.SchemeLight|computed.SchemeDark) == computed.SchemeLight|computed.SchemeDark {
			x.env.prefersRead = true
		}
	}
}

// currentRest are the longhands after the leading ones, not inherited,
// whose initial value is currentcolor: what an element gets without a
// declaration besides its parent's text group, in order.
//
//nolint:gochecknoglobals // derived from the properties
var currentRest = func() []int {
	var current []int
	for i := len(leading); i < len(longhands); i++ {
		if l := &longhands[i]; !l.inherited && l.current {
			current = append(current, i)
		}
	}
	return current
}()

// inheritedCurrent are the currentColor flags the inherited longhands
// carry, which an element takes from its parent with their values:
// those inheriting from a style whose every flag is set leaves on one
// with none.
//
//nolint:gochecknoglobals // derived from the properties
var inheritedCurrent = func() computed.CurrentColorFields {
	src, dst := computed.Blank(), computed.Blank()
	src.CurrentColor = ^computed.CurrentColorFields(0)
	for i := range longhands {
		if l := &longhands[i]; l.inherited {
			l.prop.inherit(dst, src)
		}
	}
	return dst.CurrentColor
}()

func fadeColor(c color.Color, opacity float32) color.Color {
	c.A *= opacity
	return c
}

// may reports whether some rule of the sheets may style n's pseudo-element
// name: one names it, in a bucket n is in.
func (r *restyler) may(n *dom.Node, name string) bool {
	for _, s := range r.sheets {
		if b := s.indexed().pseudos[name]; b != nil && b.may(n) {
			return true
		}
	}
	return false
}

// pseudo computes the style of the element's pseudo-element name, one
// that draws with the element's box (::placeholder, ::selection,
// ::backdrop, ::marker): the element's own with the properties the
// pseudo-element takes set by its rules, inheriting from the element;
// false when no rule sets any. into, when set, is where it is written,
// in place of a new style.
func (x *ctx) pseudo(m *matcher, n *dom.Node, sheets []*Sheet, name string,
	into *computed.Computed) (*computed.Computed,
	bool) {
	casc := m.cascadeFor(m.matchedFor(n, sheets, nil, name), name, x.c)
	if !slices.ContainsFunc(casc.longhands, func(d *Declaration) bool { return d != nil }) && len(casc.custom) == 0 {
		return nil, false
	}
	into = computed.Ensure(into)
	into.Assign(x.c)
	ps := into
	ps.Opacity, ps.Content, ps.Background = 1, computed.Content{}, color.Color{}
	ps.TextDecoration, ps.CurrentColor = computed.TextDecoration{}, ps.CurrentColor|computed.DecorationCurrent
	ps.ColorInherited = true
	px := &ctx{c: ps, parent: x.c, em: x.em, rem: x.rem, env: x.env, node: n, flow: casc.flow}
	px.customs(casc)
	for i := range longhands {
		l := &longhands[i]
		if d := casc.longhands[i]; d != nil {
			px.apply(l, d)
		}
		switch l.name {
		case propFontSize:
			px.em, px.sized = ps.Font.Size, true
		case "line-height":
			px.lined = true
		}
	}
	px.transitions()
	usedBorders(ps)
	ps.FollowColor(ps.Color)
	ps.TextShadows = followColor(ps.TextShadows, ps.Color)
	return ps, true
}

func describe(n *dom.Node) string {
	s := "<" + n.TagName()
	if id := n.ID(); id != "" {
		s += "#" + id
	}
	for _, c := range n.Classes() {
		s += "." + c
	}
	return s + ">"
}

// parsedVar is an inherited custom property's text as components. The
// same few texts come back for every element, so they are parsed once;
// the components are shared and never changed.
func parsedVar(text string) []Component {
	varsMu.Lock()
	defer varsMu.Unlock()
	if v, ok := varsParsed[text]; ok {
		return v
	}
	v := componentsOf(text)
	if len(varsParsed) >= maxParsedVars {
		clear(varsParsed)
	}
	varsParsed[text] = v
	return v
}

// maxParsedVars bounds parsedVar's cache, which a page writing ever new
// values into style attributes would otherwise grow.
const maxParsedVars = 4096

//nolint:gochecknoglobals // the var() parse cache every Document shares
var (
	varsMu     sync.Mutex
	varsParsed = map[string][]Component{}
)

// customs sets the element's custom properties: the parent's, the
// registered ones that don't inherit at their initial values, then its
// own, each with its var() references substituted, and over them what
// its animations and transitions set. A cycle or a missing reference
// without fallback leaves an unregistered property unset; a registered
// one computes as its syntax says.
func (x *ctx) customs(casc cascaded) {
	decls := casc.custom
	x.inherited = x.env.props.inherited(x.parent.Vars, x.root)
	x.c.Vars = x.inherited
	x.c.Tainted = x.env.props.inheritedTaint(x.parent.Tainted, x.root)
	x.cyclic, x.varsKeyed = nil, false
	copied := len(decls) > 0
	if shared, ok := x.sharedVars(decls); ok {
		x.c.Vars, x.c.Tainted = shared.vars, shared.taint
		x.raw, x.vars = nil, nil
		copied = false
	} else if len(decls) > 0 {
		x.ownVars(casc, decls)
	}
	for _, o := range x.over {
		if o.custom == "" {
			continue
		}
		if !copied {
			copied = true
			vars := make(map[string]string, len(x.c.Vars)+1)
			for k, v := range x.c.Vars {
				vars[k] = v
			}
			x.c.Vars = vars
			x.c.Tainted = maps.Clone(x.c.Tainted)
		}
		if o.unset {
			delete(x.c.Vars, o.custom)
		} else {
			x.c.Vars[o.custom] = o.text
		}
		x.c.Tainted = withTaint(x.c.Tainted, o.custom, !o.unset && o.tainted)
		if x.vars != nil {
			x.vars[o.custom] = nil
			if !o.unset {
				x.vars[o.custom] = taintOf(parsedVar(o.text), o.tainted)
			}
		}
	}
}

func (x *ctx) lookup(name string) ([]Component, bool) {
	if v, ok := x.vars[name]; ok {
		return v, v != nil
	}
	d, own := x.raw[name]
	if !own {
		if text, ok := x.c.Vars[name]; ok {
			return taintOf(parsedVar(text), x.c.Tainted[name]), true
		}
		return nil, false
	}
	if x.resolving[name] {
		x.cycle(name)
		return nil, false
	}
	x.resolving[name] = true
	x.stack = append(x.stack, name)
	prop, calls, at := x.randomProp, x.calls, x.randomAt
	x.randomProp, x.calls, x.randomAt = name, 0, 0
	v, ok := x.substitute(sourceOf(d).value)
	x.randomProp, x.calls, x.randomAt = prop, calls, at
	r := x.env.props.get(name)
	if ok && r != nil && len(x.stack) > 1 {
		x.unitCycle(v)
	}
	x.stack = x.stack[:len(x.stack)-1]
	x.resolving[name] = false
	if x.cyclic[name] {
		v, ok = nil, false
	}
	if r != nil {
		var text string
		var taint bool
		if ok {
			v = percentLiterals(x.elementMath(v, name), false)
		}
		text, ok, taint = x.registered(r, v, ok)
		v = nil
		if ok {
			v = taintOf(parsedVar(text), taint)
		}
	} else if !ok || globalKeyword(v) != "" {
		v, ok = x.customKeyword(name, v, ok)
	}
	x.vars[name] = v
	return v, ok
}

// customKeyword handles inherit, initial and unset on a custom property,
// and an invalid value, which is the guaranteed-invalid value.
func (x *ctx) customKeyword(name string, v []Component, ok bool) ([]Component, bool) {
	if !ok || globalKeyword(v) == kwInitial {
		return nil, false
	}
	if text, has := x.parent.Vars[name]; has {
		return taintOf(parsedVar(text), x.parent.Tainted[name]), true
	}
	return nil, false
}

// substitute replaces every var() in v, and the other functions the
// cascade replaces as it does (substitutes).
func (x *ctx) substitute(v []Component) ([]Component, bool) {
	if !hasVar(v) {
		return v, true
	}
	out := make([]Component, 0, len(v))
	for _, c := range v {
		if val, ok, replaced := x.replaced(c); replaced {
			if !ok {
				return nil, false
			}
			out = append(out, val...)
			continue
		}
		switch {
		case len(c.Args) > 0:
			args, ok := x.substitute(c.Args)
			if !ok {
				return nil, false
			}
			c.Args = args
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out, true
}

// replaced is what c stands for when it is a function substitute
// replaces here: var(), env(), if(), attr() and a custom function's
// call; replaced is false for any other component.
func (x *ctx) replaced(c Component) ([]Component, bool, bool) {
	if c.Kind != Function {
		return nil, false, false
	}
	var val []Component
	var ok bool
	switch {
	case strings.EqualFold(c.Text, "var"):
		val, ok = x.varValue(c)
	case strings.EqualFold(c.Text, "env"):
		x.beyondVars = true
		val, ok = x.envValue(c)
	case strings.EqualFold(c.Text, "if"):
		x.beyondVars = true
		val, ok = x.ifValue(c)
	case strings.EqualFold(c.Text, "attr") && (!x.inContent || len(trim(c.Args)) != 1):
		x.beyondVars = true
		val, ok = x.attrValue(c)
	case strings.HasPrefix(c.Text, "--"):
		x.beyondVars = true
		val, ok = x.call(c)
	default:
		return nil, false, false
	}
	return val, ok, true
}

// varValue is what var() c stands for: the custom property of the
// custom functions being called or of the element, else its fallback.
func (x *ctx) varValue(c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident || !strings.HasPrefix(args[0].Text, "--") {
		return nil, false
	}
	val, ok, found := x.frameVar(args[0].Text)
	if !found {
		val, ok = x.lookup(args[0].Text)
	}
	if ok {
		return taintedWhole(val), true
	}
	rest := trim(args[1:])
	if len(rest) == 0 || rest[0].Kind != Comma {
		return nil, false
	}
	return x.substitute(trim(rest[1:]))
}

// envValue is what env() c stands for: its variable, else its fallback,
// false when it has neither.
func (x *ctx) envValue(c Component) ([]Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return nil, false
	}
	rest := trim(args[1:])
	if len(rest) > 0 && rest[0].Kind != Comma {
		return nil, false
	}
	if val, ok := x.env.variable(args[0].Text); ok {
		return val, true
	}
	if len(rest) == 0 {
		return nil, false
	}
	return x.substitute(trim(rest[1:]))
}

// apply computes one longhand from its winning declaration, or from
// inheritance or its initial value when it has none.
func (x *ctx) apply(l *longhand, d *Declaration) {
	name := l.name
	if d == nil && l.inherited && !x.root && !applyEvery {
		x.unsetInherited(name)
		return
	}
	if l.inherited {
		x.c.OwnText()
	}
	if name == propFontSize {
		x.c.Font.Keyword, x.c.Font.Absolute = x.parent.Font.Keyword, x.parent.Font.Absolute
		if x.root {
			x.c.Font.Keyword, x.c.Font.Absolute = initial.Font.Keyword, initial.Font.Absolute
		}
		defer x.monospaced()
	}
	if d == nil {
		if l.inherited {
			x.inherit(l)
			x.c.ColorInherited = x.c.ColorInherited || name == "color"
		} else {
			x.reset(l)
		}
		return
	}
	x.base = d.Origin()
	if x.placed(l, d) {
		return
	}
	if keyword := d.Keyword(); keyword != rules.NoKeyword && d.Source() == nil {
		x.applyValue(l, keyword.String(), nil)
		return
	}
	v, ok := x.valueOf(name, d)
	if ok {
		v = items(v)
		ok = len(v) > 0 && !x.cyclic[name]
	}
	kw := ""
	if ok {
		kw = globalKeyword(v)
	}
	if ok && kw == "" && hasVar(sourceOf(d).value) {
		if chk := checks[name]; chk != nil && chk(v) != nil {
			ok = false
		}
	}
	if !ok {
		kw = kwUnset
	}
	x.applyValue(l, kw, v)
}

// applyValue is applyAs for what l's declaration gives it: a color given a
// keyword notes whether it is inherited, which a value says itself, as it is
// stored.
func (x *ctx) applyValue(l *longhand, kw string, v []Component) {
	x.applyAs(l, kw, v)
	if l.name == "color" && kw != "" {
		x.c.ColorInherited = kw == kwInherit || kw == kwUnset
	}
}

// applyAs computes a longhand as the keyword of the cascade kw says, or
// from its value v when kw is none.
func (x *ctx) applyAs(l *longhand, kw string, v []Component) {
	switch kw {
	case kwInherit:
		x.inherit(l)
	case kwInitial:
		x.reset(l)
	case kwUnset:
		if l.inherited {
			x.inherit(l)
		} else {
			x.reset(l)
		}
	default:
		if l.colored {
			v = inScheme(v, x.c.Dark)
		}
		l.prop.set(x, v)
	}
}

// placed computes l from what its declaration d holds besides tokens, and
// reports whether it did: the specified value d read at parse, placed; or
// d's late value, settled on the element, then placed, or applied as the
// keyword of the cascade it settled to, or unset where it is invalid here.
// A longhand in a cycle is left to the token path, which unsets it, and so
// is a late value whose variable holds what the element answers itself.
func (x *ctx) placed(l *longhand, d *Declaration) bool {
	p := l.prop
	if x.cyclic[l.name] {
		return false
	}
	if specified, read := d.Specified(); read {
		p.place(x, specified)
		return true
	}
	late := d.Late()
	if late == nil || p.settle == nil {
		return false
	}
	specified, keyword, ok, here := x.settled(p, d, late)
	if !here {
		return false
	}
	switch {
	case !ok:
		x.applyAs(l, kwUnset, nil)
	case keyword != rules.NoKeyword:
		x.applyAs(l, keyword.String(), nil)
	default:
		p.place(x, specified)
	}

	return true
}

// unsetInherited is apply for an inherited longhand no declaration sets:
// its value is the parent's, held by the text group already, shared or
// copied. The font size still follows a change of the family's
// monospace (monospaced), and color notes it is inherited.
func (x *ctx) unsetInherited(name string) {
	switch name {
	case propFontSize:
		x.monospaced()
	case "color":
		x.c.ColorInherited = true
	}
}

// ownVars works out the custom properties decls set on the element over
// the inherited ones, into a map of the element's own, kept for the
// elements alike (keepVars).
func (x *ctx) ownVars(casc cascaded, decls []*Declaration) {
	perNodeBefore := x.perNode
	x.raw = map[string]*Declaration{}
	for _, d := range decls {
		x.raw[d.Name()] = d
	}
	x.vars = map[string][]Component{}
	x.resolving = map[string]bool{}
	x.stack = x.stack[:0]
	x.unitCycles(casc)
	vars := make(map[string]string, len(x.inherited)+len(decls))
	for k, v := range x.inherited {
		vars[k] = v
	}
	taint := maps.Clone(x.c.Tainted)
	for name, d := range x.raw {
		v, ok := x.lookup(name)
		if !ok {
			delete(vars, name)
			taint = withTaint(taint, name, false)
			continue
		}
		vars[name] = customText(d, v)
		taint = withTaint(taint, name, anyTainted(v))
	}
	x.c.Vars, x.c.Tainted = vars, taint
	x.keepVars(decls, perNodeBefore, vars, taint)
}

// customText is the text of v, the computed value of the custom property
// d declares: when v is d's value as written (no var() to substitute, no
// registration), the text is worked out once and kept on d, which every
// element matched by the rule reads.
func customText(d *Declaration, v []Component) string {
	src := sourceOf(d)
	asWritten := len(v) > 0 && len(src.value) == len(v) && &v[0] == &src.value[0]
	if !asWritten {
		return join(v)
	}
	if !src.texted {
		src.text, src.texted = join(v), true
	}
	return src.text
}

// valueOf is the value d gives the longhand name, its var()s substituted;
// false when they leave none.
func (x *ctx) valueOf(name string, d *Declaration) ([]Component, bool) {
	key := x.keyOf(name, d)
	src := sourceOf(d)
	switch {
	case src.longhands != nil:
		return src.longhands[key], true
	case d.Name() != key:
		long := x.expandedOf(d)
		return long[key], long != nil
	case src.vals != nil:
		return src.vals, true
	default:
		x.inContent = name == kwContent
		v, ok, _ := x.substituted(d)
		x.inContent = false
		if urlTainted(v, false) {
			return nil, false
		}
		return x.elementMath(v, name), ok
	}
}

// substituteKeyed is d's value substituted, each random() it then holds
// given the key Chrome writes for it (keyRandoms), as one a var() or an
// attr() brought in is keyed only once substituted; a typed attr()'s own
// random()s are keyed ua-early-<property>-<n>.
func (x *ctx) substituteKeyed(d *Declaration) ([]Component, bool) {
	prop, value := d.WrittenName(), sourceOf(d).value
	x.randomProp, x.earlyAt, x.calls, x.randomAt = prop, 0, 0, 0
	v, ok := x.substitute(value)
	x.randomProp = ""
	if ok && hasRandom(v) && !onlyRandom(value) {
		v = keyRandoms(v, prop)
	}
	return v, ok
}

// keyOf is the longhand d gives name the value of: the other side's
// when d is of an inline side and the element's direction rtl.
func (x *ctx) keyOf(name string, d *Declaration) string {
	return x.flow.key(name, d)
}

// inherit gives a longhand its parent's value; the root's is its initial
// value.
func (x *ctx) inherit(l *longhand) {
	if x.root {
		x.reset(l)
		return
	}
	l.prop.inherit(x.c, x.parent)
}

// reset gives a longhand its initial value; currentcolor is the
// element's colour, and canvastext is its scheme's.
func (x *ctx) reset(l *longhand) {
	switch {
	case l.current:
		l.prop.set(x, currentColor)
	case l.name == "color":
		l.prop.set(x, canvasText)
	default:
		l.prop.inherit(x.c, x.env.initialStyle())
	}
}

// rootBody reports whether n is the root's first body element, whose
// overflow the viewport takes when the root's is visible.
func rootBody(n *dom.Node) bool {
	p := n.Parent()
	if n.Tag() != dom.Body || p == nil || p.Parent() != nil {
		return false
	}
	for _, c := range p.Children() {
		if !c.IsText() && c.Tag() == dom.Body {
			return c == n
		}
	}
	return false
}

// propagateOverflow hands the element's overflow to the viewport, as CSS
// does the root's, or body's while the root's is visible: the viewport's
// style is the element's Viewport, where visible is auto and clip hidden,
// and the element's own overflow is visible. A root with a visible
// overflow still holds the style of a viewport that scrolls when its
// content overflows; a body's is the root's then.
func (x *ctx) propagateOverflow(root bool) {
	c := x.c
	own := c.Overflow != computed.Size[computed.Overflow]{}
	if !root && (!own || x.parent.OverflowPropagated) {
		return
	}
	of := func(o computed.Overflow) computed.Overflow {
		switch o {
		case computed.Visible:
			return computed.OverflowAuto
		case computed.Clip:
			return computed.Hidden
		case computed.Hidden, computed.Scroll, computed.OverflowAuto:
		}
		return o
	}
	v := initial.Clone()
	v.Display, v.Font = computed.Block, c.Font
	v.Overflow = computed.Size[computed.Overflow]{Width: of(c.Overflow.Width), Height: of(c.Overflow.Height)}
	v.ScrollbarNone, v.ScrollbarThin = c.ScrollbarNone, c.ScrollbarThin
	v.ScrollbarColored, v.ScrollbarThumb, v.ScrollbarTrack = c.ScrollbarColored, c.ScrollbarThumb, c.ScrollbarTrack
	if bars := v.Overflow.Width != computed.Hidden || v.Overflow.Height != computed.Hidden; bars && !v.ScrollbarNone {
		if v.ScrollbarOverlay = x.overlay || v.ScrollbarColored || v.ScrollbarThin; !v.ScrollbarOverlay {
			v.ScrollbarWidth, v.ScrollbarHeight = barGutter, barGutter
		}
	}
	c.Viewport = v
	if own {
		c.OverflowPropagated = true
		c.Overflow = computed.Size[computed.Overflow]{}
		c.ScrollbarWidth, c.ScrollbarHeight, c.ScrollbarOverlay = 0, 0, false
	}
}

// usedBorders gives c the border widths layout uses: the computed ones,
// 0 on a side whose border-style is none.
func usedBorders(c *computed.Computed) {
	c.Border = c.BorderWidth
	none := func(s computed.BorderStyle) bool { return s == computed.BorderNone }
	if none(c.BorderStyle.Top) {
		c.Border.Top = 0
	}
	if none(c.BorderStyle.Right) {
		c.Border.Right = 0
	}
	if none(c.BorderStyle.Bottom) {
		c.Border.Bottom = 0
	}
	if none(c.BorderStyle.Left) {
		c.Border.Left = 0
	}
}

// finish applies what depends on several properties.
func (x *ctx) finish(root bool) {
	c := x.c
	x.snapWidths()
	usedBorders(c)
	ox, oy := c.Overflow.Width, c.Overflow.Height
	scrolls := func(o computed.Overflow) bool {
		return o == computed.Hidden || o == computed.Scroll || o == computed.OverflowAuto
	}
	fix := func(o computed.Overflow) computed.Overflow {
		if o == computed.Visible {
			return computed.OverflowAuto
		}
		return o
	}
	if (c.Overflow.Width == computed.Scroll || c.Overflow.Width == computed.OverflowAuto ||
		c.Overflow.Height == computed.Scroll || c.Overflow.Height == computed.OverflowAuto ||
		c.GutterStable && scrolls(oy)) && !c.ScrollbarNone {
		if c.ScrollbarOverlay = x.overlay || c.ScrollbarColored || c.ScrollbarThin; !c.ScrollbarOverlay {
			c.ScrollbarWidth, c.ScrollbarHeight = barGutter, barGutter
		}
	}
	if !scrolls(ox) && !scrolls(oy) {
		c.Resize = computed.ResizeNone
	}
	c.Resize = c.Resize.Physical(c.Mode)
	if scrolls(ox) && !scrolls(oy) {
		c.Overflow.Height = fix(oy)
	} else if scrolls(oy) && !scrolls(ox) {
		c.Overflow.Width = fix(ox)
	}
	if x.toViewport {
		x.propagateOverflow(root)
	}
	x.display(root)
	x.transitions()
	x.animations()
	c.FollowColor(c.Color)
	x.finishText()
	c.Shadows = followColor(c.Shadows, c.Color)
	c.Filters = followFilterColor(c.Filters, c.Color)
	c.BackdropFilters = followFilterColor(c.BackdropFilters, c.Color)
}

// finishText works out what follows from the text group, once the
// colours followed currentColor (the decorations carry text-decoration's,
// which follows the text fill): on a shared one, the parent's values
// hold, but for the decorations and the strictness, which read the
// element's box and language, and are worked out and written only where
// they differ.
func (x *ctx) finishText() {
	c := x.c
	decorations := x.decorations()
	strictness := x.strictness()
	if c.SharesText() {
		if computed.SameDecorations(decorations, c.Decorations) && strictness == c.Strictness {
			return
		}
		c.OwnText()
		c.Decorations, c.Strictness = decorations, strictness
		return
	}
	c.Font.Features = shapingFeatures(c.Text)
	c.TextShadows = followColor(c.TextShadows, c.Color)
	c.Decorations, c.Strictness = decorations, strictness
	if c.AccentAuto {
		c.AccentColor = c.Color
	}
	if c.CaretAuto {
		c.CaretColor = c.Color
	}
}

// snapWidths snaps the widths of borders, the outline and the gap rules
// that have a style and outline-offset to device pixels, as Chrome does,
// and keeps border-spacing to Chrome's layout units of them.
func (x *ctx) snapWidths() {
	c := x.c
	for i := range 4 {
		w := sideOf(&c.BorderWidth, i)
		*w = x.env.snap(*w, true)
	}
	c.OutlineWidth = x.env.snap(c.OutlineWidth, true)
	if c.ColumnRuleStyle != computed.BorderNone {
		c.ColumnRuleWidth = x.env.snap(c.ColumnRuleWidth, true)
	}
	if c.RowRuleStyle != computed.BorderNone {
		c.RowRuleWidth = x.env.snap(c.RowRuleWidth, true)
	}
	c.OutlineOffset = x.env.snap(c.OutlineOffset, false)
	c.BorderSpacing = [2]float32{x.env.layoutUnits(c.BorderSpacing[0]), x.env.layoutUnits(c.BorderSpacing[1])}
}

// display is the box the element's display makes where it stands: a block for the root,
// a legend (not its pseudo-elements), a flex or grid item, a float or a box out of
// the flow.
func (x *ctx) display(root bool) {
	c := x.c
	x.webkitBox()
	switch x.parent.Display {
	case computed.FlexDisplay, computed.InlineFlex, computed.GridDisplay, computed.InlineGrid:
		// A -webkit-box's inline-level children stay inline, its lines wrapped in one item.
		if !root && !x.parent.WebkitBox {
			c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
			c.Float = computed.FloatNone
		}
	case computed.Inline, computed.Block, computed.InlineBlock, computed.DisplayNone, computed.Contents:
		// not a flex or grid container
	}
	if x.node != nil && !x.self && x.node.Tag() == dom.Legend {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
	}
	if !root && inlinifies(x.parent) && c.Ruby == computed.NoRubyPart {
		c.Display = inlinified(c.Display)
	}
	outside := c.Position == computed.Absolute || c.Position == computed.FixedPosition
	c.StaticInline = !root && outside && blockified(c.Display) != c.Display
	if root || outside {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
		c.Float = computed.FloatNone
		c.Ruby = outOfRuby(c.Ruby)
	}
	if c.Float != computed.FloatNone {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
		c.Ruby = outOfRuby(c.Ruby)
	}
}

// webkitBox lays display: -webkit-box out as Chrome does: a vertical one
// clamping its lines as flow-root, any other as flex along its orient and
// direction on one line, packed and aligned by -webkit-box-pack and
// -webkit-box-align alone.
func (x *ctx) webkitBox() {
	c := x.c
	switch {
	case !c.WebkitBox:
	case c.BoxVertical && (c.WebkitLineClamp > 0 || c.ClampLegacy):
		if c.Display == computed.InlineFlex {
			c.Display = computed.InlineBlock
		} else {
			c.Display = computed.Block
		}
		c.FlowRoot = true
	default:
		f := c.OwnFlex()
		f.Direction = computed.Row
		if c.BoxVertical {
			f.Direction = computed.Column
		}
		if c.BoxReverse {
			f.Direction++
		}
		f.Wrap = computed.NoWrap
		f.JustifyContent, f.AlignItems = c.BoxPack, c.BoxAlign
	}
}

// clampOf is a line-clamp's count, 0 for none.
func clampOf(v []Component) int {
	if v[0].Kind == Number {
		return int(v[0].Num)
	}
	return 0
}

// outOfRuby is the ruby part of a box that floats or leaves the flow: a
// ruby stays one, laid out as a block, its parts none, as Chrome's.
func outOfRuby(part computed.RubyPart) computed.RubyPart {
	if part == computed.RubyRoot {
		return part
	}

	return computed.NoRubyPart
}

// inlinifies reports a box of style parent whose children are laid out
// inline-level, as CSS Ruby inlinifies them: a ruby and its annotations.
func inlinifies(parent *computed.Computed) bool {
	part := parent.Ruby

	return part == computed.RubyRoot || part == computed.RubyText
}

// inlinified is d made inline-level: a block an inline-block, a flex or
// grid container an inline one.
func inlinified(d computed.Display) computed.Display {
	switch d {
	case computed.Block:
		return computed.InlineBlock
	case computed.FlexDisplay:
		return computed.InlineFlex
	case computed.GridDisplay:
		return computed.InlineGrid
	case computed.Inline, computed.InlineBlock, computed.InlineFlex, computed.InlineGrid, computed.DisplayNone,
		computed.Contents:
		// already inline-level, or no box
	}

	return d
}

func blockified(d computed.Display) computed.Display {
	switch d {
	case computed.Inline, computed.InlineBlock:
		return computed.Block
	case computed.InlineFlex:
		return computed.FlexDisplay
	case computed.InlineGrid:
		return computed.GridDisplay
	case computed.Block, computed.FlexDisplay, computed.GridDisplay, computed.DisplayNone, computed.Contents:
		// already block-level, or no box
	}
	return d
}

func (x *ctx) transitions() {
	if !slices.ContainsFunc(x.trans[:], func(v []Component) bool { return v != nil }) {
		x.c.Transitions = initialTransitions()
		return
	}
	x.c.Transitions = transitionList(x.trans)
}

// animations is the animation list from the animation longhands' values,
// unset ones initial: one entry for each name, none where there is no
// name, the other lists repeated or cut to its length.
func (x *ctx) animations() {
	names := x.anims[len(x.anims)-1]
	if names == nil {
		return
	}
	var lists [8][][]Component
	for i, v := range x.anims {
		if v == nil {
			v = initialValue(shorthands[shortAnimation][i])
		}
		lists[i] = splitOn(v, func(c Component) bool { return c.Kind == Comma })
	}
	at := func(l, i int) Component { return lists[l][i%len(lists[l])][0] }
	var composites [][]Component
	if x.composite != nil {
		composites = splitOn(x.composite, func(c Component) bool { return c.Kind == Comma })
	}
	var out []computed.Animation
	for i, n := range lists[7] {
		if isWord(n[0], kwNone) {
			continue
		}
		a := computed.Animation{Name: n[0].Text, Easing: at(1, i).String(), Iterations: float32(math.Inf(1))}
		dur, _ := duration(at(0, i))
		delay, _ := duration(at(2, i))
		a.Duration, a.Delay = float32(max(dur, 0)), float32(delay)
		if c := at(3, i); c.Kind == Number {
			a.Iterations = float32(c.Num)
		}
		for d := computed.AnimateNormal; d <= computed.AnimateAlternateReverse; d++ {
			if isWord(at(4, i), animationDirections[d]) {
				a.Direction = d
			}
		}
		for f := computed.FillNone; f <= computed.FillBoth; f++ {
			if isWord(at(5, i), animationFills[f]) {
				a.Fill = f
			}
		}
		a.Paused = isWord(at(6, i), kwPaused)
		if len(composites) > 0 {
			a.Composite = compositeOf(composites[i%len(composites)][0])
		}
		out = append(out, a)
	}
	x.c.Animations = out
}

// compositeOf reads an animation-composition keyword.
func compositeOf(c Component) computed.Composite {
	switch {
	case isWord(c, "add"):
		return computed.ComposeAdd
	case isWord(c, "accumulate"):
		return computed.ComposeAccumulate
	}
	return computed.ComposeReplace
}

// transitionList is the transition list from the transition longhands'
// values, unset ones initial.
func transitionList(trans [5][]Component) []computed.Transition {
	lists := make([][][]Component, len(trans))
	for i, v := range trans {
		if v == nil {
			v = initialValue(shorthands["transition"][i])
		}
		lists[i] = splitOn(v, func(c Component) bool { return c.Kind == Comma })
	}
	props := lists[0]
	if len(props) == 1 && len(props[0]) == 1 && isWord(props[0][0], kwNone) {
		return nil
	}
	var out []computed.Transition
	for i, p := range props {
		t := computed.Transition{Property: p[0].Text}
		if !strings.HasPrefix(t.Property, "--") {
			t.Property = strings.ToLower(t.Property)
		}
		dur, _ := duration(lists[1][i%len(lists[1])][0])
		t.Duration = float32(max(dur, 0))
		t.Easing = lists[2][i%len(lists[2])][0].String()
		delay, _ := duration(lists[3][i%len(lists[3])][0])
		t.Delay = float32(delay)
		t.Discrete = isWord(lists[4][i%len(lists[4])][0], kwAllowDiscrete)
		out = append(out, t)
	}
	return out
}

// initialTransitions is the transition list of an element that sets
// none, worked out once and shared.
//
//nolint:gochecknoglobals // worked out once
var initialTransitions = sync.OnceValue(func() []computed.Transition {
	return transitionList([5][]Component{})
})

// prop is how one longhand is set from its value, copied when inherited,
// and animated.
type prop struct {
	set     func(x *ctx, v []Component)
	inherit func(dst, src *computed.Computed)
	anim    anim
	// read is the specified value v reads as, behind an interface, and
	// whether it read; place resolves and stores a value read. Both are
	// nil until the longhand is described in three parts.
	read  func(v []Component) (any, bool)
	place func(x *ctx, s any)
	// write is a specified value as a declaration says it, "" for one with no
	// text; nil for a longhand that writes none.
	write func(specified any) string
	// late is the late value of a declaration read through variables, made
	// at parse (late.go), and settle what it settles to on the element: the
	// specified value to place, or the keyword of the cascade; false where
	// it is invalid there. Both are nil until the longhand settles late
	// values itself (lateProp).
	late   func(name string, v []Component) any
	settle func(x *ctx, late any) (any, rules.Keyword, bool)
}

// painted has p interpolate in Shown alone.
func (p prop) painted() prop {
	p.anim.kind = painted
	return p
}

func field[T any](get func(*computed.Computed) *T, set func(x *ctx, v []Component) T, how interp[T]) prop {
	return prop{
		set:     func(x *ctx, v []Component) { *get(x.c) = set(x, v) },
		inherit: func(dst, src *computed.Computed) { *get(dst) = *get(src) },
		anim:    how.on(get),
	}
}

func keyword[T comparable](get func(*computed.Computed) *T, m map[string]T) prop {
	p := describedKeyword(get, m).prop()
	p.anim.text = keywordText(get, m)
	return p
}

// keywordText writes a keyword longhand while an animation or a
// transition moves it: the one keyword of m its value is, "" where none
// or several are, the declared value then read.
func keywordText[T comparable](get func(*computed.Computed) *T, m map[string]T) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		value := *get(s)
		found := ""
		for word, v := range m {
			if v != value {
				continue
			}
			if found != "" {
				return ""
			}
			found = word
		}
		return found
	}
}

func lengthField(get func(*computed.Computed) *computed.Length, how interp[computed.Length]) prop {
	return describedLength(get, how).prop()
}

func colorField(get func(*computed.Computed) *color.Color, how interp[color.Color]) prop {
	return describedColor(get, how).prop()
}

// currentField is a colour that may be currentColor, marked by f: two
// currentColors are the same value, whatever colour each stands for.
func currentField(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) prop {
	return describedCurrentColor(f, get).prop()
}

// currentColorMoving is how a colour that may be currentColor, marked by
// f, moves: interpolated, two currentColors equal.
func currentColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			*get(dst) = lerpColor(*get(a), *get(b), t)
			dst.CurrentColor &^= f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, cb := a.CurrentColor&f != 0, b.CurrentColor&f != 0
			return ca == cb && (ca || *get(a) == *get(b))
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			*get(dst) = addColor(*get(a), *get(b))
			dst.CurrentColor &^= f
			return true
		},
	}
}

// length is c, a length-percentage or a sizing keyword, on the element: read
// with nothing of it, then resolved in its units.
func (x *ctx) length(c Component) computed.Length {
	s, _ := readLength(c)

	return x.resolveLength(s)
}

// number is c as a number on the element, a percentage of 1, against
// basis when what is a number depends on a percentage.
func (x *ctx) number(c Component, basis float64) float32 {
	d, _ := parseDim(c)
	return computed.Finite(d.Absolute(x.units(&d)).Resolve(basis), math.MaxFloat32)
}

func (x *ctx) num(c Component) float32 { return x.number(c, 1) }

// whole is c, an integer or a math function of numbers, rounded to the
// nearest integer, halves up.
func (x *ctx) whole(c Component) int {
	if c.Kind == Number {
		return int(c.Num)
	}
	return int(math.Floor(float64(x.num(c)) + 0.5))
}

// angle is c in degrees on the element.
func (x *ctx) angle(c Component) float64 {
	if c.Kind == Number {
		return 0
	}
	d, _ := parseDim(c)
	return float64(computed.Finite(d.Absolute(x.units(&d)).Resolve(0), math.MaxFloat32))
}

// units are what d's relative units stand for on the element.
func (x *ctx) units(d *Dim) *Units {
	u := &x.u
	u.Em, u.Rem = float64(x.em), float64(x.rem)
	if d.RelMask() == 0 {
		return u
	}
	if x.env != nil {
		x.env.used |= d.RelMask()
	}
	if x.env != nil && d.RelMask()&viewportUnits != 0 {
		x.env.readViewport(x.node)
		x.perNode = true
	}
	for i := range relUnits {
		if d.RelMask()&(1<<i) != 0 {
			u.Rel[i] = float64(x.unit(i))
		}
	}
	return u
}

// unit is what one of u stands for on the element: a unit of the font in
// the element's own, or its parent's while its font-size is being read
// (lh its parent's line height while its line-height is), a root unit in
// the root's, a viewport unit in the viewport.
func (x *ctx) unit(u relUnit) float32 {
	if u >= unitCqw {
		x.perNode = true
		return x.env.containerUnit(x.node, x.self, u) / 100
	}
	if u >= unitVw {
		w, h := x.env.viewport()
		return [...]float32{w, h, min(w, h), max(w, h)}[u-unitVw] / 100
	}
	st, sized, lined := x.c, x.sized, x.lined
	if u >= unitRex {
		u -= unitRex
		if root := x.env.rootStyle(); root != nil && !x.root {
			st, sized, lined = root, true, true
		}
	}
	if !sized || u == unitLh && !lined {
		st = x.parent
	}
	in := x.env.fontUnits(st.Font)
	switch u {
	case unitEx:
		return in.Ex
	case unitCh:
		return in.Ch
	case unitCap:
		return in.Cap
	case unitIc:
		return in.Ic
	case unitLh, unitRex, unitRch, unitRcap, unitRic, unitRlh, unitVw, unitVh, unitVmin, unitVmax, unitCqw, unitCqh,
		unitCqmin, unitCqmax, relUnits:
	}
	switch lh := st.LineHeight; {
	case lh.Normal:
		return in.Line
	case lh.Factor != 0:
		return lh.Factor * st.Font.Size
	default:
		return lh.Px
	}
}

// spacing is a letter-spacing or a word-spacing: a calc() resolved, a
// percentage kept to resolve against the font size of each element that
// inherits it.
func (x *ctx) spacing(v []Component) computed.Spacing {
	l := x.length(v[0])
	if l.Calc != (unique.Handle[computed.Calc]{}) {
		return computed.Spacing{Px: l.At(x.em)}
	}
	return computed.Spacing{Px: l.Px, Percent: l.Percent}
}

func (x *ctx) px(c Component) float32 {
	return x.length(c).Px
}

func (x *ctx) color(c Component) color.Color {
	if isWord(c, kwCurrentColor) {
		return x.c.Color
	}
	return x.linear(c, x.c.Color)
}

// linear is the colour c on the element, currentcolor in it standing for
// cur, a channel's math worked out with the element's units.
func (x *ctx) linear(c Component, cur color.Color) color.Color {
	return linearWith(c, cur, x)
}

// absolute is d with the element's font-relative units worked out.
// Absolute is absolute for the colour tree, which works a channel's math
// out in the element's units (values.ElementUnits).
func (x *ctx) Absolute(d Dim) Dim { return x.absolute(d) }

func (x *ctx) absolute(d Dim) Dim {
	return d.Absolute(x.units(&d))
}

// linear is the colour c, currentcolor in it standing for cur.
func linear(c Component, cur color.Color) color.Color {
	return linearWith(c, cur, nil)
}

// linearWith is linear, a channel's math worked out in units when given.
func linearWith(c Component, cur color.Color, units elementUnits) color.Color {
	var s Color
	if c.Kind == Function {
		in := sRGBOf(cur)
		s, _ = colourIn(c, &in, units)
	} else {
		s, _ = parseColor(c)
	}

	return linearOf(colour{Ch: [3]float64{s.R, s.G, s.B}, Alpha: s.A})
}

//nolint:gochecknoglobals // lookup table
var appearances = func() map[string]computed.Appearance {
	m := map[string]computed.Appearance{}
	for a, name := range computed.AppearanceNames {
		m[name] = computed.Appearance(a)
	}
	return m
}()

//nolint:gochecknoglobals // lookup table
var verticalAligns = map[string]computed.VerticalAlign{
	kwBaseline: computed.AlignBaselineText, kwSub: computed.AlignSub, kwSuper: computed.AlignSuper,
	"text-top": computed.AlignTextTop, "text-bottom": computed.AlignTextBottom, kwMiddle: computed.AlignMiddle,
	kwTop: computed.AlignTop, kwBottom: computed.AlignBottom, "-webkit-baseline-middle": computed.AlignBaselineMiddle,
}

//nolint:gochecknoglobals,goconst // lookup table
var displays = map[string]computed.Display{
	"inline": computed.Inline, "block": computed.Block, "inline-block": computed.InlineBlock,
	"flex": computed.FlexDisplay, "inline-flex": computed.InlineFlex, "grid": computed.GridDisplay,
	"inline-grid": computed.InlineGrid, "none": computed.DisplayNone, "contents": computed.Contents,
	"list-item": computed.Block, "flow-root": computed.Block, "table": computed.Block,
	"inline-table": computed.InlineBlock,
	"table-row":    computed.Block, "table-cell": computed.Block, "table-row-group": computed.Block,
	"table-header-group": computed.Block, "table-footer-group": computed.Block, "table-column": computed.Block,
	"table-column-group": computed.Block, "table-caption": computed.Block,
	"-webkit-box": computed.FlexDisplay, "-webkit-inline-box": computed.InlineFlex,
	kwRuby:      computed.Inline,
	"ruby-text": computed.Block,
}

//nolint:gochecknoglobals // lookup table
var rubyParts = map[string]computed.RubyPart{
	kwRuby:      computed.RubyRoot,
	"ruby-text": computed.RubyText,
}

//nolint:gochecknoglobals // lookup table
var tableParts = map[string]computed.TablePart{
	"table-row": computed.TableRow, "table-cell": computed.TableCell, "table-row-group": computed.TableRowGroup,
	"table-header-group": computed.TableHeaderGroup, "table-footer-group": computed.TableFooterGroup,
	"table-column": computed.TableColumn, "table-column-group": computed.TableColumnGroup,
	"table-caption": computed.TableCaption,
}

//nolint:gochecknoglobals,goconst // lookup tables
var (
	alignWords4 = map[string]computed.Align{
		"normal": computed.AlignNormal, "auto": computed.AlignAuto, "stretch": computed.AlignStretch,
		"start": computed.AlignStart, "end": computed.AlignEnd, "flex-start": computed.AlignFlexStart,
		"flex-end": computed.AlignFlexEnd, "flow-start": computed.AlignFlexStart, "flow-end": computed.AlignFlexEnd,
		"center": computed.AlignCenter, "baseline": computed.AlignBaseline,
		"space-between": computed.AlignSpaceBetween, "space-around": computed.AlignSpaceAround,
		"space-evenly": computed.AlignSpaceEvenly, "self-start": computed.AlignStart, "self-end": computed.AlignEnd,
		"left": computed.AlignStart, "right": computed.AlignEnd, "legacy": computed.AlignNormal,
		"anchor-center": computed.AlignAnchorCenter,
	}
	borderStyles = map[string]computed.BorderStyle{
		"none": computed.BorderNone, "hidden": computed.BorderNone, "solid": computed.BorderSolid,
		"dashed": computed.BorderDashed, "dotted": computed.BorderDotted,
		"inset": computed.BorderInset, "outset": computed.BorderOutset,
		"groove": computed.BorderGroove, "ridge": computed.BorderRidge, "double": computed.BorderDouble,
	}
	outlineStyles = func() map[string]computed.BorderStyle {
		m := maps.Clone(borderStyles)
		m["auto"] = computed.BorderAuto
		return m
	}()
	overflows = map[string]computed.Overflow{
		"visible": computed.Visible, "hidden": computed.Hidden, "clip": computed.Clip,
		"scroll": computed.Scroll, "auto": computed.OverflowAuto,
	}
)

// breaks has every word the grammar accepts: the page words break nothing
// here, where columns are the only fragmentation, and read as auto.
//
//nolint:gochecknoglobals,goconst // a keyword table
var breaks = map[string]computed.Break{
	"avoid": computed.BreakAvoid, "avoid-column": computed.BreakAvoid, "column": computed.BreakColumn,
	"auto": computed.BreakAuto, "avoid-page": computed.BreakAuto, "page": computed.BreakAuto,
	"left": computed.BreakAuto, "right": computed.BreakAuto, "always": computed.BreakAuto,
}

//nolint:gochecknoglobals // lookup tables
var (
	directions   = map[string]computed.Direction{"ltr": computed.LTR, "rtl": computed.RTL}
	writingModes = map[string]computed.WritingMode{"horizontal-tb": computed.HorizontalTB,
		"vertical-rl": computed.VerticalRL,
		"vertical-lr": computed.VerticalLR, "sideways-rl": computed.SidewaysRL, "sideways-lr": computed.SidewaysLR,
		"lr": computed.HorizontalTB, "lr-tb": computed.HorizontalTB, "rl": computed.HorizontalTB,
		"rl-tb": computed.HorizontalTB,
		"tb":    computed.VerticalRL, "tb-rl": computed.VerticalRL}
	unicodeBidis = map[string]computed.UnicodeBidi{"normal": computed.BidiNormal, "embed": computed.BidiEmbed,
		"isolate": computed.BidiIsolate, "bidi-override": computed.BidiOverride,
		"isolate-override": computed.BidiIsolateOverride,
		"plaintext":        computed.BidiPlaintext}
)

// sided is the keyword c of m, inline-start and inline-end the left or
// the right side as the element's direction has them.
func sided[T any](x *ctx, c Component, m map[string]T, left, right T) T {
	switch strings.ToLower(c.Text) {
	case "inline-start":
		if x.c.Dir == computed.RTL {
			return right
		}
		return left
	case "inline-end":
		if x.c.Dir == computed.RTL {
			return left
		}
		return right
	}
	return m[strings.ToLower(c.Text)]
}

func borderWidthOf(x *ctx, v []Component) float32 {
	switch {
	case isWord(v[0], "thin"):
		return 1
	case isWord(v[0], "medium"):
		return 3
	case isWord(v[0], "thick"):
		return 5
	}
	return x.px(v[0])
}

// firstRule has p set from the first value of a gap rule list: the one
// a rule is drawn with.
func firstRule(p prop) prop {
	set := p.set
	p.set = func(x *ctx, v []Component) {
		first := []Component{firstRuleValue(v)}
		set(x, first)
	}
	return p
}

func cornerOf(x *ctx, v []Component) computed.Size[computed.Length] {
	parts := items(v)
	width := x.length(parts[0])
	height := width
	if len(parts) == 2 {
		height = x.length(parts[1])
	}
	return computed.Size[computed.Length]{Width: width, Height: height}
}

func inheritDisplay(dst, src *computed.Computed) {
	dst.Display, dst.ListItem, dst.FlowRoot, dst.Table = src.Display, src.ListItem, src.FlowRoot, src.Table
	dst.TablePart, dst.WebkitBox = src.TablePart, src.WebkitBox
	dst.Ruby = src.Ruby
}

// boxed reports whether display at t between a's and b's is b's: as
// any discrete value from halfway, but all inside the interval when a's is
// none and b's is not, and none of it when b's is none and a's is not, so
// the element shows a box all along.
func boxed(a, b *computed.Computed, t float32) bool {
	switch none := computed.DisplayNone; {
	case t <= 0:
		return false
	case t >= 1:
		return true
	case a.Display == none && b.Display != none:
		return true
	case b.Display == none && a.Display != none:
		return false
	}
	return t >= 0.5
}

func sideProps(prefix, suffix string, how interp[computed.Length],
	get func(*computed.Computed) *computed.Sides[computed.Length]) map[string]prop {
	return map[string]prop{
		prefix + kwTop + suffix:    lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Top }, how),
		prefix + kwRight + suffix:  lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Right }, how),
		prefix + kwBottom + suffix: lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Bottom }, how),
		prefix + kwLeft + suffix:   lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Left }, how),
	}
}

//nolint:gochecknoglobals,goconst // the longhands' table
var props = func() map[string]prop {
	m := map[string]prop{
		"display": {
			set: func(x *ctx, v []Component) {
				x.c.Display = displays[strings.ToLower(v[0].Text)]
				x.c.ListItem = isWord(v[0], "list-item")
				x.c.FlowRoot = isWord(v[0], "flow-root")
				x.c.Table = isWord(v[0], "table") || isWord(v[0], "inline-table")
				x.c.TablePart = tableParts[strings.ToLower(v[0].Text)]
				x.c.Ruby = rubyParts[strings.ToLower(v[0].Text)]
				x.c.WebkitBox = isWord(v[0], "-webkit-box", "-webkit-inline-box")
			},
			inherit: inheritDisplay,
			anim: anim{kind: discrete, lerp: func(dst, a, b *computed.Computed, t float32) bool {
				src := a
				if boxed(a, b, t) {
					src = b
				}
				inheritDisplay(dst, src)
				return true
			}},
		},
		propInitialLetter: field(func(c *computed.Computed) *computed.InitialLetter { return &c.InitialLetter },
			initialLetterOf, flips[computed.InitialLetter]()),
		"float": field(func(c *computed.Computed) *computed.Float { return &c.Float },
			func(x *ctx, v []Component) computed.Float {
				return sided(x, v[0], map[string]computed.Float{"none": computed.FloatNone, "left": computed.FloatLeft,
					"right": computed.FloatRight}, computed.FloatLeft, computed.FloatRight)
			}, flips[computed.Float]()),
		"direction": {
			set:     func(x *ctx, v []Component) { x.c.Dir = directions[strings.ToLower(v[0].Text)] },
			inherit: func(dst, src *computed.Computed) { dst.Dir = src.Dir },
			anim:    anim{kind: still},
		},
		propWritingMode: {
			set:     func(x *ctx, v []Component) { x.c.Mode = writingModes[strings.ToLower(v[0].Text)] },
			inherit: func(dst, src *computed.Computed) { dst.Mode = src.Mode },
			anim:    anim{kind: still},
		},
		"text-orientation": keyword(func(c *computed.Computed) *computed.TextOrientation { return &c.Orientation },
			map[string]computed.TextOrientation{"mixed": computed.OrientMixed, "upright": computed.OrientUpright,
				"sideways": computed.OrientSideways, "sideways-right": computed.OrientSideways}),
		"text-combine-upright": keyword(func(c *computed.Computed) *bool { return &c.Combine },
			map[string]bool{"none": false, "all": true}),
		"unicode-bidi": {
			set:     func(x *ctx, v []Component) { x.c.Bidi = unicodeBidis[strings.ToLower(v[0].Text)] },
			inherit: func(dst, src *computed.Computed) { dst.Bidi = src.Bidi },
			anim:    anim{kind: still},
		},
		"vertical-align": {
			set: func(x *ctx, v []Component) {
				x.c.VerticalShift = computed.Length{}
				if v[0].Kind == Ident {
					x.c.VerticalAlign = verticalAligns[strings.ToLower(v[0].Text)]
					return
				}
				x.c.VerticalAlign, x.c.VerticalShift = computed.AlignLength, x.length(v[0])
			},
			inherit: func(dst, src *computed.Computed) {
				dst.VerticalAlign, dst.VerticalShift = src.VerticalAlign, src.VerticalShift
			},
			anim: anim{kind: interpolated,
				lerp: func(dst, a, b *computed.Computed, t float32) bool {
					if a.VerticalAlign != computed.AlignLength || b.VerticalAlign != computed.AlignLength {
						return false
					}
					l, ok := lerpLength(a.VerticalShift, b.VerticalShift, t, false)
					if ok {
						dst.VerticalAlign, dst.VerticalShift = computed.AlignLength, l
					}
					return ok
				},
				equal: func(a, b *computed.Computed) bool {
					return a.VerticalAlign == b.VerticalAlign && a.VerticalShift == b.VerticalShift
				},
				add: func(dst, a, b *computed.Computed, _ bool) bool {
					if a.VerticalAlign != computed.AlignLength || b.VerticalAlign != computed.AlignLength {
						return false
					}
					l, ok := addLength(a.VerticalShift, b.VerticalShift)
					if ok {
						dst.VerticalAlign, dst.VerticalShift = computed.AlignLength, l
					}
					return ok
				},
			},
		},
		"clear": field(func(c *computed.Computed) *computed.Clear { return &c.Clear },
			func(x *ctx, v []Component) computed.Clear {
				return sided(x, v[0], map[string]computed.Clear{"none": computed.ClearNone, "left": computed.ClearLeft,
					"right": computed.ClearRight, "both": computed.ClearBoth}, computed.ClearLeft, computed.ClearRight)
			}, flips[computed.Clear]()),
		"container-type": {
			set: func(x *ctx, v []Component) {
				x.c.ContainerType, x.c.ContainerScrollState = computed.ContainerNormal, false
				for _, c := range v {
					switch {
					case isWord(c, "size"):
						x.c.ContainerType = computed.ContainerSize
					case isWord(c, "inline-size"):
						x.c.ContainerType = computed.ContainerInlineSize
					case isWord(c, kwScrollState):
						x.c.ContainerScrollState = true
					}
				}
			},
			inherit: func(dst, src *computed.Computed) {
				dst.ContainerType, dst.ContainerScrollState = src.ContainerType, src.ContainerScrollState
			},
			anim: anim{kind: discrete},
		},
		"container-name": plain(func(c *computed.Computed) *[]string { return &c.ContainerNames },
			func(v []Component) []string {
				if isWord(v[0], kwNone) {
					return nil
				}
				names := make([]string, len(v))
				for i, c := range v {
					names[i] = c.Text
				}
				return names
			}, flips[[]string]()),
		"box-sizing": keyword(func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing },
			map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}),
		"position": keyword(func(c *computed.Computed) *computed.Position {
			return &c.Position
		}, map[string]computed.Position{
			"static": computed.Static, "relative": computed.Relative, "absolute": computed.Absolute,
			"fixed": computed.FixedPosition, "sticky": computed.Sticky,
		}),
		"width":         widthProp(),
		"height":        sizeProp(func(c *computed.Computed) *computed.Length { return &c.Size.Height }),
		"min-width":     sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Width }),
		"min-height":    sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Height }),
		"max-width":     sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Width }),
		"max-height":    sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Height }),
		propAspectRatio: aspectRatioProp(),
		"overflow-x":    keyword(func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Width }, overflows),
		"overflow-y":    keyword(func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Height }, overflows),
		propZIndex: {
			set: func(x *ctx, v []Component) {
				x.c.ZAuto = isWord(v[0], "auto")
				x.c.ZIndex = 0
				if !x.c.ZAuto {
					x.c.ZIndex = x.whole(v[0])
				}
			},
			inherit: func(dst, src *computed.Computed) { dst.ZIndex, dst.ZAuto = src.ZIndex, src.ZAuto },
			anim: anim{kind: interpolated,
				lerp: func(dst, a, b *computed.Computed, t float32) bool {
					if a.ZAuto || b.ZAuto {
						return false
					}
					dst.ZIndex, _ = integers(math.MinInt).lerp(a.ZIndex, b.ZIndex, t)
					dst.ZAuto = false
					return true
				},
				equal: func(a, b *computed.Computed) bool { return a.ZIndex == b.ZIndex && a.ZAuto == b.ZAuto },
			},
		},

		"flex-direction": keyword(func(c *computed.Computed) *computed.FlexDirection { return &c.OwnFlex().Direction },
			map[string]computed.FlexDirection{"row": computed.Row, "row-reverse": computed.RowReverse,
				"column": computed.Column, "column-reverse": computed.ColumnReverse}),
		propFlexWrap: field(
			func(c *computed.Computed) *computed.FlexWrap { return &c.OwnFlex().Wrap }, flexWrapOf, flips[computed.FlexWrap]()),
		propFlexLineCount: field(func(c *computed.Computed) *int { return &c.OwnFlex().LineCount },
			lineCountOf, integers(1)),
		"flex-grow": field(func(c *computed.Computed) *float32 { return &c.OwnFlex().Grow },
			func(x *ctx, v []Component) float32 { return x.num(v[0]) }, numbers(0, math.MaxFloat32)),
		"flex-shrink": field(func(c *computed.Computed) *float32 { return &c.OwnFlex().Shrink },
			func(x *ctx, v []Component) float32 { return x.num(v[0]) }, numbers(0, math.MaxFloat32)),
		"flex-basis": sizeProp(func(c *computed.Computed) *computed.Length { return &c.OwnFlex().Basis }),
		"row-gap": lengthField(func(c *computed.Computed) *computed.Length {
			return &c.OwnFlex().Gap.Height
		}, sizeLength),
		"column-gap": lengthField(func(c *computed.Computed) *computed.Length {
			return &c.OwnFlex().Gap.Width
		}, sizeLength),
		"align-items":   selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignItems }),
		"align-self":    selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignSelf }),
		"align-content": alignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignContent }),
		"justify-content": justifyContentField(func(c *computed.Computed) *computed.Align {
			return &c.OwnFlex().JustifyContent
		}),
		"justify-items": selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifyItems }),
		"justify-self":  selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifySelf }),
		propOrder: field(func(c *computed.Computed) *int { return &c.OwnFlex().Order },
			func(x *ctx, v []Component) int { return x.whole(v[0]) }, integers(math.MinInt)),

		propColumnCount: field(func(c *computed.Computed) *int { return &c.ColumnCount },
			func(x *ctx, v []Component) int {
				if isWord(v[0], kwAuto) {
					return 0
				}
				return max(x.whole(v[0]), 1)
			}, counts),
		"column-width": lengthField(func(c *computed.Computed) *computed.Length { return &c.ColumnWidth }, sizeLength),
		"column-height": lengthField(func(c *computed.Computed) *computed.Length { return &c.ColumnHeight },
			sizeLength),
		"column-wrap": keyword(func(c *computed.Computed) *computed.ColumnWrap { return &c.ColumnWrap }, columnWraps),
		"column-fill": plain(func(c *computed.Computed) *bool { return &c.ColumnFillAuto },
			func(v []Component) bool { return isWord(v[0], "auto") }, flips[bool]()),
		"column-span": plain(func(c *computed.Computed) *bool { return &c.ColumnSpanAll },
			func(v []Component) bool { return isWord(v[0], kwAll) }, flips[bool]()),
		propColumnRuleWidth: movingRuleList(firstRule(field(columnRuleWidth, borderWidthOf, widths)),
			columnRuleWidths, columnRuleWidth, ruleWidthOf, widths),
		"column-rule-style": firstRule(keyword(func(c *computed.Computed) *computed.BorderStyle { return &c.ColumnRuleStyle },
			borderStyles)),
		"column-rule-color": movingRuleList(firstRule(currentField(computed.ColumnRuleCurrent, columnRuleColor)),
			columnRuleColors, columnRuleColor, ruleColorOf, colors),
		propRowRuleWidth: movingRuleList(firstRule(field(rowRuleWidth, borderWidthOf, widths)),
			rowRuleWidths, rowRuleWidth, ruleWidthOf, widths),
		"row-rule-style": firstRule(keyword(func(c *computed.Computed) *computed.BorderStyle { return &c.RowRuleStyle },
			borderStyles)),
		"row-rule-color": movingRuleList(firstRule(currentField(computed.RowRuleCurrent, rowRuleColor)),
			rowRuleColors, rowRuleColor, ruleColorOf, colors),
		"column-rule-break": keyword(func(c *computed.Computed) *computed.RuleBreak { return &c.ColumnRuleBreak },
			ruleBreaks),
		"row-rule-break": keyword(func(c *computed.Computed) *computed.RuleBreak { return &c.RowRuleBreak }, ruleBreaks),
		"column-rule-visibility-items": keyword(func(c *computed.Computed) *computed.RuleItems { return &c.ColumnRuleItems },
			ruleItems),
		"row-rule-visibility-items": keyword(func(c *computed.Computed) *computed.RuleItems { return &c.RowRuleItems },
			ruleItems),
		"rule-overlap": plain(func(c *computed.Computed) *bool { return &c.ColumnOverRow },
			func(v []Component) bool { return isWord(v[0], "column-over-row") }, flips[bool]()),
		"break-inside": plain(func(c *computed.Computed) *bool { return &c.BreakInsideAvoid },
			func(v []Component) bool { return isWord(v[0], "avoid", "avoid-column") }, flips[bool]()),
		"break-before": keyword(func(c *computed.Computed) *computed.Break { return &c.BreakBefore }, breaks),
		"break-after":  keyword(func(c *computed.Computed) *computed.Break { return &c.BreakAfter }, breaks),
		"line-clamp": {
			set: func(x *ctx, v []Component) {
				x.c.LineClamp, x.c.NoEllipsis, x.c.ClampAuto, x.c.ClampLegacy = 0, false, false, false
				for _, c := range v {
					if c.Kind == Number {
						x.c.LineClamp = int(c.Num)
					}
					x.c.NoEllipsis = x.c.NoEllipsis || isWord(c, "no-ellipsis")
					x.c.ClampLegacy = x.c.ClampLegacy || isWord(c, "-webkit-legacy")
				}
				x.c.ClampAuto = x.c.LineClamp == 0 && !isWord(v[0], "none")
			},
			inherit: func(dst, src *computed.Computed) {
				dst.LineClamp, dst.NoEllipsis = src.LineClamp, src.NoEllipsis
				dst.ClampAuto, dst.ClampLegacy = src.ClampAuto, src.ClampLegacy
			},
			anim: anim{kind: discrete},
		},
		"-webkit-line-clamp": plain(func(c *computed.Computed) *int { return &c.WebkitLineClamp }, clampOf,
			flips[int]()),
		"-webkit-box-orient": plain(func(c *computed.Computed) *bool { return &c.BoxVertical },
			func(v []Component) bool { return isWord(v[0], "vertical", "block-axis") }, flips[bool]()),
		"-webkit-box-pack": keyword(func(c *computed.Computed) *computed.Align { return &c.BoxPack },
			map[string]computed.Align{"start": computed.AlignFlexStart, "end": computed.AlignFlexEnd,
				"center": computed.AlignCenter, kwJustify: computed.AlignSpaceBetween}),
		"-webkit-box-align": keyword(func(c *computed.Computed) *computed.Align { return &c.BoxAlign },
			map[string]computed.Align{"start": computed.AlignFlexStart, "end": computed.AlignFlexEnd,
				"center": computed.AlignCenter, "baseline": computed.AlignBaseline, "stretch": computed.AlignStretch}),
		"-webkit-box-direction": plain(func(c *computed.Computed) *bool { return &c.BoxReverse },
			func(v []Component) bool { return isWord(v[0], "reverse") }, flips[bool]()),
		"-webkit-box-flex": field(func(c *computed.Computed) *float32 { return &c.BoxFlex },
			func(x *ctx, v []Component) float32 { return x.num(v[0]) }, numbers(0, math.MaxFloat32)),
		"-webkit-box-ordinal-group": plain(func(c *computed.Computed) *int { return &c.BoxOrdinal },
			func(v []Component) int { return int(v[0].Num) }, integers(1)),
		propOrphans: field(func(c *computed.Computed) *int { return &c.Orphans },
			func(x *ctx, v []Component) int { return max(x.whole(v[0]), 1) }, integers(1)),
		propWidows: field(func(c *computed.Computed) *int { return &c.Widows },
			func(x *ctx, v []Component) int { return max(x.whole(v[0]), 1) }, integers(1)),

		"grid-template-columns": templateTracks(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Columns, &c.OwnGrid().Subgrid.Width
		}),
		"grid-template-rows": templateTracks(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Rows, &c.OwnGrid().Subgrid.Height
		}),
		"grid-template-areas": plain(func(c *computed.Computed) *[]computed.GridArea { return &c.OwnGrid().Areas },
			templateAreas, flips[[]computed.GridArea]()),
		"grid-auto-columns": field(func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoColumns },
			(*ctx).autoTracks, flips[[]computed.Track]()),
		"grid-auto-rows": field(func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoRows },
			(*ctx).autoTracks, flips[[]computed.Track]()),
		"grid-lanes-direction": plain(func(c *computed.Computed) *computed.LanesDirection { return &c.OwnGrid().Lanes },
			lanesDirectionOf, flips[computed.LanesDirection]()),
		"grid-lanes-pack": plain(func(c *computed.Computed) *bool { return &c.OwnGrid().LanesDense },
			func(v []Component) bool { return isWord(v[0], "dense") }, flips[bool]()),
		"fit-tolerance": field(func(c *computed.Computed) *computed.FitTolerance { return &c.OwnGrid().FitTolerance },
			fitToleranceOf, tolerances),
		"grid-auto-flow": plain(
			func(c *computed.Computed) *computed.GridFlow { return &c.OwnGrid().Flow },
			func(v []Component) computed.GridFlow {
				column, dense := false, false
				for _, c := range v {
					column = column || isWord(c, "column")
					dense = dense || isWord(c, "dense")
				}
				switch {
				case column && dense:
					return computed.FlowColumnDense
				case column:
					return computed.FlowColumn
				case dense:
					return computed.FlowRowDense
				}
				return computed.FlowRow
			}, flips[computed.GridFlow](),
		),
		"grid-column-start": field(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[0] },
			gridLine, flips[computed.GridLine]()),
		"grid-column-end": field(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[1] },
			gridLine, flips[computed.GridLine]()),
		"grid-row-start": field(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[0] },
			gridLine, flips[computed.GridLine]()),
		"grid-row-end": field(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[1] },
			gridLine, flips[computed.GridLine]()),

		"font-family": writtenBy(
			plain(
				func(c *computed.Computed) *[]string { return &c.Font.Family },
				familiesOf, flips[[]string](),
			),
			familiesText,
		),
		"font-size": field(func(c *computed.Computed) *float32 { return &c.Font.Size },
			(*ctx).fontSize, numbers(0, math.MaxFloat32)),
		"font-weight": field(func(c *computed.Computed) *float32 { return &c.Font.Weight }, (*ctx).fontWeight, weights),
		propFontStyle: fontStyleProp(),
		propFontPalette: field(func(c *computed.Computed) *string { return &c.Font.Palette }, paletteOf,
			palettesMoving),
		"font-stretch": field(func(c *computed.Computed) *float32 { return &c.Font.Stretch },
			func(x *ctx, v []Component) float32 {
				if v[0].Kind == Function {
					return x.stretchOf(v[0])
				}
				if w, ok := fontStretch(v[0]); ok {
					return w
				}
				return 100
			}, numbers(0, math.MaxFloat32)),
		propSynthWeight:    synthesisProp(propSynthWeight),
		propSynthStyle:     synthesisProp(propSynthStyle),
		propSynthSmallCaps: synthesisProp(propSynthSmallCaps),
		propSynthPosition:  synthesisProp(propSynthPosition),
		propFontVariations: field(func(c *computed.Computed) *[]computed.FontVariation { return &c.Font.Variations },
			func(_ *ctx, v []Component) []computed.FontVariation {
				out, _ := fontVariations(v)
				return out
			}, fontVariationsMoving),
		"line-height": field(
			func(c *computed.Computed) *computed.LineHeight { return &c.LineHeight },
			func(x *ctx, v []Component) computed.LineHeight {
				switch {
				case isWord(v[0], "normal"):
					return computed.LineHeight{Normal: true}
				case v[0].Kind == Number:
					return computed.LineHeight{Factor: float32(v[0].Num)}
				case v[0].Kind == Function:
					d, _ := parseDim(v[0])
					v := computed.Finite(d.Absolute(x.units(&d)).Resolve(float64(x.em)), math.MaxFloat32)
					if d.Type() == typeNumber {
						return computed.LineHeight{Factor: v}
					}
					return computed.LineHeight{Px: max(v, 0)}
				}
				l := x.length(v[0])
				return computed.LineHeight{Px: l.At(x.em)}
			}, lineHeights,
		),
		propCaps: keyword(func(c *computed.Computed) *computed.FontCaps { return &c.Font.Caps }, capsWords),
		propLigatures: field(func(c *computed.Computed) *string { return &c.FontVariant.Ligatures },
			variantField(propLigatures), flips[string]()),
		propNumeric: field(func(c *computed.Computed) *string { return &c.FontVariant.Numeric },
			variantField(propNumeric), flips[string]()),
		propEastAsian: field(func(c *computed.Computed) *string { return &c.FontVariant.EastAsian },
			variantField(propEastAsian), flips[string]()),
		propAlternates: field(func(c *computed.Computed) *string { return &c.FontVariant.Alternates },
			variantField(propAlternates), flips[string]()),
		propPosition: field(func(c *computed.Computed) *string { return &c.FontVariant.Position },
			variantField(propPosition), flips[string]()),
		propFeatures: field(func(c *computed.Computed) *string { return &c.FeatureSettings }, featureSettings,
			flips[string]()),
		propOpticalSizing: keyword(func(c *computed.Computed) *bool { return &c.NoOpticalSizing },
			map[string]bool{kwAuto: false, kwNone: true}),
		propKerning: keyword(func(c *computed.Computed) *computed.FontKerning { return &c.Kerning }, kerningWords),
		propFontSizeAdjust: field(func(c *computed.Computed) *computed.FontSizeAdjust { return &c.SizeAdjust },
			(*ctx).fontSizeAdjust, sizeAdjusts),
		propHyphens: field(func(c *computed.Computed) *string { return &c.Hyphenation.Hyphens }, hyphensOf,
			flips[string]()),
		propHyphenateCharacter: field(func(c *computed.Computed) *string { return &c.Hyphenation.Character },
			hyphenCharacterOf, flips[string]()),
		propHyphenateChars: field(func(c *computed.Computed) *computed.HyphenChars { return &c.Hyphenation.Chars },
			(*ctx).hyphenChars, hyphenCharsMoving),
		propHyphenateLines: field(func(c *computed.Computed) *computed.HyphenLines { return &c.Hyphenation.Lines },
			(*ctx).hyphenLines, hyphenLinesMoving),
		"letter-spacing": field(func(c *computed.Computed) *computed.Spacing { return &c.LetterSpacing },
			(*ctx).spacing, textSpacings),
		"word-spacing": field(func(c *computed.Computed) *computed.Spacing { return &c.WordSpacing },
			(*ctx).spacing, textSpacings),
		"color": describedTextColor().prop(),
		propColorScheme: field(func(c *computed.Computed) *computed.ColorScheme { return &c.ColorScheme },
			func(_ *ctx, v []Component) computed.ColorScheme { return colorScheme(v) }, flips[computed.ColorScheme]()),
		"-webkit-font-smoothing": {
			set: func(x *ctx, v []Component) {
				kw := strings.ToLower(v[0].Text)
				x.c.PixelText, x.c.ExactText, x.c.SubpixelText = kw == kwNone, kw == "antialiased", kw == "subpixel-antialiased"
			},
			inherit: func(dst, src *computed.Computed) {
				dst.PixelText, dst.ExactText, dst.SubpixelText = src.PixelText, src.ExactText, src.SubpixelText
			},
			anim: anim{kind: discrete},
		},
		"text-rendering": keyword(func(c *computed.Computed) *computed.TextRendering { return &c.TextRendering },
			map[string]computed.TextRendering{"auto": computed.TextRenderingAuto, "optimizespeed": computed.OptimizeSpeed,
				"optimizelegibility": computed.OptimizeLegibility, "geometricprecision": computed.GeometricPrecision}),
		propTextTransform: field(func(c *computed.Computed) *computed.TextTransform { return &c.TextTransform },
			textTransformOf, flips[computed.TextTransform]()),
		propTextAlignLast: field(func(c *computed.Computed) *string { return &c.AlignLast }, lowerKeyword,
			flips[string]()),
		propTextJustify: field(func(c *computed.Computed) *string { return &c.Justify }, justifyOf, flips[string]()),
		propInteractivity: field(func(c *computed.Computed) *string { return &c.Interactivity }, lowerKeyword,
			flips[string]()),
		propOverlay: field(func(c *computed.Computed) *string { return &c.Overlay }, overlayDeclared, flips[string]()),
		propAlignmentBaseline: field(func(c *computed.Computed) *string { return &c.Baseline.Alignment }, lowerKeyword,
			flips[string]()),
		propDominantBaseline: field(func(c *computed.Computed) *string { return &c.DominantBaseline }, lowerKeyword,
			flips[string]()),
		propBaselineSource: field(func(c *computed.Computed) *string { return &c.Baseline.Source }, lowerKeyword,
			flips[string]()),
		propBaselineShift: field(func(c *computed.Computed) *computed.BaselineShift { return &c.Baseline.Shift },
			baselineShiftOf, baselineShiftMoving),
		propWhiteSpaceTrim: field(func(c *computed.Computed) *string { return &c.WhiteSpaceTrim }, whiteSpaceTrimOf,
			flips[string]()),
		"text-align": keyword(func(c *computed.Computed) *computed.TextAlign { return &c.TextAlign },
			map[string]computed.TextAlign{"start": computed.Start, "end": computed.End, "left": computed.Left,
				"right":  computed.Right,
				"center": computed.Center, "justify": computed.Justify, "-webkit-left": computed.BlockLeft,
				"-webkit-right": computed.BlockRight, "-webkit-center": computed.BlockCenter}),
		"text-indent": textIndentProp(),
		"caption-side": keyword(func(c *computed.Computed) *computed.CaptionSide { return &c.CaptionSide },
			map[string]computed.CaptionSide{"top": computed.CaptionTop, "bottom": computed.CaptionBottom}),
		"empty-cells": plain(func(c *computed.Computed) *bool { return &c.EmptyCellsHide },
			func(v []Component) bool { return isWord(v[0], "hide") }, flips[bool]()),
		"border-collapse": plain(func(c *computed.Computed) *bool { return &c.BorderCollapse },
			func(v []Component) bool { return isWord(v[0], "collapse") }, flips[bool]()),
		"table-layout": keyword(func(c *computed.Computed) *computed.TableLayout { return &c.TableLayout },
			map[string]computed.TableLayout{"auto": computed.TableAuto, "fixed": computed.TableFixed}),
		"border-spacing": {
			set: func(x *ctx, v []Component) {
				v = items(v)
				h := x.px(v[0])
				x.c.BorderSpacing = [2]float32{h, h}
				if len(v) > 1 {
					x.c.BorderSpacing[1] = x.px(v[1])
				}
			},
			inherit: func(dst, src *computed.Computed) { dst.BorderSpacing = src.BorderSpacing },
			anim:    spacings.on(func(c *computed.Computed) *[2]float32 { return &c.BorderSpacing }),
		},
		"overflow-wrap": {
			set: func(x *ctx, v []Component) {
				x.c.BreakWord = !isWord(v[0], "normal")
				x.c.BreakAnywhere = isWord(v[0], "anywhere")
			},
			inherit: func(dst, src *computed.Computed) { dst.BreakWord, dst.BreakAnywhere = src.BreakWord, src.BreakAnywhere },
			anim:    anim{kind: discrete},
		},
		"text-decoration-skip-ink": keyword(func(c *computed.Computed) *computed.SkipInk { return &c.SkipInk },
			map[string]computed.SkipInk{"auto": computed.SkipInkAuto, "all": computed.SkipInkAll, "none": computed.SkipInkNone}),
		"tab-size": field(func(c *computed.Computed) *computed.TabSize { return &c.TabSize },
			func(x *ctx, v []Component) computed.TabSize {
				if d, err := parseDim(v[0]); err == nil && d.Type() == typeNumber {
					return computed.TabSize{Spaces: x.number(v[0], 0)}
				}
				return computed.TabSize{Px: x.px(v[0]), Length: true}
			}, tabSizes),
		"word-break": keyword(func(c *computed.Computed) *computed.WordBreak { return &c.WordBreak },
			map[string]computed.WordBreak{"normal": computed.WordBreakNormal, "break-all": computed.BreakAll,
				"keep-all": computed.KeepAll, "break-word": computed.WordBreakBreakWord}),
		"line-break": keyword(func(c *computed.Computed) *computed.LineBreak { return &c.LineBreak },
			map[string]computed.LineBreak{"auto": computed.LineBreakAuto, "loose": computed.LineBreakLoose,
				"normal": computed.LineBreakNormal, "strict": computed.LineBreakStrict, "anywhere": computed.LineBreakAnywhere}),
		"scrollbar-width": {
			set: func(x *ctx, v []Component) {
				x.c.ScrollbarNone, x.c.ScrollbarThin = isWord(v[0], "none"), isWord(v[0], "thin")
			},
			inherit: func(dst, src *computed.Computed) {
				dst.ScrollbarNone, dst.ScrollbarThin = src.ScrollbarNone, src.ScrollbarThin
			},
			anim: anim{kind: discrete},
		},
		"scrollbar-gutter": scrollbarGutter(),
		"scrollbar-color":  scrollbarColor(),
		"text-overflow": inWords(
			plain(
				func(c *computed.Computed) *bool { return &c.Ellipsis },
				func(v []Component) bool { return isWord(v[0], "ellipsis") },
				flips[bool](),
			),
			"clip", "ellipsis",
		),
		"list-style-image": {
			set: func(x *ctx, v []Component) {
				x.c.ListImage, x.c.ListGradient = "", nil
				switch {
				case isWord(v[0], kwNone):
				case gradientTerm(v[0]) == nil:
					x.c.ListGradient = x.gradient(v[0])
				default:
					x.c.ListImage = imageSource(x, v)
				}
			},
			inherit: func(dst, src *computed.Computed) { dst.ListImage, dst.ListGradient = src.ListImage, src.ListGradient },
			anim:    anim{kind: discrete},
		},
		"list-style-position": plain(func(c *computed.Computed) *bool { return &c.ListInside },
			func(v []Component) bool { return isWord(v[0], "inside") }, flips[bool]()),
		propListStyleType: {
			set:     listStyle,
			inherit: func(dst, src *computed.Computed) { dst.ListStyle, dst.ListName = src.ListStyle, src.ListName },
			anim:    anim{kind: discrete},
		},
		"visibility": {
			set: func(x *ctx, v []Component) {
				x.c.Visible, x.c.Collapse = isWord(v[0], "visible"), isWord(v[0], "collapse")
			},
			inherit: func(dst, src *computed.Computed) { dst.Visible, dst.Collapse = src.Visible, src.Collapse },
			anim:    visibility.on(func(c *computed.Computed) *bool { return &c.Visible }),
		},
		"pointer-events": inWords(
			plain(
				func(c *computed.Computed) *bool { return &c.PointerNone },
				func(v []Component) bool { return isWord(v[0], kwNone) },
				flips[bool](),
			),
			kwAuto, kwNone,
		),
		"app-region": keyword(func(c *computed.Computed) *computed.AppRegion { return &c.AppRegion },
			map[string]computed.AppRegion{"drag": computed.AppRegionDrag, "no-drag": computed.AppRegionNoDrag,
				"none": computed.AppRegionNoDrag}),
		"user-select": inWords(plain(func(c *computed.Computed) *computed.UserSelect { return &c.UserSelect },
			func(v []Component) computed.UserSelect {
				switch strings.ToLower(v[0].Text) {
				case "text":
					return computed.SelectText
				case "none":
					return computed.SelectNone
				case kwAll:
					return computed.SelectAll
				}
				// auto set on an element is text in Chrome, whatever its parent
				return computed.SelectText
			}, flips[computed.UserSelect]()), "text", kwNone, kwAll),
		"cursor": inWords(plain(func(c *computed.Computed) *string { return &c.Cursor }, func(v []Component) string {
			// the keyword ends the list; its images ui does not draw
			keyword := v[len(v)-1]
			if isWord(keyword, "auto") {
				return ""
			}
			return strings.ToLower(keyword.Text)
		}, flips[string]()), cursorWords...),

		"background-color": colorField(func(c *computed.Computed) *color.Color { return &c.Background }, colors).painted(),
		"background-image": layered(func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages },
			backgroundImage, flips[[]computed.Image]()),
		"background-size": layered(func(c *computed.Computed) *[]computed.BackgroundSize { return &c.BackgroundSizes },
			(*ctx).backgroundSize, repeatable(backgroundSizes, computed.BackgroundSize{})),
		"background-repeat": layered(func(c *computed.Computed) *[]computed.BackgroundRepeat { return &c.BackgroundRepeats },
			tiling, flips[[]computed.BackgroundRepeat]()),
		"background-attachment": layered(
			func(c *computed.Computed) *[]computed.BackgroundAttachment { return &c.BackgroundAttachments },
			wordOf(map[string]computed.BackgroundAttachment{
				"scroll": computed.AttachScroll, "fixed": computed.AttachFixed, "local": computed.AttachLocal,
			}), flips[[]computed.BackgroundAttachment]()),
		"background-origin": layered(func(c *computed.Computed) *[]computed.BackgroundBox { return &c.BackgroundOrigins },
			wordOf(map[string]computed.BackgroundBox{
				"padding-box": computed.InitialBox, "border-box": computed.UnderBorder, "content-box": computed.UnderContent,
			}), flips[[]computed.BackgroundBox]()),
		"background-clip": layered(func(c *computed.Computed) *[]computed.BackgroundBox { return &c.BackgroundClips },
			wordOf(map[string]computed.BackgroundBox{
				"border-box": computed.InitialBox, "padding-box": computed.UnderPadding, "content-box": computed.UnderContent,
				"text": computed.UnderText,
			}), flips[[]computed.BackgroundBox]()),
		"mask-image": layered(func(c *computed.Computed) *[]computed.Image { return &c.OwnRare().MaskImages },
			backgroundImage, flips[[]computed.Image]()),
		"mask-size": layered(func(c *computed.Computed) *[]computed.BackgroundSize { return &c.OwnRare().MaskSizes },
			(*ctx).backgroundSize, repeatable(backgroundSizes, computed.BackgroundSize{})),
		"mask-repeat": layered(func(c *computed.Computed) *[]computed.BackgroundRepeat { return &c.OwnRare().MaskRepeats },
			tiling, flips[[]computed.BackgroundRepeat]()),
		propMaskPositionX: layered(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsX
		},
			func(x *ctx, v []Component) computed.BackgroundPosition {
				at, end := x.positionAxis(v)
				return computed.BackgroundPosition{X: at, FromRight: end}
			}, repeatable(positions, xStart)),
		propMaskPositionY: layered(func(c *computed.Computed) *[]computed.BackgroundPosition {
			return &c.OwnRare().MaskPositionsY
		},
			func(x *ctx, v []Component) computed.BackgroundPosition {
				at, end := x.positionAxis(v)
				return computed.BackgroundPosition{Y: at, FromBottom: end}
			}, repeatable(positions, yStart)),
		"mask-origin": layered(func(c *computed.Computed) *[]computed.BackgroundBox { return &c.OwnRare().MaskOrigins },
			wordOf(maskBoxes), flips[[]computed.BackgroundBox]()),
		"mask-clip": layered(func(c *computed.Computed) *[]computed.BackgroundBox { return &c.OwnRare().MaskClips },
			wordOf(maskBoxes), flips[[]computed.BackgroundBox]()),
		"mask-mode": layered(func(c *computed.Computed) *[]computed.MaskMode { return &c.OwnRare().MaskModes },
			wordOf(map[string]computed.MaskMode{
				"match-source": computed.MaskMatchSource, "alpha": computed.MaskAlpha, "luminance": computed.MaskLuminance,
			}), flips[[]computed.MaskMode]()),
		"mask-composite": layered(func(c *computed.Computed) *[]computed.MaskComposite { return &c.OwnRare().MaskComposites },
			wordOf(maskComposites), flips[[]computed.MaskComposite]()),
		"clip-path": field(func(c *computed.Computed) *computed.ClipPath { return &c.OwnRare().ClipPath }, clipPath,
			clipPaths).painted(),
		"border-shape": field(func(c *computed.Computed) *computed.BorderShape {
			return &c.OwnRare().BorderShape
		}, borderShapeOf,
			borderShapes),
		"shape-outside": field(func(c *computed.Computed) *computed.ClipPath {
			return &c.OwnRare().ShapeOutside
		}, shapeOutside,
			clipPaths),
		"shape-margin": lengthField(func(c *computed.Computed) *computed.Length {
			return &c.OwnRare().ShapeMargin
		}, sizeLength),
		"offset-path": field(func(c *computed.Computed) *computed.OffsetPath { return &c.OwnRare().OffsetPath }, offsetPath,
			offsetPaths),
		"offset-distance": lengthField(
			func(c *computed.Computed) *computed.Length { return &c.OwnRare().OffsetDistance }, anyLength),
		"offset-position": field(func(c *computed.Computed) *computed.OffsetPlace { return &c.OwnRare().OffsetPosition },
			offsetPlace, offsetPlaces),
		"offset-anchor": field(func(c *computed.Computed) *computed.OffsetPlace {
			return &c.OwnRare().OffsetAnchor
		}, offsetPlace,
			offsetPlaces),
		"offset-rotate": field(func(c *computed.Computed) *computed.OffsetRotation { return &c.OwnRare().OffsetRotate },
			offsetRotate, offsetRotations),
		"shape-image-threshold": field(func(c *computed.Computed) *float32 { return &c.OwnRare().ShapeImageThreshold },
			shapeImageThreshold, numbers(0, 1)),
		"clip": field(
			func(c *computed.Computed) *computed.ClipRect { return &c.OwnRare().Clip }, clipRect, clipRects).painted(),
		"text-shadow": field(func(c *computed.Computed) *[]computed.Shadow {
			return &c.TextShadows
		}, (*ctx).shadows, shadows),
		// thin, medium and thick are drawn 1, 3 and 5 pixels wide, as a
		// border's are, though Chrome's getComputedStyle writes them as
		// 48ths of the font size
		"-webkit-text-stroke-width": field(func(c *computed.Computed) *float32 { return &c.TextStroke.Width },
			borderWidthOf, flips[float32]()),
		"-webkit-text-stroke-color": currentField(computed.StrokeCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextStroke.Color }).painted(),
		"text-decoration-line": plain(func(c *computed.Computed) *computed.DecorationLine { return &c.TextDecoration.Line },
			decorationLine, flips[computed.DecorationLine]()),
		"text-decoration-style": keyword(func(c *computed.Computed) *computed.DecorationStyle {
			return &c.TextDecoration.Style
		},
			decorationStyles),
		"text-decoration-color": currentField(computed.DecorationCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextDecoration.Color }),
		propEmphasisColor: currentField(computed.EmphasisCurrent,
			func(c *computed.Computed) *color.Color { return &c.EmphasisColor }),
		propEmphasisStyle: field(func(c *computed.Computed) *string { return &c.EmphasisStyle }, emphasisStyleOf,
			flips[string]()),
		propEmphasisPosition: field(func(c *computed.Computed) *string { return &c.EmphasisPosition },
			emphasisPositionOf, flips[string]()),
		"text-decoration-thickness": field(func(c *computed.Computed) *computed.Length { return &c.TextDecoration.Thickness },
			decorationThicknessOf, anyLength),
		"text-underline-offset": lengthField(func(c *computed.Computed) *computed.Length { return &c.UnderlineOffset },
			anyLength),
		"text-underline-position": plain(
			func(c *computed.Computed) *computed.UnderlinePosition { return &c.UnderlinePosition }, underlinePosition,
			flips[computed.UnderlinePosition]()),
		"image-orientation": keyword(func(c *computed.Computed) *computed.ImageOrientation { return &c.ImageOrientation },
			map[string]computed.ImageOrientation{"from-image": computed.OrientFromImage, "none": computed.OrientNone}),
		"image-rendering": keyword(func(c *computed.Computed) *computed.ImageRendering { return &c.ImageRendering },
			map[string]computed.ImageRendering{"auto": computed.RenderAuto, "pixelated": computed.RenderPixelated}),
		"accent-color": autoColor(
			computed.AccentCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.AccentColor, &c.AccentAuto },
		),
		"caret-color": autoColor(
			computed.CaretCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.CaretColor, &c.CaretAuto },
		),

		"-webkit-text-fill-color": textFill(),

		"object-position": field(func(c *computed.Computed) *computed.BackgroundPosition { return &c.ObjectPosition },
			(*ctx).position, positions),
		"object-view-box": field(
			func(c *computed.Computed) *computed.ObjectViewBox { return &c.OwnRare().ObjectViewBox }, objectViewBox,
			viewBoxes),
		"object-fit": keyword(func(c *computed.Computed) *computed.ObjectFit { return &c.ObjectFit },
			map[string]computed.ObjectFit{"fill": computed.FitFill, "contain": computed.FitContain, "cover": computed.FitCover,
				"none": computed.FitNone, "scale-down": computed.FitScaleDown}),
		"border-image-source": borderImageSource(),
		"border-image-slice": filled(func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage }, field(
			func(c *computed.Computed) *computed.Sides[computed.ImageSlice] { return &c.OwnRare().BorderImage.Slice },
			imageSlicesOf, imageSlices,
		)),
		"border-image-width": field(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageWidth },
			(*ctx).imageWidthsOf, imageWidths,
		),
		"border-image-repeat": plain(
			func(c *computed.Computed) *[2]computed.ImageRepeat { return &c.OwnRare().BorderImageRepeat },
			imageRepeatsOf, flips[[2]computed.ImageRepeat](),
		),
		propMaskBoxSource: field(func(c *computed.Computed) *string { return &c.OwnRare().MaskBoxImage.Image.Source },
			imageSource, flips[string]()),
		propMaskBoxSlice: filled(func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBoxImage.Image }, field(
			func(c *computed.Computed) *computed.Sides[computed.ImageSlice] {
				return &c.OwnRare().MaskBoxImage.Image.Slice
			},
			imageSlicesOf,
			imageSlices,
		)),
		propMaskBoxWidth: field(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Width
			},
			(*ctx).imageWidthsOf, imageWidths),
		propMaskBoxOutset: field(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] {
				return &c.OwnRare().MaskBoxImage.Outset
			},
			(*ctx).imageWidthsOf, imageWidths),
		propMaskBoxRepeat: plain(func(c *computed.Computed) *[2]computed.ImageRepeat {
			return &c.OwnRare().MaskBoxImage.Repeat
		},
			imageRepeatsOf, flips[[2]computed.ImageRepeat]()),
		propMaskBorderSource: imageSourceField(func(c *computed.Computed) *computed.Image {
			return &c.OwnRare().MaskBorder.Image
		}),
		propMaskBorderSlice: filled(func(c *computed.Computed) *computed.Image {
			return &c.OwnRare().MaskBorder.Image
		}, field(
			func(c *computed.Computed) *computed.Sides[computed.ImageSlice] {
				return &c.OwnRare().MaskBorder.Image.Slice
			}, imageSlicesOf,
			imageSlices,
		)),
		propMaskBorderWidth: field(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Width },
			(*ctx).imageWidthsOf, imageWidths),
		propMaskBorderOutset: field(
			func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().MaskBorder.Outset },
			(*ctx).imageWidthsOf, imageWidths),
		propMaskBorderRepeat: plain(func(c *computed.Computed) *[2]computed.ImageRepeat {
			return &c.OwnRare().MaskBorder.Repeat
		},
			imageRepeatsOf, flips[[2]computed.ImageRepeat]()),
		propMaskBorderMode: keyword(func(c *computed.Computed) *bool { return &c.OwnRare().MaskBorderLuminance },
			map[string]bool{kwAlpha: false, kwLuminance: true}),
		"box-shadow": field(func(c *computed.Computed) *[]computed.Shadow { return &c.Shadows },
			(*ctx).shadows, shadows).painted(),
		propOutlineWidth: field(func(c *computed.Computed) *float32 { return &c.OutlineWidth }, borderWidthOf, widths),
		"outline-style":  keyword(func(c *computed.Computed) *computed.BorderStyle { return &c.OutlineStyle }, outlineStyles),
		"outline-color": currentField(computed.OutlineCurrent,
			func(c *computed.Computed) *color.Color { return &c.OutlineColor }).painted(),
		"outline-offset": field(func(c *computed.Computed) *float32 { return &c.OutlineOffset },
			func(x *ctx, v []Component) float32 { return x.px(v[0]) }, numbers(-math.MaxFloat32, math.MaxFloat32)),
		propOpacity: field(func(c *computed.Computed) *float32 { return &c.Opacity }, func(x *ctx, v []Component) float32 {
			return float32(clamp01(float64(x.num(v[0]))))
		}, numbers(0, 1)).painted(),
		"transform": field(func(c *computed.Computed) *[]computed.TransformOp { return &c.Transform },
			(*ctx).transform, transforms).painted(),
		"filter": field(func(c *computed.Computed) *[]computed.Filter { return &c.Filters }, (*ctx).filters,
			filters).painted(),
		"backdrop-filter": field(func(c *computed.Computed) *[]computed.Filter { return &c.BackdropFilters }, (*ctx).filters,
			filters).painted(),
		"mix-blend-mode": keyword(func(c *computed.Computed) *computed.BlendMode { return &c.BlendMode }, blendModes),
		"isolation": keyword(func(c *computed.Computed) *bool { return &c.Isolate },
			map[string]bool{"auto": false, "isolate": true}),
		"backface-visibility": keyword(func(c *computed.Computed) *bool { return &c.BackfaceHidden },
			map[string]bool{"visible": false, "hidden": true}),
		"background-blend-mode": layered(func(c *computed.Computed) *[]computed.BlendMode { return &c.BackgroundBlends },
			wordOf(blendModes), flips[[]computed.BlendMode]()),
		"transform-origin": withDepth(field(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.TransformOrigin },
			(*ctx).origin, pairs(anyLength))),
		"perspective": lengthField(func(c *computed.Computed) *computed.Length { return &c.Perspective }, sizeLength),
		"perspective-origin": field(func(c *computed.Computed) *computed.Size[computed.Length] {
			return &c.PerspectiveOrigin
		},
			perspectiveOrigin, pairs(anyLength)),
		"translate": field(func(c *computed.Computed) *computed.Translation { return &c.Translate },
			(*ctx).translate, translations).painted(),
		"rotate": field(func(c *computed.Computed) *computed.Rotation { return &c.Rotate },
			(*ctx).rotate, rotations).painted(),
		"scale": field(func(c *computed.Computed) *computed.Scaling { return &c.Scale },
			(*ctx).scale, scalings).painted(),
		"appearance": keyword(func(c *computed.Computed) *computed.Appearance { return &c.Appearance }, appearances),
		"resize": keyword(func(c *computed.Computed) *computed.Resize { return &c.Resize },
			map[string]computed.Resize{"none": computed.ResizeNone, "both": computed.ResizeBoth,
				"horizontal": computed.ResizeHorizontal, "vertical": computed.ResizeVertical, "block": computed.ResizeBlock,
				"inline": computed.ResizeInline,
				// Chrome computes auto as both, on any box
				"auto": computed.ResizeBoth}),

		"border-top-left-radius": field(func(c *computed.Computed) *computed.Size[computed.Length] {
			return &c.Radius.TopLeft
		},
			cornerOf, pairs(sizeLength)),
		"border-top-right-radius": field(func(c *computed.Computed) *computed.Size[computed.Length] {
			return &c.Radius.TopRight
		},
			cornerOf, pairs(sizeLength)),
		"border-bottom-right-radius": field(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.BottomRight },
			cornerOf, pairs(sizeLength),
		),
		"border-bottom-left-radius": field(func(c *computed.Computed) *computed.Size[computed.Length] {
			return &c.Radius.BottomLeft
		},
			cornerOf, pairs(sizeLength)),
	}
	boxes := map[string]func(c *computed.Computed) *computed.Sides[computed.Length]{
		"margin-":  func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Margin },
		"padding-": func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Padding },
		"":         func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Inset },
	}
	how := map[string]interp[computed.Length]{"margin-": anyLength, "padding-": sizeLength, "": anyLength}
	for prefix, get := range boxes {
		maps.Copy(m, sideProps(prefix, "", how[prefix], get))
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		width := field(func(c *computed.Computed) *float32 { return sideOf(&c.BorderWidth, i) }, borderWidthOf, widths)
		m["border-"+side+"-width"] = width
		m["border-"+side+"-style"] = prop{
			set: func(x *ctx, v []Component) {
				*sideOf(&x.c.BorderStyle, i) = borderStyles[strings.ToLower(v[0].Text)]
				*sideOf(&x.c.BorderHidden, i) = isWord(v[0], "hidden")
			},
			inherit: func(dst, src *computed.Computed) {
				*sideOf(&dst.BorderStyle, i) = *sideOf(&src.BorderStyle, i)
				*sideOf(&dst.BorderHidden, i) = *sideOf(&src.BorderHidden, i)
			},
			anim: anim{kind: discrete},
		}
		m["border-"+side+"-color"] = currentField(computed.BorderTopCurrent<<i,
			func(c *computed.Computed) *color.Color { return sideOf(&c.BorderColor, i) }).painted()
	}
	m[propBorderImageOutset] = field(
		func(c *computed.Computed) *computed.Sides[computed.ImageWidth] { return &c.OwnRare().BorderImageOutset },
		(*ctx).imageWidthsOf, imageWidths)
	maps.Copy(m, contentProps())
	maps.Copy(m, anchorProps())
	maps.Copy(m, backgroundPositionProps())
	m[propContain] = containProp()
	m[propClipMargin] = clipMarginProp()
	m[propContentVisibility] = contentVisibilityProp()
	maps.Copy(m, containIntrinsicProps())
	maps.Copy(m, snapProps())
	maps.Copy(m, textWrapProps())
	for i, n := range shorthands["transition"] {
		m[n] = prop{
			set:     func(x *ctx, v []Component) { x.trans[i] = v },
			inherit: func(dst, src *computed.Computed) { dst.Transitions = src.Transitions },
			anim:    anim{kind: still},
		}
	}
	for i, n := range shorthands[shortAnimation] {
		m[n] = prop{
			set:     func(x *ctx, v []Component) { x.anims[i] = v },
			inherit: func(dst, src *computed.Computed) { dst.Animations = src.Animations },
			anim:    anim{kind: still},
		}
	}
	m[propAnimationComposition] = prop{
		set:     func(x *ctx, v []Component) { x.composite = v },
		inherit: func(dst, src *computed.Computed) { dst.Animations = src.Animations },
		anim:    anim{kind: still},
	}
	for name, get := range insetLonghands {
		m[name] = ruleInsetField(get)
	}
	maps.Copy(m, cornerShapeProps())
	return m
}()

// followColor gives the shadows given as currentColor the element's colour c, in a copy
// when one changes: inherited shadows are the parent's slice.
func followColor(shadows []computed.Shadow, c color.Color) []computed.Shadow {
	var out []computed.Shadow
	for i, sh := range shadows {
		if sh.CurrentColor && sh.Color != c {
			if out == nil {
				out = slices.Clone(shadows)
			}
			out[i].Color = c
		}
	}
	if out == nil {
		return shadows
	}
	return out
}

// followFilterColor gives the drop shadows given as currentColor the
// element's colour c, in a copy when one changes.
func followFilterColor(filters []computed.Filter, c color.Color) []computed.Filter {
	var out []computed.Filter
	for i, f := range filters {
		if f.Kind == computed.DropShadow && f.Shadow.CurrentColor && f.Shadow.Color != c {
			if out == nil {
				out = slices.Clone(filters)
			}
			out[i].Shadow.Color = c
		}
	}
	if out == nil {
		return filters
	}
	return out
}

// scrollbarGutter is scrollbar-gutter: stable, and both-edges beside it.
func scrollbarGutter() prop {
	return prop{
		set: func(x *ctx, v []Component) {
			x.c.GutterStable = !isWord(v[0], "auto")
			x.c.GutterBothEdges = len(v) == 2
		},
		inherit: func(dst, src *computed.Computed) {
			dst.GutterStable, dst.GutterBothEdges = src.GutterStable, src.GutterBothEdges
		},
		anim: anim{kind: discrete},
	}
}

// scrollbarColor is scrollbar-color: the thumb's colour and the track's,
// or none set for auto. It changes at once, as Chrome's discrete one.
func scrollbarColor() prop {
	return prop{
		set: func(x *ctx, v []Component) {
			c := x.c
			c.ScrollbarColored = len(v) == 2
			c.ScrollbarThumb, c.ScrollbarTrack = color.Color{}, color.Color{}
			if c.ScrollbarColored {
				c.ScrollbarThumb, c.ScrollbarTrack = x.linear(v[0], c.Color), x.linear(v[1], c.Color)
			}
		},
		inherit: func(dst, src *computed.Computed) {
			dst.ScrollbarColored, dst.ScrollbarThumb, dst.ScrollbarTrack =
				src.ScrollbarColored, src.ScrollbarThumb, src.ScrollbarTrack
		},
		anim: anim{kind: discrete},
	}
}

// autoColor is a colour whose auto and currentColor, marked by f, follow
// the element's own color, each inherited as the keyword; currentColor
// interpolates, auto doesn't.
func autoColor(f computed.CurrentColorFields, get func(*computed.Computed) (*color.Color, *bool)) prop {
	return describedAutoColor(f, get).prop()
}

// autoColorMoving is how a colour that may be auto or currentColor, marked
// by f, moves: interpolated between two colours, not from or to auto.
func autoColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) (*color.Color, *bool)) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = lerpColor(*ca, *cb, t), false
			dst.CurrentColor &^= f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			currentA := a.CurrentColor&f != 0
			currentB := b.CurrentColor&f != 0
			if *aa != *ab || currentA != currentB {
				return false
			}
			return *aa || currentA || *ca == *cb
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = addColor(*ca, *cb), false
			dst.CurrentColor &^= f
			return true
		},
	}
}

// filled is border-image-slice's p that also reads its fill word, which
// flips with the slices.
func filled(get func(*computed.Computed) *computed.Image, p prop) prop {
	set, inherit := p.set, p.inherit
	p.set = func(x *ctx, v []Component) {
		set(x, v)
		get(x.c).Fill = slices.ContainsFunc(v, func(c Component) bool { return isWord(c, "fill") })
	}
	p.inherit = func(dst, src *computed.Computed) {
		inherit(dst, src)
		get(dst).Fill = get(src).Fill
	}
	p.anim.lerp = withFill(get, p.anim.lerp)
	if p.anim.add != nil {
		add := p.anim.add
		p.anim.add = func(dst, a, b *computed.Computed, accumulate bool) bool {
			keep := func(dst, a, b *computed.Computed, _ float32) bool { return add(dst, a, b, accumulate) }
			return withFill(get, keep)(dst, a, b, 0)
		}
	}
	return p
}

// withFill is lerp for a slice that is fill or not: two of one fill
// move, keeping it, and two that differ flip whole.
func withFill(
	get func(*computed.Computed) *computed.Image,
	lerp func(dst, a, b *computed.Computed, t float32) bool,
) func(dst, a, b *computed.Computed, t float32) bool {
	return func(dst, a, b *computed.Computed, t float32) bool {
		fill := get(a).Fill
		if fill != get(b).Fill || !lerp(dst, a, b, t) {
			return false
		}
		get(dst).Fill = fill
		return true
	}
}

// imageSlicesOf is a border image's slice, side by side; 100% alone is
// the whole picture, none cut.
func imageSlicesOf(_ *ctx, v []Component) computed.Sides[computed.ImageSlice] {
	var n []computed.ImageSlice
	for _, c := range v {
		if isWord(c, "fill") {
			continue
		}
		slice := computed.ImageSlice{V: float32(c.Num), Pct: c.Kind == Percentage}
		n = append(n, slice)
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(n)-1]
	return computed.Sides[computed.ImageSlice]{Top: n[pick[0]], Right: n[pick[1]], Bottom: n[pick[2]], Left: n[pick[3]]}
}

// imageWidthOf is one side of a border image's width written as a
// length or a math function: a length, a percentage, or both together.
func (x *ctx) imageWidthOf(c Component) computed.ImageWidth {
	l := x.length(c)
	switch {
	case l.IsPercent && l.Px != 0:
		return computed.ImageWidth{Kind: computed.WidthMixed, V: l.Px, Pct: l.Percent}
	case l.IsPercent:
		return computed.ImageWidth{Kind: computed.WidthPercent, V: l.Percent}
	}
	return computed.ImageWidth{Kind: computed.WidthLength, V: l.Px}
}

// imageWidthsOf is a border image's width or outset, side by side.
func (x *ctx) imageWidthsOf(v []Component) computed.Sides[computed.ImageWidth] {
	var w []computed.ImageWidth
	for _, c := range v {
		switch {
		case isWord(c, "auto"):
			w = append(w, computed.ImageWidth{Kind: computed.WidthAuto})
		case c.Kind == Number:
			w = append(w, computed.ImageWidth{Kind: computed.WidthTimes, V: float32(c.Num)})
		case c.Kind == Percentage:
			w = append(w, computed.ImageWidth{Kind: computed.WidthPercent, V: float32(c.Num)})
		default:
			w = append(w, x.imageWidthOf(c))
		}
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(w)-1]
	return computed.Sides[computed.ImageWidth]{Top: w[pick[0]], Right: w[pick[1]], Bottom: w[pick[2]], Left: w[pick[3]]}
}

// imageRepeatsOf is a border image's repeat across and down.
func imageRepeatsOf(v []Component) [2]computed.ImageRepeat {
	of := func(c Component) computed.ImageRepeat {
		switch {
		case isWord(c, kwRepeat):
			return computed.RepeatTile
		case isWord(c, "round"):
			return computed.RepeatRound
		case isWord(c, "space"):
			return computed.RepeatSpace
		}
		return computed.RepeatStretch
	}
	across := of(v[0])
	down := across
	if len(v) > 1 {
		down = of(v[1])
	}
	return [2]computed.ImageRepeat{across, down}
}

// textFill is -webkit-text-fill-color: a colour, or currentColor, which
// leaves the glyphs to color, as the element's own, inherited or not.
func textFill() prop {
	return prop{
		set: func(x *ctx, v []Component) {
			if x.c.TextFilled = !isWord(v[0], kwCurrentColor); x.c.TextFilled {
				x.c.TextFill = x.linear(v[0], x.c.Color)
			}
		},
		inherit: func(dst, src *computed.Computed) { dst.TextFill, dst.TextFilled = src.TextFill, src.TextFilled },
		anim: anim{kind: interpolated,
			lerp: func(dst, a, b *computed.Computed, t float32) bool {
				dst.TextFill, dst.TextFilled = lerpColor(a.Fill(), b.Fill(), t), true
				return true
			},
			equal: func(a, b *computed.Computed) bool {
				return a.TextFilled == b.TextFilled && (!a.TextFilled || a.TextFill == b.TextFill)
			},
		},
	}
}

func sideOf[T any](s *computed.Sides[T], i int) *T {
	switch i {
	case 0:
		return &s.Top
	case 1:
		return &s.Right
	case 2:
		return &s.Bottom
	}
	return &s.Left
}

// imageSource is an image's url: kept as written when it has a scheme (ember:, data:),
// joined to the sheet's directory otherwise.
func (x *ctx) position(v []Component) computed.BackgroundPosition {
	p, _ := parsePosition(v)
	return computed.BackgroundPosition{X: x.length(p.x), Y: x.length(p.y), FromRight: p.right, FromBottom: p.bot}
}

func imageSource(x *ctx, v []Component) string {
	if x != nil && isCrossFade(v[0]) {
		return FadeSource(x.fades(v[0]))
	}
	if x != nil && isImageFunction(v[0]) {
		return x.imageFunctionSource(v[0])
	}
	src := ""
	if v[0].Kind == URL {
		src = v[0].Text
	} else if a := items(v[0].Args); v[0].Kind == Function && len(a) > 0 {
		src = a[0].Text
	}
	if x == nil {
		return src
	}
	return x.base.Resolve(src)
}

// imageSourceField is border-image-source or mask-border-source: the
// source of the image get reads, and its text, flipping halfway.
func imageSourceField(get func(*computed.Computed) *computed.Image) prop {
	return prop{
		set: func(x *ctx, v []Component) {
			img := get(x.c)
			img.Source = imageSource(x, v)
			img.Text = x.imageText(v)
		},
		inherit: func(dst, src *computed.Computed) {
			from := get(src)
			to := get(dst)
			to.Source = from.Source
			to.Text = from.Text
		},
		anim: anim{kind: discrete},
	}
}

func (x *ctx) backgroundSize(v []Component) computed.BackgroundSize {
	v = items(v)
	switch {
	case isWord(v[0], "cover"):
		return computed.BackgroundSize{Scale: computed.ScaleCover}
	case isWord(v[0], "contain"):
		return computed.BackgroundSize{Scale: computed.ScaleContain}
	}
	size := computed.BackgroundSize{Width: x.length(v[0])}
	if len(v) > 1 {
		size.Height = x.length(v[1])
	}
	return size
}

// layered is a background longhand: the list of its layers' values, each
// read by each from its part of the value.
func layered[T any](get func(*computed.Computed) *[]T, each func(x *ctx, v []Component) T, how interp[[]T]) prop {
	return field(get, func(x *ctx, v []Component) []T {
		parts := splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
		out := make([]T, len(parts))
		for i, part := range parts {
			out[i] = each(x, part)
		}
		return out
	}, how)
}

func wordOf[T any](m map[string]T) func(*ctx, []Component) T {
	return func(_ *ctx, v []Component) T { return m[strings.ToLower(v[0].Text)] }
}

// maskBoxes are the boxes mask-origin and mask-clip name; the border box
// is both one's initial.
//
//nolint:gochecknoglobals // lookup table
var maskBoxes = map[string]computed.BackgroundBox{
	"border-box": computed.InitialBox, "padding-box": computed.UnderPadding, "content-box": computed.UnderContent,
	"fill-box": computed.FillBox, "stroke-box": computed.StrokeBox, "view-box": computed.ViewBox,
	"no-clip": computed.NoClip,
}

//nolint:gochecknoglobals // lookup table
var tilings = map[string]computed.Tiling{
	kwRepeat: computed.TileRepeat, "no-repeat": computed.TileNoRepeat, "space": computed.TileSpace,
	kwRound: computed.TileRound,
}

// tiling is a layer of background-repeat, or mask-repeat: how the
// picture fills each axis.
func tiling(_ *ctx, v []Component) computed.BackgroundRepeat {
	if len(v) == 2 {
		return computed.BackgroundRepeat{X: tilings[strings.ToLower(v[0].Text)], Y: tilings[strings.ToLower(v[1].Text)]}
	}
	switch strings.ToLower(v[0].Text) {
	case "repeat-x":
		return computed.BackgroundRepeat{X: computed.TileRepeat, Y: computed.TileNoRepeat}
	case "repeat-y":
		return computed.BackgroundRepeat{X: computed.TileNoRepeat, Y: computed.TileRepeat}
	}
	t := tilings[strings.ToLower(v[0].Text)]
	return computed.BackgroundRepeat{X: t, Y: t}
}

func gridLine(x *ctx, v []Component) computed.GridLine {
	var g computed.GridLine
	span, n := false, 0
	for _, c := range v {
		switch {
		case isWord(c, "auto"):
		case isWord(c, "span"):
			span = true
		case c.Kind == Ident:
			g.Name = c.Text
		default:
			n = x.whole(c)
		}
	}
	if span {
		g.Span = max(n, 1)
	} else {
		g.Line = n
	}
	return g
}

// fontKeywords are font-size's keywords, Font.Keyword counting from 1,
// and their sizes: a browser's for text in its default monospace font
// (decision 0259) and for the rest.
//
//nolint:gochecknoglobals,goconst // lookup tables
var (
	fontKeywords   = []string{"xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large"}
	fontSizes      = [...]float32{9, 10, 13, 16, 18, 24, 32, 48}
	monospaceSizes = [...]float32{9, 10, 12, 13, 16, 20, 26, 39}
)

// fontRelative reports whether a length in unit measures the parent's font.
func fontRelative(unit string) bool {
	switch u, ok := relativeUnits[unit]; {
	case unit == "em":
		return true
	case !ok:
		return false
	default:
		return u == unitEx || u == unitCh || u == unitCap || u == unitIc || u == unitLh
	}
}

func (x *ctx) fontSize(v []Component) float32 {
	c := v[0]
	f, p := &x.c.Font, x.parent.Font
	if x.root {
		p = x.env.initialStyle().Font
	}
	f.Keyword = 0
	if c.Kind == Ident {
		switch w := strings.ToLower(c.Text); w {
		case "smaller":
			return x.parent.Font.Size / 1.2
		case "larger":
			return x.parent.Font.Size * 1.2
		default:
			f.Absolute = false
			i := slices.Index(fontKeywords, w)
			f.Keyword = int8(i + 1) //nolint:gosec // one of eight
			return x.keywordSize(f.Keyword, x.monospace(f))
		}
	}
	f.Absolute = p.Absolute || c.Kind == Dimension && !fontRelative(strings.ToLower(c.Unit))
	l := x.length(c)
	return l.Px + l.Percent*x.parent.Font.Size/100
}

// keywordSize is the size of font-size's keyword k, in the default
// monospace font's table where mono is set.
func (x *ctx) keywordSize(k int8, mono bool) float32 {
	if mono {
		return monospaceSizes[k-1]
	}
	return fontSizes[k-1]
}

// monospace reports whether f is drawn in a browser's default monospace
// font: its family is monospace alone, under a browser's sheets.
func (x *ctx) monospace(f *computed.Font) bool {
	return x.env.browser && len(f.Family) == 1 && strings.EqualFold(f.Family[0], "monospace")
}

// monospaced scales the font's size where it goes into or out of a
// browser's default monospace font, from 16px to 13px and back, as
// Chrome's FontBuilder does, but where it is absolute: a keyword's is
// that of its table.
func (x *ctx) monospaced() {
	parent := x.parent.Font
	if x.root {
		parent = x.env.initialStyle().Font
	}
	mono := x.monospace(&x.c.Font)
	if x.c.Font.Absolute || mono == x.monospace(&parent) {
		return
	}
	x.c.OwnText()
	f := &x.c.Font
	switch {
	case f.Keyword > 0:
		f.Size = x.keywordSize(f.Keyword, mono)
	case mono:
		f.Size *= monospaceSizes[3] / fontSizes[3]
	default:
		f.Size *= fontSizes[3] / monospaceSizes[3]
	}
}

func (x *ctx) fontWeight(v []Component) float32 {
	p := x.parent.Font.Weight
	switch {
	case isWord(v[0], "normal"):
		return 400
	case isWord(v[0], "bold"):
		return 700
	case isWord(v[0], "bolder"):
		switch {
		case p < 350:
			return 400
		case p < 550:
			return 700
		case p < 900:
			return 900
		}
		return p
	case isWord(v[0], "lighter"):
		switch {
		case p < 100:
			return p
		case p < 550:
			return 100
		case p < 750:
			return 400
		}
		return 700
	}
	if v[0].Kind == Function {
		return clampf(x.num(v[0]), 1, 1000)
	}
	return float32(math.Round(v[0].Num))
}

func (x *ctx) track(c Component) computed.Track {
	if c.Kind == Function && strings.EqualFold(c.Text, "minmax") {
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		return computed.Track{Min: x.length(args[0][0]), Max: x.length(args[1][0])}
	}
	l := x.length(c)
	return computed.Track{Min: l, Max: l}
}

// templateTracks is grid-template-columns or -rows, whether subgrid
// beside its tracks: two track lists interpolate and add up as
// trackLists, a subgrid flips.
func templateTracks(get func(*computed.Computed) (*[]computed.TrackRepeat, *bool)) prop {
	return prop{
		set: func(x *ctx, v []Component) {
			tracks, sub := get(x.c)
			*sub = isWord(v[0], kwSubgrid)
			if *sub {
				*tracks = subgridNames(v[1:])
				return
			}
			*tracks = x.tracks(v)
		},
		inherit: func(dst, src *computed.Computed) {
			dt, ds := get(dst)
			st, ss := get(src)
			*dt, *ds = *st, *ss
		},
		anim: anim{kind: interpolated,
			lerp: func(dst, a, b *computed.Computed, t float32) bool {
				at, as := get(a)
				bt, bs := get(b)
				if *as || *bs {
					return false
				}
				v, ok := trackLists.lerp(*at, *bt, t)
				if ok {
					dt, ds := get(dst)
					*dt, *ds = v, false
				}
				return ok
			},
			equal: func(a, b *computed.Computed) bool {
				at, as := get(a)
				bt, bs := get(b)
				return *as == *bs && trackLists.equal(*at, *bt)
			},
			add: func(dst, a, b *computed.Computed, accumulate bool) bool {
				at, as := get(a)
				bt, bs := get(b)
				if *as || *bs {
					return false
				}
				v, ok := trackLists.add(*at, *bt, accumulate)
				if ok {
					dt, ds := get(dst)
					*dt, *ds = v, false
				}
				return ok
			},
		},
	}
}

// subgridNames are a subgrid's names of its lines, an entry a bracket or a
// repeat() of them.
func subgridNames(v []Component) []computed.TrackRepeat {
	var out []computed.TrackRepeat
	for _, c := range v {
		if c.Kind == LBracket {
			out = append(out, computed.TrackRepeat{Count: 1, Names: [][]string{lineNames(c)}})
			continue
		}
		args := items(c.Args)
		r := computed.TrackRepeat{Count: int(args[0].Num)}
		if isWord(args[0], "auto-fill") {
			r.Count = computed.AutoFill
		}
		for _, n := range args[2:] {
			r.Names = append(r.Names, lineNames(n))
		}
		out = append(out, r)
	}
	return out
}

func (x *ctx) tracks(v []Component) []computed.TrackRepeat {
	if isWord(v[0], kwNone) {
		return nil
	}
	var out []computed.TrackRepeat
	var before []string
	for _, c := range v {
		switch {
		case c.Kind == LBracket:
			before = lineNames(c)
			continue
		case c.Kind != Function || !strings.EqualFold(c.Text, kwRepeat):
			out = append(out, computed.TrackRepeat{Count: 1, Tracks: []computed.Track{x.track(c)}, Before: before})
			before = nil
			continue
		}
		args := items(c.Args)
		r := computed.TrackRepeat{Count: int(args[0].Num), Repeated: true, Before: before}
		before = nil
		switch {
		case isWord(args[0], "auto-fill"):
			r.Count = computed.AutoFill
		case isWord(args[0], "auto-fit"):
			r.Count = computed.AutoFit
		}
		var names []string
		named := false
		for _, t := range args[2:] {
			if t.Kind == LBracket {
				names, named = lineNames(t), true
				continue
			}
			r.Names = append(r.Names, names)
			r.Tracks = append(r.Tracks, x.track(t))
			names = nil
		}
		if r.Names = append(r.Names, names); !named {
			r.Names = nil
		}
		out = append(out, r)
	}
	out[len(out)-1].After = before
	return out
}

// lineNames are the names in a bracket, nil for none.
func lineNames(c Component) []string {
	var out []string
	for _, n := range items(c.Args) {
		out = append(out, n.Text)
	}
	return out
}

func (x *ctx) autoTracks(v []Component) []computed.Track {
	out := make([]computed.Track, len(v))
	for i, c := range v {
		out[i] = x.track(c)
	}
	return out
}

func (x *ctx) shadows(v []Component) []computed.Shadow {
	if isWord(v[0], kwNone) {
		return nil
	}
	var out []computed.Shadow
	for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
		s := computed.Shadow{Color: x.c.Color, CurrentColor: true}
		var ls []float32
		for _, c := range part {
			switch {
			case isWord(c, kwInset):
				s.Inset = true
			case length(c) == nil:
				ls = append(ls, x.px(c))
			default:
				s.Color = x.color(c)
				s.CurrentColor = isWord(c, kwCurrentColor)
			}
		}
		ls = append(ls, 0, 0)
		s.X, s.Y, s.Blur, s.Spread = ls[0], ls[1], ls[2], ls[3]
		out = append(out, s)
	}
	return out
}

//nolint:gochecknoglobals // lookup table
var blendModes = map[string]computed.BlendMode{
	"normal": computed.BlendNormal, "multiply": computed.BlendMultiply, "screen": computed.BlendScreen,
	"overlay": computed.BlendOverlay, "darken": computed.BlendDarken, "lighten": computed.BlendLighten,
	"color-dodge": computed.BlendColorDodge, "color-burn": computed.BlendColorBurn, "hard-light": computed.BlendHardLight,
	"soft-light": computed.BlendSoftLight, "difference": computed.BlendDifference, "exclusion": computed.BlendExclusion,
	"hue": computed.BlendHue, "saturation": computed.BlendSaturation, "color": computed.BlendColor,
	"luminosity": computed.BlendLuminosity, "plus-lighter": computed.BlendPlusLighter,
}

//nolint:gochecknoglobals // lookup table
var filterKinds = map[string]computed.FilterKind{
	"blur": computed.Blur, "brightness": computed.Brightness, "contrast": computed.Contrast,
	"grayscale":  computed.Grayscale,
	"hue-rotate": computed.HueRotate, "invert": computed.Invert, propOpacity: computed.OpacityFilter,
	"saturate": computed.Saturate,
	"sepia":    computed.Sepia, "drop-shadow": computed.DropShadow,
}

// filters are filter's functions; grayscale, invert, opacity and sepia
// past 100% are 100%, as Chrome computes them.
func (x *ctx) filters(v []Component) []computed.Filter {
	if isWord(v[0], kwNone) {
		return nil
	}
	out := make([]computed.Filter, 0, len(v))
	for _, c := range v {
		if ref, ok := filterURL(c); ok {
			out = append(out, computed.Filter{Kind: computed.FilterURL, Ref: strings.TrimPrefix(ref, "#")})
			continue
		}
		f := computed.Filter{Kind: filterKinds[strings.ToLower(c.Text)], Amount: 1}
		args := items(c.Args)
		switch f.Kind {
		case computed.Blur, computed.HueRotate:
			f.Amount = 0
			if len(args) > 0 && f.Kind == computed.Blur {
				f.Amount = x.px(args[0])
			} else if len(args) > 0 {
				f.Amount = float32(x.angle(args[0]))
			}
		case computed.DropShadow:
			f.Amount = 0
			f.Shadow = computed.Shadow{Color: x.c.Color, CurrentColor: true}
			var ls []float32
			for _, a := range args {
				if length(a) == nil {
					ls = append(ls, x.px(a))
				} else {
					f.Shadow.Color, f.Shadow.CurrentColor = x.color(a), isWord(a, kwCurrentColor)
				}
			}
			ls = append(ls, 0)
			f.Shadow.X, f.Shadow.Y, f.Shadow.Blur = ls[0], ls[1], ls[2]
		case computed.Grayscale, computed.Invert, computed.OpacityFilter, computed.Sepia:
			if len(args) > 0 {
				f.Amount = min(x.num(args[0]), 1)
			}
		case computed.Brightness, computed.Contrast, computed.Saturate:
			if len(args) > 0 {
				f.Amount = x.num(args[0])
			}
		case computed.FilterURL:
		}
		out = append(out, f)
	}
	return out
}

func (x *ctx) transform(v []Component) []computed.TransformOp {
	if isWord(v[0], kwNone) {
		return nil
	}
	var out []computed.TransformOp
	for _, c := range v {
		args := items(c.Args)
		var a []Component
		for _, arg := range args {
			if arg.Kind != Comma {
				a = append(a, arg)
			}
		}
		out = append(out, x.transformOp(strings.ToLower(c.Text), a))
	}
	return out
}

// transformOp is the transform function name with its arguments a.
func (x *ctx) transformOp(name string, a []Component) computed.TransformOp {
	rad := func(i int) float32 { return float32(x.angle(a[i]) * math.Pi / 180) }
	var op computed.TransformOp
	switch name {
	case fnTranslate, fnTranslateX, fnTranslateY:
		op.Kind = computed.Translate
		op.X, op.Y = computed.Px(0), computed.Px(0)
		if name == fnTranslateY {
			op.Y = x.length(a[0])
		} else {
			op.X = x.length(a[0])
			if len(a) > 1 {
				op.Y = x.length(a[1])
			}
		}
	case fnScale, fnScaleX, fnScaleY:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		switch name {
		case fnScaleX:
			op.A[0] = x.num(a[0])
		case fnScaleY:
			op.A[1] = x.num(a[0])
		default:
			op.A[0], op.A[1] = x.num(a[0]), x.num(a[0])
			if len(a) > 1 {
				op.A[1] = x.num(a[1])
			}
		}
	case fnRotate:
		op.Kind = computed.Rotate
		op.A[0] = rad(0)
	case fnSkew, fnSkewX, fnSkewY:
		op.Kind = computed.Skew
		switch name {
		case fnSkewY:
			op.A[1] = rad(0)
		default:
			op.A[0] = rad(0)
			if len(a) > 1 {
				op.A[1] = rad(1)
			}
		}
	case fnMatrix:
		op.Kind = computed.Matrix
		for i := range 6 {
			op.A[i] = float32(a[i].Num)
		}
	default:
		return x.transformOp3D(name, a)
	}
	return op
}

func (x *ctx) translate(v []Component) computed.Translation {
	if isWord(v[0], kwNone) {
		return computed.Translation{}
	}
	t := computed.Translation{X: x.length(v[0]), Y: computed.Px(0), Set: true}
	if len(v) > 1 {
		t.Y = x.length(v[1])
	}
	if len(v) > 2 {
		t.Z = x.px(v[2])
	}
	return t
}

func (x *ctx) rotate(v []Component) computed.Rotation {
	if isWord(v[0], kwNone) {
		return computed.Rotation{}
	}
	deg, axis, _ := rotation(v)
	return computed.Rotation{Deg: float32(x.angle(deg)), Axis: axis, Set: true}
}

func (x *ctx) scale(v []Component) computed.Scaling {
	if isWord(v[0], kwNone) {
		return computed.Scaling{}
	}
	s := computed.Scaling{X: x.num(v[0]), Z: 1, Set: true}
	s.Y = s.X
	if len(v) > 1 {
		s.Y = x.num(v[1])
	}
	if len(v) > 2 {
		s.Z = x.num(v[2])
	}
	return s
}

func (x *ctx) origin(v []Component) computed.Size[computed.Length] {
	pos := map[string]float32{kwLeft: 0, kwTop: 0, kwCenter: 50, kwRight: 100, kwBottom: 100}
	at := func(c Component) computed.Length {
		if c.Kind == Ident {
			l := computed.Percent(pos[strings.ToLower(c.Text)])
			l.IsPercent = true
			return l
		}
		return x.length(c)
	}
	half := computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}
	o := computed.Size[computed.Length]{Width: half, Height: half}
	if len(v) == 1 {
		if isWord(v[0], kwTop, kwBottom) {
			o.Height = at(v[0])
		} else {
			o.Width = at(v[0])
		}
		return o
	}
	x0, y0 := v[0], v[1]
	if isWord(x0, kwTop, kwBottom) || isWord(y0, kwLeft, kwRight) {
		x0, y0 = y0, x0
	}
	o.Width, o.Height = at(x0), at(y0)
	return o
}

// movedStates are the states of n that changed since css last styled it.
func movedStates(n *dom.Node) dom.State {
	data := dom.Data(n)
	if data.Dirty&dom.DirtyState == 0 {
		return 0
	}
	return n.State() ^ data.StyledState
}

// reaches adds to r.reach the subjects of the selectors that read one of
// the states moved on n, before a sibling combinator (beside) or above
// their subject, where n has what the compounds reading it name and no
// @media rule has the selector's rule off.
func (r *restyler) reaches(n *dom.Node, moved dom.State, beside bool) {
	for si, s := range r.sheets {
		var off []bool
		if r.m.off != nil {
			off = r.m.off[si]
		}
		x := s.indexed()
		for i := range x.reads {
			rd := &x.reads[i]
			if rd.states&moved != 0 && rd.beside == beside && (off == nil || !off[rd.rule]) && rd.names(n) {
				r.reach = append(r.reach, rd.subject)
			}
		}
	}
}

// anchor flags, before the tree under n is styled, the elements whose
// :has() a change may turn: round an element whose class, id, attribute
// or state some :has() reads changed, and round one whose children
// changed (flagAround). An element never styled is left with what is
// under it: it is styled whole, and its parent's children changed.
func (r *restyler) anchor(n *dom.Node) {
	data := dom.Data(n)
	if data.Style == nil {
		return
	}
	tree := data.Dirty&dom.DirtyTree != 0
	turn := turning{moved: movedStates(n)}
	if tree {
		turn.changed = data.Changed
	}
	if tree && slices.Contains(data.Changed, dom.Children) {
		r.flagAround(n, turning{kids: true})
	}
	if turn.moved&r.hasStates != 0 || slices.ContainsFunc(turn.changed, r.readInHas) {
		r.flagAround(n, turn)
	}
	if turn.moved&r.hasAwayStates != 0 || slices.ContainsFunc(turn.changed, r.readAwayInHas) {
		r.flagUnder(n, turn)
	}
	if data.Dirty&dom.DirtyDescendant == 0 {
		return
	}
	for _, c := range n.Children() {
		if !c.IsText() {
			r.anchor(c)
		}
	}
}

// flagAround flags for their :has() the ancestors of e, and when some
// :has() reads after its element, the elements before e and before each
// ancestor, for what changed on e (turn); when e's children changed, e
// itself too, and its children.
func (r *restyler) flagAround(e *dom.Node, turn turning) {
	if turn.kids {
		r.flag(e, false, turn)
		if r.hasBeside {
			for _, c := range e.Children() {
				if !c.IsText() {
					r.flag(c, true, turn)
				}
			}
		}
	}
	for x := e; x != nil; x = x.Parent() {
		if x != e {
			r.flag(x, false, turn)
		}
		if r.hasBeside {
			for _, b := range selectors.ElementsBefore(x) {
				if !b.IsText() {
					r.flag(b, true, turn)
				}
			}
		}
	}
}

// flag has a restyled for its :has() when a has what one reading below
// it (beside unset), or after it, is on, that what changed (turn) can
// turn, in a rule no @media rule has off.
func (r *restyler) flag(a *dom.Node, beside bool, turn turning) {
	for si, s := range r.sheets {
		var off []bool
		if r.m.off != nil {
			off = r.m.off[si]
		}
		x := s.indexed()
		for i := range x.has {
			h := &x.has[i]
			if h.beside == beside && (off == nil || !off[h.rule]) && h.turnedBy(turn) && h.names(a) {
				dom.Invalidate(a, ":has")
				return
			}
		}
	}
}

// flagUnder flags for their :has() the elements under e's parent, the
// elements after e and theirs included, where an :is() in a :has() reads
// what changed on e (turn) above or before them.
func (r *restyler) flagUnder(e *dom.Node, turn turning) {
	top := e
	if p := e.Parent(); p != nil {
		top = p
	}
	top.Walk(func(a *dom.Node) bool {
		if a.IsText() || dom.Data(a).Style == nil {
			return false
		}
		r.flag(a, false, turn)
		if r.hasBeside {
			r.flag(a, true, turn)
		}
		return true
	})
}

// readAwayInHas reports whether an :is() in some :has() reads the class,
// id or attribute a dom.Pipeline.Changed key names away from its subject.
func (r *restyler) readAwayInHas(key string) bool {
	return slices.ContainsFunc(r.sheets, func(s *Sheet) bool { return s.indexed().hasAway[key] })
}

// readInHas reports whether some :has() reads the class, id or attribute
// a dom.Pipeline.Changed key names.
func (r *restyler) readInHas(key string) bool {
	return slices.ContainsFunc(r.sheets, func(s *Sheet) bool { return s.indexed().hasKeys[key] })
}

// reached reports whether n may be the subject of a selector in r.reach.
func (r *restyler) reached(n *dom.Node) bool {
	return slices.ContainsFunc(r.reach, func(c *selectors.Compound) bool { return selectors.Names(c, n) })
}

// movesSiblings reports whether a class, an id or an attribute that
// changed on c, not restyled yet, is read before a sibling combinator.
func (r *restyler) movesSiblings(c *dom.Node) bool {
	if c.IsText() {
		return false
	}
	data := dom.Data(c)
	if data.Dirty&dom.DirtyTree == 0 {
		return false
	}
	for _, k := range data.Changed {
		for _, sh := range r.sheets {
			if sh.indexed().beside[k] {
				return true
			}
		}
	}
	return false
}

// names has the descendants of the element visited that the selectors
// reading one of changed above their subjects can match restyled
// (namedBy).
func (r *restyler) names(changed []string) {
	for _, k := range changed {
		for _, sh := range r.sheets {
			if s := sh.indexed().subjects[k]; s != nil {
				r.named = append(r.named, s)
			}
		}
	}
}

// namedBy reports whether n can be the subject of a selector reading what
// changed on an element above it.
func (r *restyler) namedBy(n *dom.Node) bool {
	return slices.ContainsFunc(r.named, func(s *subjects) bool { return s.holds(n) })
}

// deepFrom is the first of n's children whose subtree is restyled for a
// child added or removed, moved when one was and its subtree is not
// restyled whole anyway; -1 for none.
func (r *restyler) deepFrom(n *dom.Node, data *dom.Pipeline, moved bool) int {
	if !moved || !r.siblings && r.places == 0 {
		return -1
	}
	return r.movedFrom(n, data.FirstMoved)
}

// movesAll reports whether a child of n added or removed can move what
// the selectors read of the place of any of its children: a place counted
// from the last, or being the only one, which only a parent of one or
// two elements left can change.
func (r *restyler) movesAll(n *dom.Node) bool {
	if r.places&selectors.PlaceBefore != 0 {
		return true
	}
	if r.places&selectors.PlaceOnly == 0 {
		return false
	}
	elements := 0
	for _, c := range n.Children() {
		if !c.IsText() {
			elements++
		}
	}
	return elements <= 2
}

// movedFrom is the first of n's children whose subtree a child added or
// removed from place first restyles: that one and those after it, which
// a sibling combinator reaches and whose place from the first moved; and
// the element before them too when a selector reads whether a child is
// the last.
func (r *restyler) movedFrom(n *dom.Node, first int) int {
	if r.places&selectors.PlaceLast == 0 {
		return first
	}
	kids := n.Children()
	for i := min(first, len(kids)) - 1; i >= 0; i-- {
		if kids[i].IsText() {
			continue
		}
		if slices.ContainsFunc(r.lastOn, func(s *subjects) bool { return s.holds(kids[i]) }) {
			return i
		}
		return first
	}
	return first
}

// readAbove reports whether some sheet reads one of changed above an
// element in a way that restyles everything under it (index.above), or
// it is an attribute an element's descendants are hinted by.
func (r *restyler) readAbove(changed []string) bool {
	for _, k := range changed {
		for _, sh := range r.sheets {
			if sh.indexed().above[k] {
				return true
			}
		}
		if hintedBelow[k] {
			return true
		}
	}
	return false
}

// closedSlot reports whether n is held by a closed details other than as
// its first summary: Chrome shows none of that, whatever its display.
func closedSlot(n *dom.Node) bool {
	p := n.Parent()
	if p == nil || p.Behaviour() != dom.Disclosure {
		return false
	}
	if _, open := p.Attr("open"); open || p.State().Has(dom.Open) {
		return false
	}

	return dom.FirstDiscloser(p) != n
}
