package cascade

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// ctx is one element's computation.
type ctx struct {
	c, parent *computed.Computed
	em, rem   float32
	// font is what its custom properties said of its font (fontReads).
	font FontReads
	// refused is why a registered one of them has not its value.
	refused computed.Refusal
	// env is what the units of a font and of the viewport are measured
	// against, and u those of the length being read.
	env *measures
	u   values.Units
	// sized and lined are set once the element's font-size and its
	// line-height are known: until then the units of the font and lh read
	// the parent's. root is set for the root, whose root units are its own.
	sized, lined, root bool
	// inherited are the custom properties the element starts from, and
	// reads the names of those its values asked for (Computed.Reads).
	inherited computed.Customs
	// shown, when set, are the custom properties it has, already worked out.
	shown *computed.Customs
	reads []string
	trans values.Transitions
	anims values.Animations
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
	base *rules.Origin
	// ownShares are its shorthands' late values settled (settledShares).
	ownShares map[*rules.Declaration]LateEntry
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
	flow properties.Flow
	// asked is set once the longhand being settled read the element's colour in an
	// expression, and tint is the colour the element shows in place of its own, nil for that.
	asked bool
	tint  *tint
	// list is all that the cascade declares on the element (cascaded.list).
	list []applied
}

// setLanguage gives c the element's language: what it says, the
// Document's on the root, else the parent's, which its text group holds
// already.
func setLanguage(c *computed.Computed, n *dom.Node, parent *computed.Computed, root bool) {
	lang := parent.Font.Lang
	if v, ok := dom.LangAttr(n); ok {
		lang = v
	} else if root {
		lang = dom.Data(n).Language()
	}
	if lang == c.Font.Lang {
		return
	}
	c.OwnText()
	c.Font.Lang = lang
}

// appearance is the appearance casc gives x's element, read before the
// rest: the rules of a control's own look hold only while it isn't none.
func (x *ctx) appearance(casc cascaded) computed.Appearance {
	c := computed.Starting(initial, x.parent)
	y := *x
	y.c = c
	y.customs(casc)
	i := properties.Index["appearance"]
	y.apply(&longhands[i], casc.longhands[i])
	return c.Appearance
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
		// the names read stay read: the style is worked out again
		reads := x.reads
		*x = start
		x.reads = reads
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
	if !x.font.Size || x.sized {
		return
	}
	x.c.OwnText()
	y, c := *x, x.c.Clone()
	y.c = c
	for i := range longhands[:properties.Index[computed.PropFontSize]+1] {
		y.apply(&longhands[i], casc.longhands[i])
	}
	x.em, x.sized = c.Font.Size, true
	if root {
		x.rem = c.Font.Size
	}
	saved, savedLine := x.c.Font, x.c.LineHeight
	x.c.Font = c.Font
	x.customs(casc)
	if x.font.Line {
		y = *x
		y.c = c
		i := properties.Index[computed.PropLineHeight]
		y.apply(&longhands[i], casc.longhands[i])
		x.c.LineHeight, x.lined = c.LineHeight, true
		x.customs(casc)
	}
	x.c.Font, x.c.LineHeight = saved, savedLine
	x.em, x.sized, x.lined = x.parent.Font.Size, false, false
	x.font.Size, x.font.Line = false, false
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
	for _, name := range properties.Shorthands[computed.ShortTransition] {
		out = append(out, properties.Index[name])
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
		x.does(over)
		return
	}
	x.c.CurrentColor = x.c.CurrentColor&^inheritedCurrent | x.parent.CurrentColor&inheritedCurrent
	x.c.MixesCurrent = x.parent.MixesCurrent & mixesInherited
	for i := range properties.Leading {
		x.applyLeading(i, casc, root, over)
	}

	for _, i := range currentRest {
		x.reset(&longhands[i])
	}
	for i := len(properties.Leading); i < len(longhands); i++ {
		if d := casc.longhands[i]; d != nil {
			x.apply(&longhands[i], d)
		}
	}
	for _, o := range over {
		if o.index >= len(properties.Leading) {
			if longhands[o.index].inherited {
				x.c.OwnText()
			}
			o.apply(x.c)
		}
	}
	held(x.c, over)
	x.does(over)
}

