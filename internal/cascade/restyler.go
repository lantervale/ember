package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// Compute restyles the elements under root that changed since the last
// call: those flagged DirtyStyle, the subtrees under DirtyTree, and the
// descendants of any element whose style changed. Each gets
// dom.Data(n).Style, a text node its parent's, and loses both flags; an
// element whose style changed is flagged DirtyLayout. sheets are the
// author's, after look, those at the default's rank. The warnings are the style attributes'. Their
// @media rules are answered for a viewport of no size: a Document's are
// answered for its own, through Transitions.
func Compute(root *dom.Node, look, sheets []*rules.Sheet) []rules.Warning {
	all := slices.Concat(look, sheets)
	variables := &learnedVariables{}
	variables.learnSheets(all)
	env := &measures{
		props:     RegistrarPlug.Registry(all, nil, variables.list, holdsFor(conditions.Media{})),
		variables: variables,
	}
	m := &matcher{defaults: len(look), off: mediaOff(all, conditions.Media{}), ranks: LayerRanks(all), env: env}
	pm := &matcher{defaults: len(look), off: m.off, ranks: m.ranks, env: env}
	r := restyler{sheets: all, hintings: hintingsOf(all), m: m, pm: pm, computed: new(int), env: env}
	r.back = new(bool)
	r.inPage = func(n *dom.Node) bool { return isInPage(root, n) }
	r.run(root, false)
	return r.warns
}

type restyler struct {
	sheets []*rules.Sheet
	// drawing counts the svgs around the element visited, and shape is what the rules say of that
	// element that its picture reads (shapes.go).
	drawing int
	shape   computed.ShapeSet
	// drew, when set, is told of every svg that is styled again, that holds what changed or something a
	// change above may reach, and that no other holds.
	drew func(n *dom.Node)
	// hintings are what attributes say by the hints of sheets.
	hintings []*hinting
	// env is what lengths are measured against besides font sizes.
	env *measures
	// m matches and cascades elements, pm their pseudo-elements.
	m, pm *matcher
	// selecting is the list selectionRules gives.
	selecting []*rules.Declaration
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
	// counted is set when some selector counts an element's siblings by what they are
	// (index.counted): a change of that on one is looked for before its parent's children
	// are visited (recounted).
	counted bool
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
	// looked are the elements already looked at for a :has() that a child
	// added or removed turned (flag), while the pass flags them, and
	// resheeted is set when the sheets are not those of the pass before.
	looked                   map[lookedAt]bool
	resheeted                bool
	hasStates, hasAwayStates dom.State
	// styleText is set when some selector reads [style] on another element than its
	// subject: only then is a style set on an element more than its own (noteStyleText).
	styleText bool
	// computed counts the elements whose style was worked out, and
	// recustomed those that took their old one with other custom
	// properties (customspass.go).
	computed, retaken *int
	// recustom, while an element's children are visited, is the change
	// of custom properties alone it passed them, nil for none or more;
	// reclones are the styles taken for it this run, by the old style
	// they stand for, so that the elements alike stay alike; and
	// stylesQueried is set when a container rule reads style, which the
	// pass must not skip.
	recustom      *customsChange
	reclones      map[recloneKey]*computed.Computed
	movedPairs    map[movedKey]movedEntry
	stylesQueried bool
	// partReads are the custom properties the parts of the element being
	// worked out read (part), the element's own once it is done.
	partReads []string
	// restyles counts why the elements were visited (Transitions.Restyles).
	restyles Restyles
	// shows is set once something visited may be drawn otherwise than before (pointedAt).
	shows bool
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
	warns []rules.Warning
	// changed, when set, is told of every element whose style changed
	// from an earlier one, and sets its Shown.
	changed func(n *dom.Node, old, next *computed.Computed)
	// again, when set, is told of every element worked out, its style
	// changed or not.
	again func(n *dom.Node)
	// hid is told of an element that loses its style, under one that hides what it holds.
	hid func(n *dom.Node)
	// inPage reports whether a node is in the tree under the root, or in another page.
	inPage func(n *dom.Node) bool
	// back is set while an element put in again is styled, and what it holds: nothing on them
	// moves from what they showed before. starts is set where a sheet has a @starting-style.
	back   *bool
	starts bool
	// redrawn is told of an element that keeps its style and shows another state of its own.
	redrawn func(n *dom.Node)
	// over, when set, is what an element's animations set on its style;
	// keyframe, when set, are a keyframe's declarations to compute over
	// the cascade, under its !important declarations.
	over     func(n *dom.Node) []override
	keyframe []*rules.Declaration
	// visited counts the nodes looked at, restyled or not.
	visited int
	// customs, when set, are the custom properties of the element worked
	// out, in place of those its rules declare.
	customs *computed.Customs
	// tint is the colour a probed element shows in place of its own, nil for that.
	tint *tint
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
	// exactNames is of the page of an XML document (Transitions.ExactNames).
	exactNames bool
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
	// numberings counts the times the page was numbered (count), nil for nobody asking.
	numberings *int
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
		r.styles = authorStyles(r.sheets, conditions.Media{})
	}
	return r.styles
}