// does has the element do what over says besides its longhands.
func (x *ctx) does(over []override) {
	for _, o := range over {
		x.c.WillChange.Does |= o.does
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
	moved := false
	for _, o := range over {
		if o.index == i {
			if l.inherited {
				x.c.OwnText()
			}
			o.apply(x.c)
			moved = true
		}
	}
	if moved {
		l.prop.held(x.c)
	}
	switch l.name {
	case computed.PropColor:
		if x.tint != nil {
			x.c.OwnText()
			x.c.Color = x.tint.now
		}
	case computed.PropFontSize:
		x.em, x.sized = x.c.Font.Size, true
		if root {
			x.rem = x.c.Font.Size
		}
	case computed.PropLineHeight:
		x.lined = true
	case computed.PropColorScheme:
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
	for i := len(properties.Leading); i < len(longhands); i++ {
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
		if b := indexed(s).pseudos[name]; b != nil && b.may(n) {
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
func (x *ctx) pseudo(m *matcher, n *dom.Node, sheets []*rules.Sheet, name string,
	into *computed.Computed) (*computed.Computed,
	bool) {
	return x.pseudoFrom(m, n, sheets, name, into, x.c)
}

// pseudoFrom is pseudo with the style started from base: the element's own
// style (pseudo), whose values a marker, a placeholder or a selection take, or
// a blank one, as the box of a ::before or ::after starts in the pipeline.
func (x *ctx) pseudoFrom(m *matcher, n *dom.Node, sheets []*rules.Sheet, name string,
	into, base *computed.Computed) (*computed.Computed,
	bool) {
	casc := m.cascadeFor(m.matchedFor(n, sheets, nil, name), name, x.c)
	if !slices.ContainsFunc(casc.longhands, func(d *rules.Declaration) bool { return d != nil }) && len(casc.custom) == 0 {
		return nil, false
	}
	into = computed.Ensure(into)
	into.Assign(base)
	ps := into
	ps.Opacity, ps.Content, ps.Background = 1, computed.Content{}, color.Color{}
	ps.TextDecoration = computed.TextDecoration{}
	ps.CurrentColor |= computed.DecorationCurrent
	ps.CurrentColor &^= computed.BackgroundCurrent
	ps.ColorInherited = true
	ps.PaintInherited = 0
	px := &ctx{c: ps, parent: x.c, em: x.em, rem: x.rem, env: x.env, node: n, flow: casc.flow}
	px.customs(casc)
	for i := range longhands {
		l := &longhands[i]
		if d := casc.longhands[i]; d != nil {
			px.apply(l, d)
		}
		switch l.name {
		case computed.PropFontSize:
			px.em, px.sized = ps.Font.Size, true
		case computed.PropLineHeight:
			px.lined = true
		}
	}
	px.transitions()
	usedBorders(ps)
	ps.FollowColor(ps.Color)
	ps.TextShadows = followColor(ps.TextShadows, ps.Color)
	// what the pseudo-element read, the element read (Computed.Reads)
	x.reads = append(x.reads, px.reads...)
	// and its own value is the element's own
	x.perNode = x.perNode || px.perNode || ps.Resizable()
	ps.Reads = px.readNames()
	return ps, true
}

func describe(n *dom.Node) string {
	s := "<" + n.TagName()
	if id := n.ID(); id != "" {
		s += "#" + id
	}
	for _, c := range dom.ClassNames(n) {
		s += "." + c
	}
	return s + ">"
}

// transitions is the transition list from the transition longhands' values,
// the lists kept beside it for a child inheriting one longhand.
func (x *ctx) transitions() {
	if !x.trans.Given() {
		x.c.Transitions = initialTransitions()
		x.c.TransitionLists = nil
		return
	}
	given := x.trans

	x.c.TransitionLists = &given
	x.c.Transitions = transitionList(&given)
}

// animations is the animation list from the animation longhands' values, the
// lists kept beside it as transitions keeps its own; none where the element
// sets no animation longhand.
func (x *ctx) animations() {
	if !x.anims.Given() {
		x.c.Animations = nil
		x.c.AnimationLists = nil
		return
	}
	given := x.anims

	x.c.AnimationLists = &given
	x.c.Animations = animationList(&given)
}

// initialTransitions is the transition list of an element that sets
// none, worked out once and shared.
//
//nolint:gochecknoglobals // worked out once
var initialTransitions = sync.OnceValue(func() []computed.Transition {
	return transitionList(&values.Transitions{})
})