// readSheets gathers from the indexes of the sheets what the pass reads of every
// element: which pseudo-elements and states some selector reads, and the subjects of
// the selectors reading their place among siblings. Only a sheet with a last-child read
// above its subject joins lastOn, so the list stays nil for most pages.
func (r *restyler) readSheets() {
	for _, s := range r.sheets {
		x := indexed(s)
		r.before = r.before || x.pseudos["before"] != nil
		r.after = r.after || x.pseudos["after"] != nil
		r.marker = r.marker || x.pseudos["marker"] != nil
		r.firstLine = r.firstLine || x.pseudos["first-line"] != nil
		r.firstLetter = r.firstLetter || x.pseudos["first-letter"] != nil
		r.siblings = r.siblings || x.siblings
		r.counted = r.counted || len(x.counted) > 0
		r.places |= x.places
		if x.lastOn.some() {
			r.lastOn = append(r.lastOn, &x.lastOn)
		}
		r.treeStates |= x.aboveStates
		r.besideStates |= x.besideStates
		r.anchors = r.anchors || len(x.has) > 0
		r.hasBeside = r.hasBeside || slices.ContainsFunc(x.has, func(h hasRead) bool { return h.beside })
		r.hasStates |= x.hasStates
		r.hasAwayStates |= x.hasAwayStates
		r.empty = r.empty || x.empty
		r.styleText = r.styleText || x.styleText
	}
}

// dirtyOf is what n is dirty for, once a style attribute that changed on it is noted. It is
// asked of every element beside a changed one, so it is small enough to be inlined.
func (r *restyler) dirtyOf(n *dom.Node, data *dom.Pipeline) dom.Dirty {
	if data.Dirty&dom.DirtyStyleText == 0 {
		return data.Dirty
	}

	return r.noteStyleText(n)
}

// noteStyleText has a style attribute that changed on n count as any other attribute,
// where some selector reads it, and gives what n is dirty for then.
func (r *restyler) noteStyleText(n *dom.Node) dom.Dirty {
	if r.styleText {
		dom.NoteStyleText(n)
	}

	return dom.Data(n).Dirty
}

func (r *restyler) run(root *dom.Node, stale bool) {
	end := selectors.BeginRestyle()
	defer end()
	defer r.dropAncestors()

	r.readSheets()
	r.recount = r.recount || r.resheeted
	if r.resheeted {
		r.forgetAnswers(root)
		r.resheeted = false
	}
	if r.anchors {
		selectors.KeepAnswers(root)
	}
	if r.env == nil {
		r.env = &measures{}
	}
	r.env.root, r.env.browser, r.env.exactNames = root, r.browser, r.exactNames
	if stale {
		r.env.used, r.env.prefersRead, r.env.titleBarRead, r.env.inactiveRead = 0, false, false, false
		r.env.mediaRead, r.env.safeRead = false, false
		clear(r.env.viewportReaders)
		r.env.viewportUnplaced = false
	} else if r.anchors && dom.Data(root).Style != nil {
		r.flagTurned(root)
	}
	r.walkAncestors(root)
	r.visit(root, nil, 0, stale, stale)
	r.dropAncestors()
	clear(r.reclones)
	clear(r.movedPairs)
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
	for p := dom.ParentOf(root); p != nil; p = dom.ParentOf(p) {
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
// it, that moves the counters: a child that numbers added or removed, one
// of the attributes a list counts from, or another behaviour, as of what
// opens a details.
func countsOn(key string) bool {
	return key == dom.Numbers || key == dom.Behaves || key == "[start" || key == "[reversed" || key == "[value"
}

// visit restyles n where it needs it, and its subtree, and reports
// whether n or a node below needs layout. Only then does n keep
// DirtyDescendant: a change paint alone shows leaves layout clean. force
// restyles n; deep restyles its whole subtree, as a change of an id, a
// class or an attribute some selector reads above its subject asks (one
// no selector reads there restyles n alone), or the root's font does, which
// rem reads past an element with a font of its own. Children added or removed
// restyle the children only. A state that moved restyles, of the elements
// under n, those the selectors reading it on n can match (reach). Where n shows
// nothing of what it holds, nothing under it has a style (unstyleBelow).
func (r *restyler) visit(n *dom.Node, parent *computed.Computed, rem float32, force, deep bool) bool {
	data := dom.Data(n)
	if data.Returned() && !*r.back {
		return r.visitBack(n, parent, rem, force, deep)
	}
	r.visited++
	r.dropGone(data)
	if !dom.DrawnElement(n) {
		return r.visitOther(n, data, parent)
	}

	return r.visitElement(n, data, parent, rem, force, deep)
}

// visitElement visits the element n, of pipeline data, that is drawn, as visit does.
func (r *restyler) visitElement(n *dom.Node, data *dom.Pipeline, parent *computed.Computed, rem float32,
	force, deep bool,
) bool {
	dirty := r.dirtyOf(n, data)
	hid := hidBelow(n, data.Style)
	moved := movedStates(n)
	if dirMoved(n, data) {
		force, deep = true, true
	}
	inherits, recontained := false, false
	var passed *customsChange
	anew, own := data.Style == nil, r.unstyled(n, data, moved)
	r.tellDrawing(n, dirty, own, r.mayReach(force, deep))
	r.shows = r.shows || !pointedAt(data, dirty, moved)
	if force || deep || own {
		r.restyles.count(own, deep, r.recustom != nil)
		old := data.Style
		inherits, passed = r.restyle(n, data, parent, rem, r.byCustomsAlone(force, deep, own))
		deep = r.deepUnder(parent, old, data.Style, deep)
		recontained = containerMoved(old, data.Style)
		data.SetStyledDir(selectors.AutoDirection(n))
	}
	data.StyledState = dom.StateOf(n)
	data.Dirty &^= dom.DirtyStyle | dom.DirtyTree | dom.DirtyState | dom.DirtyStyleText
	rem = remUnder(parent, data.Style, rem)
	tree := dirty&dom.DirtyTree != 0
	r.recountFor(tree, data.Changed)
	kidsChanged := tree && slices.Contains(data.Changed, dom.Children)
	data.Settle(kidsChanged)
	requeried := r.requeried(n)
	if r.hides(n, data.Style, anew || dirty != 0 || r.mayReach(false, deep)) {
		r.hide(n, data, hid && dirty&(dom.DirtyDescendant|dom.DirtyTree) == 0)

		return data.Dirty&dom.DirtyLayout != 0
	}
	kidsDeep := deep || tree && r.readAbove(data.Changed) || kidsChanged && r.movesAll(n) || requeried || recontained
	deepFrom := r.deepFrom(n, data, kidsChanged && !kidsDeep)
	slotted := reopened(n, moved, tree, data.Changed)
	turned := stylesAnew(n, hid, dirty, force)
	kidsForce := inherits || kidsDeep || kidsChanged || slotted || turned
	named := len(r.named)
	if tree && !kidsDeep {
		r.names(data.Changed)
	}
	changed := data.Changed
	data.Changed = data.Changed[:0]
	reach := len(r.reach)
	if moved&r.treeStates != 0 {
		r.reaches(n, moved, false)
	}
	if !kidsForce && dirty&dom.DirtyDescendant == 0 && !r.mayReach(force, false) {
		return data.Dirty&dom.DirtyLayout != 0
	}
	below := r.passingDown(passed, kidsDeep, kidsChanged, slotted || turned, func() bool {
		defer r.entering(n)()

		return r.children(n, data.Style, rem, changed, kidsForce, kidsDeep, deepFrom)
	})
	r.reach = r.reach[:reach]
	r.named = r.named[:named]

	return laysOut(n, data, below)
}

// visitBack visits n, put in again after it was taken out, as visit does. Where some rule says
// what an element starts from, all of it is styled as new.
func (r *restyler) visitBack(n *dom.Node, parent *computed.Computed, rem float32, force, deep bool) bool {
	if r.starts {
		r.unstyle(n)
	}

	*r.back = true
	defer func() { *r.back = false }()

	return r.visit(n, parent, rem, force, deep)
}

// remUnder is the rem of what an element of style st holds: the root, which has no parent, sets it.
func remUnder(parent, st *computed.Computed, rem float32) float32 {
	if parent == nil {
		return st.Font.Size
	}

	return rem
}

// visitOther visits a text or an element that is never drawn, neither of which has a style of
// its own, as visit does.
func (r *restyler) visitOther(n *dom.Node, data *dom.Pipeline, parent *computed.Computed) bool {
	if n.IsText() {
		return visitText(n, data, parent)
	}

	return r.passOver(n, data)
}

// visitText gives the text node n the style of what it stands in, parent, and reports
// whether it needs layout.
func visitText(n *dom.Node, data *dom.Pipeline, parent *computed.Computed) bool {
	data.Style = parent
	data.Shown = dom.Data(dom.DrawnIn(n)).Shown
	data.Dirty &^= dom.DirtyStyle | dom.DirtyTree

	return data.Dirty&dom.DirtyLayout != 0
}

// passOver settles the element n, which is never drawn: what changed on it has been read by
// the elements beside it, and there is nothing to style or to lay out. What was moved into
// it loses its style, as in a part that hides.
func (r *restyler) passOver(n *dom.Node, data *dom.Pipeline) bool {
	settled := data.Dirty&(dom.DirtyDescendant|dom.DirtyTree) == 0
	data.StyledState = dom.StateOf(n)
	data.Settle(false)
	data.Dirty = 0
	r.hide(n, data, settled)

	return false
}

// laysOut has the element of data keep whether something below it needs layout, and reports
// whether that or itself does.
func laysOut(n *dom.Node, data *dom.Pipeline, below bool) bool {
	if !below {
		dom.ClearBelow(n)

		return data.Dirty&dom.DirtyLayout != 0
	}
	dom.KeepBelow(n)

	return true
}

// containerMoved reports whether the element became, or stopped being, a
// container some @container rule can name: by its type, its names or its
// scroll state. What it holds is restyled then, as under a container
// whose answers moved: every @container rule may answer otherwise for it.
func containerMoved(old, now *computed.Computed) bool {
	if old == nil || old == now {
		return false
	}
	if old.ContainerType != now.ContainerType || old.ContainerScrollState != now.ContainerScrollState {
		return true
	}

	return !slices.Equal(old.ContainerNames, now.ContainerNames)
}

// deepUnder is deep, or true where a node without a parent, the root, went from the
// style old to now and its units (rem, rlh, rex and the like) with it, or the viewport's,
// by the bars it always shows. The cache of styles, whose keys say nothing of the root,
// is emptied where its font moved; it holds no style that read the viewport's.
func (r *restyler) deepUnder(parent, old, now *computed.Computed, deep bool) bool {
	if parent != nil {
		return deep
	}
	deep = r.env.showsBars(now) && old != nil || deep
	if old == nil || old == now {
		return deep
	}
	if old.LineHeight == now.LineHeight && old.Font.Equal(now.Font) {
		return deep
	}
	if r.cache != nil {
		r.cache.clear()
	}

	return true
}

// reopened reports whether n is a details opened or closed, by its state
// or its open attribute: its content shows by that (closedSlot), whatever
// the sheets read.
func reopened(n *dom.Node, moved dom.State, tree bool, changed []string) bool {
	opened := moved&dom.Open != 0 || tree && slices.Contains(changed, "[open")
	return opened && dom.BehaviourOf(n) == dom.Disclosure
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
	return data.StyledDir() != "" && data.Dirty&(dom.DirtyDescendant|dom.DirtyTree) != 0 &&
		selectors.AutoDirection(n) != data.StyledDir()
}

// requeried reports, once, whether n is a container Requery found resized, which
// restyles what it holds.
func (r *restyler) requeried(n *dom.Node) bool {
	found := r.env.requery[n]
	if found {
		delete(r.env.requery, n)
	}

	return found
}

// recountFor has the counters read again when a tree change (tree) of
// an element's changed names counts (countsOn).
func (r *restyler) recountFor(tree bool, changed []string) {
	if tree && slices.ContainsFunc(changed, countsOn) {
		r.recount = true
	}
}

// children visits n's children, and what it carries, whose parent's style is parent, and
// reports whether one or a node below needs layout. What a sibling
// combinator reads on one restyles those after it: all of them and
// their subtrees for an id, a class or an attribute, those in reach for
// a state. What an :nth-child(… of S) counts by, on one, restyles those in reach
// before it too (recounted).
//
// changed is what changed on n (dom.Pipeline.Changed): a name n has just lost
// counts as above them, so that what it styled is styled again.
func (r *restyler) children(
	n *dom.Node,
	parent *computed.Computed,
	rem float32,
	changed []string,
	force, deep bool,
	deepFrom int,
) bool {
	if a := r.m.anc; a != nil {
		a.push(n)
		a.addChanged(changed)
		defer a.pop()
	}
	if r.counted {
		r.recounted(n)
	}

	below := false
	for _, c := range dom.Carried(n) {
		if r.visit(c, parent, rem, force, deep) {
			below = true
		}
	}
	if !force && !deep && deepFrom < 0 && r.markedAlone(n) {
		for marked := dom.MarkedOf(n); marked.More(); {
			if r.visit(marked.Child(), parent, rem, false, false) {
				below = true
			}
		}

		return below
	}

	place := -1
	for c := range dom.ChildrenOf(n) {
		place++
		if place == deepFrom {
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
	// A child may have been restyled with no mark of its own, and be to lay out.
	dom.WalkAll(n)

	return below
}

// markedAlone reports whether the children of n that n lists as marked are all there is to
// visit: nothing above has any other restyled, and no selector reads one of them from beside.
// They are all asked before the first is visited, which forgets what changed on it.
func (r *restyler) markedAlone(n *dom.Node) bool {
	if !dom.ListsMarked(n) || len(r.reach) > 0 || len(r.named) > 0 {
		return false
	}
	for marked := dom.MarkedOf(n); marked.More(); {
		c := marked.Child()
		if r.siblings && r.movesSiblings(c) || movedStates(c)&r.besideStates != 0 {
			return false
		}
	}

	return true
}

// restyle computes n's style again, and reports whether what its
// children inherit changed, and the change of custom properties alone
// it passes them (customspass.go). With byCustoms, n is visited for its
// parent's such change alone, and takes its old style when it can.
func (r *restyler) restyle(n *dom.Node, data *dom.Pipeline, parent *computed.Computed, rem float32,
	byCustoms bool) (bool, *customsChange) {
	if byCustoms {
		if taken := r.recustomed(data.Style, parent); taken != nil {
			r.retook(n, data, taken, rem)
			return true, r.recustom
		}
	}
	s := r.compute(n, parent, rem)
	*r.computed++
	if r.drawing > 0 {
		r.sayOf(n, r.shape, computed.ShapeText(s, r.shape))
	}
	if r.again != nil {
		r.again(n)
	}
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
		if drawnByState(n, data) {
			r.shows = true
			if r.redrawn != nil {
				r.redrawn(n)
			}
		}
		r.generate(n, data, rem)
		r.shows = r.shows || generated(data)
		r.numbered(n, data, old)
		return false, nil
	}
	r.shows = true
	data.Style = s
	if r.changed != nil {
		r.changed(n, old, s)
	} else {
		data.Shown = s
	}
	change := inheritsAll
	if old != nil {
		change = r.inheritedChange(n, old, s)
	}
	if old == nil || r.layoutChanged(old, s) {
		data.Dirty |= dom.DirtyLayout
	}
	r.generate(n, data, rem)
	r.numbered(n, data, old)
	return change != inheritsSame, r.passed(old, s, change)
}

// pointedAt reports whether the element of pipeline data, dirty so and of states moved, is
// dirty for nothing but the pointer that came over it, pressed on it or left it: it is drawn as
// before then, unless its style says otherwise.
func pointedAt(data *dom.Pipeline, dirty dom.Dirty, moved dom.State) bool {
	const byPointer = dom.Hover | dom.Active
	if data.Style == nil || dirty&^(dom.DirtyStyle|dom.DirtyState|dom.DirtyDescendant) != 0 {
		return false
	}

	return dirty&dom.DirtyStyle == 0 && moved == 0 || moved != 0 && moved&^byPointer == 0
}

// generated reports whether the element of pipeline data has boxes of its pseudo-elements, which
// may have taken another style while it kept its own.
func generated(data *dom.Pipeline) bool {
	return data.Before != nil || data.After != nil || data.Backdrop() != nil || data.Marker() != nil ||
		data.HasMarkerText()
}

// drawnByState reports whether the element n, of pipeline data, is drawn otherwise since its state
// moved, though its style is the same: a control, whose accent darkens under the pointer, and a
// scroll container, whose thumbs do.
func drawnByState(n *dom.Node, data *dom.Pipeline) bool {
	control := dom.BehaviourOf(n) != dom.NoBehaviour

	return control && movedStates(n) != 0 || slices.Contains(data.Changed, dom.ThumbMoved)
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

// inheritedChanged reports whether a and b, styles of n, differ in what its children take
// from it (inheritedChange).
func (r *restyler) inheritedChanged(n *dom.Node, a, b *computed.Computed) bool {
	return r.inheritedChange(n, a, b) != inheritsSame
}

// explicitlyInheritedChanged reports whether a and b, styles of n, differ in a longhand
// that isn't inherited and that some sheet, or a child of n for itself, sets to inherit.
func (r *restyler) explicitlyInheritedChanged(n *dom.Node, a, b *computed.Computed) bool {
	started := false
	compare := func(longhands []string) {
		for _, name := range longhands {
			if !started {
				computed.Reset(&r.la)
				computed.Reset(&r.lb)
				started = true
			}
			p := engineProps[name]
			p.inherit(r.la, a)
			p.inherit(r.lb, b)
		}
	}

	for _, s := range r.sheets {
		compare(indexed(s).inheriting.longhands)
	}
	if below := inheritedBelow(n); below != nil {
		compare(below.longhands)
	}

	return started && !r.la.Equal(r.lb)
}

// explicitInherit reports whether some declaration of a sheet, or of a child of n for
// itself, sets to inherit what is neither a longhand nor a shorthand.
func (r *restyler) explicitInherit(n *dom.Node) bool {
	if below := inheritedBelow(n); below != nil && below.whole {
		return true
	}

	return slices.ContainsFunc(r.sheets, func(s *rules.Sheet) bool { return indexed(s).inheriting.whole })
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
	c.tint = r.tint
	return c
}

func (r *restyler) dropCtx() { r.depth-- }

func (r *restyler) compute(n *dom.Node, parent *computed.Computed, rem float32) *computed.Computed {
	inline := r.inlineOf(n)
	r.warnRefused(n)
	r.m.hints = r.hintsOf(r.m.hints[:0], n)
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
		overlay: r.overlay, toViewport: r.viewport && (root || rootBody(n)), node: n, varsCache: r.vars, shown: r.customs})
	defer r.dropCtx()
	if r.m.native {
		casc, c.Reframed = r.ownLook(x, n, casc, inline, parent)
	}
	casc = r.baseSelect(x, n, casc, inline, parent)
	r.overKeyframe(&casc)
	r.shape = 0
	if r.drawing > 0 {
		r.shape = shapeSet(casc, r.m.hints)
	}
	if r.over != nil {
		x.over = r.over(n)
	}
	r.transitOf(x, n)
	casc.selection = r.selectionRules(n)
	if s, ok := r.cached(x, n, casc, inline); ok {
		r.spare = c
		r.counting(s)
		return s
	}
	x.cascaded(casc, root)
	r.tries(x, c, casc, root)
	byNode(c, n)
	c.EllipsisStart = n.HasClass("truncate-start")
	if _, shows := n.Attr("placeholder"); shows && (r.may(n, "placeholder") || saysOf(n, rules.PlaceholderPart)) {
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
	x.reads = append(x.reads, r.partReads...)
	r.partReads = r.partReads[:0]
	c.Reads = x.readNames()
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
func (r *restyler) inlineOf(n *dom.Node) []rules.Declaration {
	src := dom.StyleText(n)
	if src == "" {
		return nil
	}
	var decls []rules.Declaration
	var warns []rules.Warning
	if r.inlines != nil {
		if p, ok := r.inlines.parsed[src]; ok {
			decls, warns = p.decls, p.warns
		}
	}
	if decls == nil && warns == nil {
		decls, warns = StyleReaderPlug.Declared(src, r.browser)
		if r.inlines != nil {
			r.inlines.keep(src, decls, warns)
		}
	}
	for _, w := range warns {
		if w.File == "" {
			w.File = describe(n) + " style"
		}
		r.warns = append(r.warns, w)
	}
	return decls
}

// hintsOf adds to list the declarations of n's presentational attributes
// (hints), made once for each value when the restyler keeps them, as the
// style attributes are.
func (r *restyler) hintsOf(list []*rules.Declaration, n *dom.Node) []*rules.Declaration {
	if r.inlines == nil {
		return appendHints(list, n, r.hintings, nil)
	}

	return appendHints(list, n, r.hintings, &r.inlines.hints)
}

// inlineCache keeps the declarations of style attributes by their text, and
// those of the typed hints by their value.
type inlineCache struct {
	parsed map[string]inlineParsed
	hints  keptHints
}

type inlineParsed struct {
	decls []rules.Declaration
	warns []rules.Warning
}

// inlineCap is how many attribute texts the cache keeps before it starts
// over.
const inlineCap = 4096

func (c *inlineCache) keep(src string, decls []rules.Declaration, warns []rules.Warning) {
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

// ownLook is casc without the rules of n's own look that no longer hold: all of them once
// its appearance is none, those of its frame once the page sets its border or its
// background, or gives a select the appearance menulist-button, which it reports. Some rule
// of a look has matched n (matcher.native).
func (r *restyler) ownLook(x *ctx, n *dom.Node, casc cascaded, inline []rules.Declaration,
	parent *computed.Computed) (cascaded, bool) {
	appearance := x.appearance(casc)
	bare := !appearance.Native()
	reframed := !bare && appearance != computed.AppearanceBaseSelect &&
		(ofMenulistButton(n, appearance) || r.reframed(x, n, casc))
	if !bare && !reframed {
		return casc, false
	}

	r.m.bare, r.m.reframed = bare, reframed
	if r.m.mixed || matchedAgain {
		matched := r.m.matched(n, r.sheets, inline)
		casc = r.m.cascade(matched, parent)
	} else {
		casc = r.m.leaveOut(casc, parent)
	}
	r.m.bare, r.m.reframed = false, false

	return casc, reframed
}

// baseSelect is casc, or for a select of appearance base-select the
// cascade again with the rules of :-ember-base-select taken in.
func (r *restyler) baseSelect(x *ctx, n *dom.Node, casc cascaded, inline []rules.Declaration,
	parent *computed.Computed) cascaded {
	if dom.TagOf(n) != dom.Select || x.appearance(casc) != computed.AppearanceBaseSelect {
		return casc
	}

	r.m.baseSelect = true
	defer func() { r.m.baseSelect = false }()

	matched := r.m.matched(n, r.sheets, inline)
	return r.m.cascade(matched, parent)
}

// transitOf has x tell r's transit of n's style.
func (r *restyler) transitOf(x *ctx, n *dom.Node) {
	if r.transit != nil && r.drawing == 0 {
		x.transit, x.moving, x.transits = r.transit, n, r.transits(n)
		if p := dom.ParentOf(n); p != nil && r.afterChange != nil {
			x.afterParent = r.afterChange(p)
		}
	}
}

// overKeyframe puts the keyframe's declarations in casc where no
// !important one won, as animations stand in the cascade.
func (r *restyler) overKeyframe(casc *cascaded) {
	for _, d := range r.keyframe {
		if strings.HasPrefix(d.Name(), "--") {
			if !slices.ContainsFunc(casc.custom,
				func(c *rules.Declaration) bool { return c.Name() == d.Name() && c.Important() }) {
				casc.custom = append(casc.custom, d)
			}
			continue
		}
		for _, name := range properties.Longhands(d.Name()) {
			name = casc.flow.Place(name, d)
			if w := casc.longhands[properties.Index[name]]; w == nil || !w.Important() {
				casc.longhands[properties.Index[name]] = d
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
	if slices.ContainsFunc(properties.Shorthands[computed.ShortDecoration], r.pm.declared) {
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
