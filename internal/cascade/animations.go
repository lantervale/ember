package cascade

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ease"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// AnimationEventKind is what an AnimationEvent reports, as the DOM's
// animationstart, animationiteration, animationend and animationcancel.
type AnimationEventKind uint8

const (
	AnimationStart AnimationEventKind = iota
	AnimationIteration
	AnimationEnd
	AnimationCancel
)

// AnimationEvent is an animation of Node reaching a point: Elapsed is its
// active time then, in seconds, as the DOM event's elapsedTime.
type AnimationEvent struct {
	Node    *dom.Node
	Name    string
	Kind    AnimationEventKind
	Elapsed float32
}

// nodeAnims is one element's animations, in its animation list's order.
type nodeAnims struct {
	list []*animation
	// scripted are the animations scripts run on it, after list.
	scripted []*animation
	// paints are the values they show through Shown, over sets on Style.
	paints []paintValue
	over   []override
	// stacks is set while they have it paint as a stacking context: paint alone reads that,
	// so it is on Shown (build).
	stacks bool
	// restyled is set when the element's style changed since its
	// animations were matched to it, and hidden when they were matched
	// under display: none.
	restyled, hidden bool
	// apart is set when a keyframe read what moves without the element's
	// style: its place among its siblings, the size of a container, what its
	// parent has of a longhand that is not inherited (recounted).
	apart bool
	// varied is set when a keyframe sets or reads a custom property, or moves the font: what
	// it gives may change with the element's (settle).
	varied bool
	// moves is what they moved when they were last worked out, and before the time before that.
	moves, before []moved
	// covering is set when they give a font or a custom property: the element's own under it,
	// which an end left out takes, may change and its style stay as it is (recounted).
	covering bool
	// ofParent is set when a keyframe may take what the parent has, which n's own style hides
	// once the animation gives it (recounted).
	ofParent bool
	// under is the parent's style its keyframes were last worked out under, turns
	// how many times in this Compute since that changed, and looped is set once
	// they are more than its custom properties account for: one of them comes back
	// to itself, through the font or another (turned).
	under  *computed.Computed
	turns  int
	looped bool
}

type animation struct {
	computed.Animation
	elapsed float32
	frames  *rules.Keyframes
	tracks  []track
	// base is the element's style without its animations, as tracks were worked out over it.
	base *computed.Computed
	// phase and iteration are where the last update found it, for its
	// events: none before the first.
	phase     phase
	iteration float64
	// effect is what a script's animation passes its iteration progress
	// through, nil for a CSS one; scripted marks a script's, which only
	// Seek moves and which tells of nothing, and off one with no effect.
	effect        ease.Func
	scripted, off bool
	// taken marks a CSS one whose time a program has (Take), and removed one
	// it took off for good.
	taken, removed bool
	// atEnd is set for one of a shape, which stands where it ends (standAtEnd).
	atEnd bool
}

type phase int8

const (
	idle phase = iota
	before
	active
	after
)

// track is one longhand an animation moves, by its place in longhands,
// with the keyframes that set it, an implicit one at 0 and 1 where none
// does.
type track struct {
	index int
	keys  []key
	// custom names the custom property it moves instead.
	custom string
}

// key is a keyframe's style for a track: the element's style with the
// keyframe's declarations over it, the easing of the interval it begins,
// and how its value combines with what is under it.
type key struct {
	at     float32
	easing ease.Func
	s      *computed.Computed
	op     end
	// decl is what the keyframe declares a custom property as, nil for an
	// implicit one.
	decl *rules.Declaration
	// refused is why a registered one has not the value decl gives it.
	refused computed.Refusal
	// of is the keyframe s is of, nil for an implicit one.
	of *frame
}

// end is how a keyframe's value combines with what is under it: as
// animation-composition says (style.Composite), or as an implicit
// keyframe, which is that value itself.
type end uint8

const implicit = end(computed.ComposeAccumulate) + 1

// composite is how the two keyframes of an interval combine.
type composite [2]end

// replaces reports whether c is the keyframes' values alone.
func (c composite) replaces() bool {
	return c[0] == end(computed.ComposeReplace) && c[1] == end(computed.ComposeReplace)
}

// share is how much of what is under the two c leaves at t.
func (c composite) share(t float32) float32 {
	of := func(e end) float32 {
		if e == end(computed.ComposeReplace) {
			return 0
		}

		return 1
	}

	return lerpf(of(c[0]), of(c[1]), t)
}

// composed writes into dst the longhand's value at t between a's and
// b's, each combined as c says with under's, or with dst's own where that is nil.
func (p *engineProp) composed(dst, under, a, b *computed.Computed, t float32, c composite) {
	if c.replaces() {
		p.blend(dst, a, b, t)
		return
	}
	if under == nil {
		under = dst.Clone()
	}
	if p.anim.layer != nil && p.anim.layer(dst, under, a, b, t, c) {
		return
	}
	ends := [2]*computed.Computed{a, b}
	var sums [2]*computed.Computed
	for i, op := range c {
		switch {
		case op == implicit:
			ends[i] = under
		case op != end(computed.ComposeReplace) && p.anim.add != nil:
			sums[i] = ends[i].Clone()
			if p.anim.add(sums[i], under, ends[i], op == end(computed.ComposeAccumulate)) {
				ends[i] = sums[i]
			}
		}
	}
	p.blend(dst, ends[0], ends[1], t)
}

// paintValue is a painted longhand's value now, at e between the styles
// of two keyframes.
type paintValue struct {
	index    int
	from, to *computed.Computed
	e        float32
	comp     composite
	// base is what the two combine with, nil for the style they are laid over (standOnBase).
	base *computed.Computed
	// ofFrom and ofTo are the keyframes the two are of (key.of).
	ofFrom, ofTo *frame
}

// on writes p's value into dst: what the ends give as currentColor is current,
// when set, the colour the element shows, as in Chrome.
func (p paintValue) on(dst *computed.Computed, current *color.Color) {
	from, to, base := p.from, p.to, p.base
	if current != nil {
		from, to = following(from, *current), following(to, *current)
		if base != nil {
			base = following(base, *current)
		}
	}
	longhands[p.index].prop.composed(dst, base, from, to, p.e, p.comp)
}

// following is s with c for what it has as currentColor, s itself where it has nothing.
func following(s *computed.Computed, c color.Color) *computed.Computed {
	if !hasCurrent(s) {
		return s
	}
	o := s.Clone()
	followCurrent(o, c)

	return o
}

// hasCurrent reports whether something of s is given as currentColor (followCurrent).
func hasCurrent(s *computed.Computed) bool {
	ofShadow := func(shadow computed.Shadow) bool { return shadow.CurrentColor }
	ofFilter := func(filter computed.Filter) bool { return filter.Shadow.CurrentColor }

	return s.CurrentColor != 0 ||
		slices.ContainsFunc(s.Shadows, ofShadow) || slices.ContainsFunc(s.TextShadows, ofShadow) ||
		slices.ContainsFunc(s.Filters, ofFilter) || slices.ContainsFunc(s.BackdropFilters, ofFilter)
}

// override is a value an animation or a transition gives Style: the
// longhand's value at t between src's and to's, or src's alone without
// to; one that doesn't interpolate flips halfway.
type override struct {
	index   int
	src, to *computed.Computed
	t       float32
	comp    composite
	// base is what the two combine with, nil for the style they are laid over (standOnBase).
	base *computed.Computed
	// ofSrc and ofTo are the keyframes src and to are of (key.of).
	ofSrc, ofTo *frame
	// custom names the custom property it sets instead, to value, or
	// to the guaranteed-invalid value when unset; tainted when either
	// end's value attr() made.
	custom  string
	value   any
	unset   bool
	tainted bool
	// decl is a keyframe's declaration the custom property has in place of
	// a value, worked out on the element with its others.
	decl *rules.Declaration
	// yields is set for what an animation gives a custom property, which an
	// !important declaration of it wins over.
	yields bool
	// refused is set for a custom property that stands at a value it refused.
	refused bool
	// flips is set for what an animation gives a custom property that does not move between
	// its keyframes.
	flips bool
	// does is what it has the element do besides, as will-change, instead of a longhand (holds).
	does computed.WillChangeEffects
}

func (o override) apply(c *computed.Computed) {
	p, bit := &longhands[o.index].prop, mixBits[o.index]
	if o.to == nil {
		p.inherit(c, o.src)
		c.MixesCurrent = c.MixesCurrent&^bit | o.src.MixesCurrent&bit
		return
	}
	p.composed(c, o.base, o.src, o.to, o.t, o.comp)
	c.MixesCurrent = c.MixesCurrent&^bit | (o.src.MixesCurrent|o.to.MixesCurrent)&bit
}

// Events drains the animation events since the last call, in the order
// they happened.
func (t *Transitions) Events() []AnimationEvent {
	ev := t.events
	t.events = nil
	return ev
}

// overrides is what n's animations set on its Style.
func (t *Transitions) overrides(n *dom.Node) []override {
	if len(t.anims) == 0 {
		return nil
	}
	if a := t.anims[n]; a != nil {
		return a.over
	}
	return nil
}

// watch notes that n's style changed: its animation list is matched again
// at the next animate.
func (t *Transitions) watch(n *dom.Node, next *computed.Computed) {
	a := t.anims[n]
	if a == nil {
		if next.Animations == nil {
			return
		}
		a = &nodeAnims{}
		t.anims[n] = a
	}
	a.restyled = true
}

// animated reports whether an animation of n moves the longhand at
// place i of longhands.
func (t *Transitions) animated(n *dom.Node, i int) bool {
	if a := t.anims[n]; a != nil {
		return slices.ContainsFunc(a.paints, func(p paintValue) bool { return p.index == i }) ||
			slices.ContainsFunc(a.over, func(o override) bool { return o.index == i })
	}
	return false
}

// animatedCustom reports whether the animations of n move its custom property name.
func (t *Transitions) animatedCustom(n *dom.Node, name string) bool {
	a := t.anims[n]

	return a != nil && slices.ContainsFunc(a.over, func(o override) bool { return o.custom == name })
}

// animate matches every watched element's animation list to the
// animations it runs, starting, updating and cancelling them, then works
// out their values. It reports whether that changed a Style, whose
// element it flags DirtyStyle.
func (t *Transitions) animate() bool {
	if t.rekey {
		t.frames = nil
	}
	dirty := false
	for n, a := range t.anims {
		if !t.live(n) {
			t.cancel(n, a.list)
			delete(t.anims, n)
			continue
		}
		if dom.Data(n).Style == nil {
			continue
		}
		hidden := hiddenNode(n)
		if t.animated(n, displayIndex) {
			// What its own animations make of its display hides nothing.
			hidden = hiddenNode(dom.ParentOf(n))
		}
		if a.restyled || t.rekey || hidden != a.hidden {
			t.matchAnimations(n, a, hidden)
		}
		if len(a.list) == 0 && len(a.scripted) == 0 && dom.Data(n).Style.Animations == nil {
			delete(t.anims, n)
			a.paints = nil
			t.noteMoves(n, a, nil)
			if len(a.over) > 0 {
				restyle(n)
				dirty = true
			}
			continue
		}
		if t.update(n, a) {
			dirty = true
		}
	}
	t.rekey = false
	return dirty
}

// matchAnimations pairs n's animation list with its animations by name, the first
// of a name with the first running, and works their keyframes out again.
func (t *Transitions) matchAnimations(n *dom.Node, a *nodeAnims, hidden bool) {
	a.restyled, a.hidden = false, hidden
	var list []computed.Animation
	if !hidden {
		list = dom.Data(n).Style.Animations
	}
	var next []*animation
	old := a.list
	still := dom.IsShape(n)
	for _, spec := range list {
		frames := t.keyframes(spec.Name)
		if frames == nil {
			t.warnOfNoFrames(n, spec.Name)

			continue
		}
		i := slices.IndexFunc(old, func(an *animation) bool { return an != nil && an.Name == spec.Name })
		an := &animation{}
		if i >= 0 {
			an, old[i] = old[i], nil
		}
		an.Animation, an.frames = spec, frames
		if still && !an.Paused && !an.taken {
			an.standAtEnd()
		}
		next = append(next, an)
	}
	t.cancel(n, old)
	a.list = next

	t.env.apartRead = false
	running := slices.Concat(next, a.scripted)
	moving := slices.ContainsFunc(running, setsCustom)
	font := shownFontOf(n, running)
	a.covering = moving || len(font) > 0
	a.varied = a.covering || slices.ContainsFunc(running, readsLate)
	t.turned(n, a, running)
	for _, an := range running {
		t.resolve(n, an, moving && !a.looped, font)
	}
	a.ofParent = a.varied || slices.ContainsFunc(running, mayInherit)
	inherits := inheritsInKeyframes(n, running)
	a.apart = t.env.apartRead || inherits
}

// mayInherit reports whether a keyframe of an may take what the parent has.
func mayInherit(an *animation) bool {
	return an.declares(func(d *rules.Declaration) bool {
		return d.MayInherit() || d.Keyword() == rules.Unset || d.Keyword().RollsBack()
	})
}

// inheritsInKeyframes reports whether a keyframe of the animations running on n
// inherits a longhand that is not inherited. The parent keeps which, and has n styled
// again when it changes there.
func inheritsInKeyframes(n *dom.Node, running []*animation) bool {
	var inherits []*rules.Declaration
	for _, an := range running {
		an.declares(func(d *rules.Declaration) bool {
			if d.MayInherit() && !properties.Known[d.Name()].Inherited {
				inherits = append(inherits, d)
			}

			return false
		})
	}
	rememberInherited(n, inherits)

	return len(inherits) > 0
}

// recounted has the animations of n, worked out again, and of its
// pseudo-elements matched again where a keyframe reads what is not in its
// style, which may stay as it was when that changes: when a sibling comes or
// goes, the container is resized, or the parent has another value of what the
// animations themselves give; or when the element has another font or custom
// property of its own under one they give, which hides it. While the animations
// settle only what the parent has may change, as its own do.
func (t *Transitions) recounted(n *dom.Node) {
	if len(t.anims) == 0 {
		return
	}

	data := dom.Data(n)
	for _, on := range [...]*dom.Node{n, data.Before, data.After} {
		a := t.anims[on]
		if a == nil {
			continue
		}
		moved := a.under != t.styleAbove(on)
		if moved && (a.apart || a.ofParent) || (a.apart || a.covering) && !t.settling {
			a.restyled = true
		}
	}
}

// warnOfNoFrames warns once that no sheet holds the frames named name, an animation of
// them running nothing. A page's sheets may name what they like, as in Chrome, and one
// still fetching another may get them from it.
func (t *Transitions) warnOfNoFrames(n *dom.Node, name string) {
	fetching := slices.ContainsFunc(t.all, func(s *rules.Sheet) bool { return s.Importing })
	if t.browser || fetching || t.frameless[name] {
		return
	}

	if t.frameless == nil {
		t.frameless = map[string]bool{}
	}
	t.frameless[name] = true
	t.unframed = append(t.unframed, rules.Warning{
		File: describe(n) + " animation",
		Msg:  fmt.Sprintf("no sheet holds the keyframes %q, so the animation runs nothing", name),
	})
}

// cancel tells of the animations of list that were running, each at its time
// with its delay, as Chrome does.
func (t *Transitions) cancel(n *dom.Node, list []*animation) {
	for _, an := range list {
		if an != nil && (an.phase == before || an.phase == active) {
			t.events = append(t.events, AnimationEvent{Node: n, Name: an.Name, Kind: AnimationCancel,
				Elapsed: max(an.elapsed, 0)})
		}
	}
}

// keyframes is the @keyframes rule the name runs: the last of the
// sheets' whose @media rules hold, those of the defaults first.
func (t *Transitions) keyframes(name string) *rules.Keyframes {
	if t.frames == nil {
		t.frames = map[string]*rules.Keyframes{}
		for _, s := range t.all {
			for i := range s.Keyframes {
				k := &s.Keyframes[i]
				if !slices.ContainsFunc(k.Media, func(m int) bool { return !conditions.MatchesMedium(s.Media[m], t.media) }) {
					t.frames[k.Name()] = &k.Keyframes
				}
			}
		}
	}
	return t.frames[name]
}

// resolve works out an's tracks on n: each keyframe's declarations
// computed over n's own style, as Chrome does, so var(), em and
// currentColor in a keyframe are n's, and missing 0% and 100% keyframes
// take n's own value. With moving, some animation of n sets a custom
// property: the keyframes read those n shows (animatedcustoms.go). font is what they show
// of n's font, which the units in them are of (keyframefont.go).
func (t *Transitions) resolve(n *dom.Node, an *animation, moving bool, font shownFont) {
	an.base = t.probeFrame(n, &frame{})
	frames := slices.Clone(an.frames.Frames())
	slices.SortStableFunc(frames, func(a, b rules.Keyframe) int {
		switch {
		case a.At() < b.At():
			return -1
		case a.At() > b.At():
			return 1
		}
		return 0
	})
	defaultEasing := an.Easing.Func()
	an.tracks = an.tracks[:0]
	for _, f := range frames {
		// The rule's own declarations, not copies: what is kept for one
		// (varsCache) is found again by its address.
		var decls, customs []*rules.Declaration
		given := f.Declarations()
		fe, op := defaultEasing, end(an.Composite)
		for i := range given {
			d := &given[i]
			switch d.Name() {
			case computed.PropAnimationTiming:
				fe = keyframeEasing(d).Func()
			case computed.PropAnimationComposition:
				op = end(keyframeComposite(d))
			default:
				if isCustom(d) {
					customs = append(customs, d)
					continue
				}
				decls = append(decls, d)
			}
		}
		for _, d := range customs {
			k := key{at: f.At(), easing: fe, op: op, decl: d}
			if t.registered(d.Name()) {
				k.s, k.refused = t.registeredOn(n, d)
			}
			an.add(d.Name(), k)
		}
		if len(decls) == 0 {
			continue
		}
		styles := keyframeStyles{font: font, work: func(font []override) (*computed.Computed, *frame) {
			of := &frame{decls: decls, moving: moving, font: font}

			return t.probeFrame(n, of), of
		}}
		for _, d := range decls {
			for _, name := range properties.Longhands(d.Name()) {
				s, of := styles.of(name)
				name = properties.FlowOf(s).Place(name, d)
				an.add(name, key{at: f.At(), easing: fe, s: s, op: op, of: of})
			}
		}
	}
	for i := range an.tracks {
		tr := &an.tracks[i]
		if tr.keys[0].at > 0 {
			tr.keys = slices.Insert(tr.keys, 0, key{easing: defaultEasing, s: an.base, op: implicit})
		}
		if tr.keys[len(tr.keys)-1].at < 1 {
			tr.keys = append(tr.keys, key{at: 1, easing: defaultEasing, s: an.base, op: implicit})
		}
	}
}

// add puts k on the track of the longhand name, over a key of the same
// offset, as a later keyframe of it wins.
func (an *animation) add(name string, k key) {
	index, ok := properties.Index[name]
	custom := ""
	if strings.HasPrefix(name, "--") {
		index, ok, custom = -1, true, name
	}
	if !ok || index >= 0 && longhands[index].prop.anim.kind == still {
		return
	}
	i := slices.IndexFunc(an.tracks, func(tr track) bool { return tr.index == index && tr.custom == custom })
	if i < 0 {
		an.tracks = append(an.tracks, track{index: index, custom: custom})
		i = len(an.tracks) - 1
	}
	tr := &an.tracks[i]
	if last := len(tr.keys) - 1; last >= 0 && tr.keys[last].at == k.at {
		tr.keys[last] = k
		return
	}
	tr.keys = append(tr.keys, k)
}

// probeFrame is n's style with the declarations of f over its cascade, under its !important
// declarations, as an animation's are; its own style with none.
func (t *Transitions) probeFrame(n *dom.Node, f *frame) *computed.Computed {
	return t.probeWith(n, f.decls, f.over(n, probing{off: t.off, env: &t.env, vars: &t.vars}))
}

// probeIn is probeFrame with the rules off sets off left out. It takes the custom
// properties the restyle of n kept, and keeps those it works out.
func (t *Transitions) probeIn(n *dom.Node, decls []*rules.Declaration, off [][]bool) *computed.Computed {
	return t.probeWith(n, decls, probing{off: off, env: &t.env, vars: &t.vars})
}

// probing is what a probe works a style out by.
type probing struct {
	// off are the rules left out.
	off [][]bool
	// env is what it measures against, and keeps the notes of what is read.
	env *measures
	// vars keeps the custom properties worked out; nil works them out each time.
	vars *varsCache
	// customs, when set, are the custom properties the element has, in place
	// of those its rules declare.
	customs *computed.Customs
	// over is what stands on the style besides, nil for nothing.
	over func(n *dom.Node) []override
	// tint is the colour the element shows in place of its own, nil for that, and shown has
	// it inherit from what its parent shows.
	tint  *tint
	shown bool
}

// probeWith is probeFrame, worked out by p.
func (t *Transitions) probeWith(n *dom.Node, decls []*rules.Declaration, p probing) *computed.Computed {
	r := t.apart(p)
	r.keyframe = decls
	styleOf := func(above *dom.Node) *computed.Computed {
		if p.shown {
			return dom.Data(above).Shown
		}

		return dom.Data(above).Style
	}
	if pseudo := dom.PseudoOf(n); pseudo != dom.NoPseudo {
		origin := dom.ParentOf(n)
		if s := r.generated(origin, styleOf(origin), t.rem(), pseudo.String()); s != nil {
			return s
		}
		return dom.Data(n).Style
	}
	if n == t.root {
		return r.compute(n, nil, 0)
	}
	return r.compute(n, styleOf(dom.ParentOf(n)), t.rem())
}

// apart is a restyler for styles worked out by p beside those of the page.
func (t *Transitions) apart(p probing) *restyler {
	off, env := p.off, p.env
	t.km.defaults, t.kpm.defaults = t.defaultCount, t.defaultCount
	t.km.off, t.kpm.off, t.km.ranks, t.kpm.ranks, t.km.env, t.kpm.env = off, off, t.ranks, t.ranks, env, env

	return &restyler{
		sheets:   t.all,
		hintings: t.hintings,
		m:        &t.km,
		pm:       &t.kpm,
		computed: &t.probed,
		overlay:  t.overlay,
		viewport: t.viewport,
		browser:  t.browser,
		env:      env,
		inlines:  &t.inlines,
		vars:     p.vars,
		customs:  p.customs,
		over:     p.over,
		tint:     p.tint,
	}
}

func (t *Transitions) rem() float32 { return dom.Data(t.root).Style.Font.Size }

// update works out the values of n's animations now, and tells of where
// they got to. It reports whether what they set on Style changed, and
// flags n DirtyStyle then.
func (t *Transitions) update(n *dom.Node, a *nodeAnims) bool {
	a.paints = a.paints[:0]
	over := make([]override, 0, len(a.over))
	all := slices.Concat(a.list, a.scripted)
	var does computed.WillChangeEffects
	var base *computed.Computed
	var customs []customMove
	for _, an := range all {
		p, ok := an.progress()
		does |= an.holds(p, ok)
		if !an.scripted {
			t.events = an.advance(n, t.events)
		}
		if !ok {
			continue
		}
		base = an.base
		for i := range an.tracks {
			tr := &an.tracks[i]
			if tr.custom == "" && longhands[tr.index].prop.anim.kind == painted {
				a.paints = stackPaint(a.paints, tr.paint(p))
				continue
			}
			from, to, e := tr.at(p)
			if tr.custom != "" {
				customs = append(customs, customMove{name: tr.custom, base: an.base, from: from, to: to, e: e})
				continue
			}
			comp := composite{from.op, to.op}
			over = stack(over, override{
				index: tr.index,
				src:   from.s,
				to:    to.s,
				t:     e,
				comp:  comp,
				ofSrc: from.of,
				ofTo:  to.of,
			},
				func(q override) bool { return q.index == tr.index && q.custom == "" })
		}
	}
	if len(customs) > 0 {
		colour := func() color.Color { return t.colourShown(n, base, t.colourRun(n)) }
		for _, move := range customs {
			over = t.stackCustom(over, move, colour, a.looped)
		}
	}
	if slices.ContainsFunc(over, override.movesUnits) {
		standOnBase(base, over, a.paints)
	}
	t.noteMoves(n, a, over)
	a.stacks = does&computed.WillPaintApart != 0
	if held := does &^ computed.WillPaintApart; held != 0 {
		over = append(over, doing(held))
	}
	if slices.Equal(over, a.over) {
		return false
	}
	a.over = over
	restyle(n)
	return true
}

// customEnd is a custom property's value at one end of a move: none where it is unset.
type customEnd struct {
	computed.CustomEnd
	set, tainted bool
}

// customOf is the custom property name as s has it.
func customOf(name string, s *computed.Computed) customEnd {
	custom, set := s.Customs.Get(name)

	return customEnd{
		CustomEnd: computed.CustomEnd{Value: custom.Value, On: s},
		set:       set,
		tainted:   custom.Tainted,
	}
}

// on is e laid on under as how says, e itself where either is unset.
func (e customEnd) on(under customEnd, how computed.Composite) customEnd {
	if how == computed.ComposeReplace || !e.set || !under.set {
		return e
	}
	e.Under, e.How = &under.CustomEnd, how
	e.tainted = e.tainted || under.tainted

	return e
}

// customOverride is the value of the custom property name e of the way
// from one end to the other: interpolated as its registration's type,
// flipping halfway otherwise, false then.
func (t *Transitions) customOverride(name string, from, to customEnd, e float32) (override, bool) {
	nearer := from
	if e >= 0.5 {
		nearer = to
	}
	given := override{
		index:   -1,
		custom:  name,
		value:   nearer.Value,
		unset:   !nearer.set,
		refused: nearer.Refused,
		tainted: from.tainted || to.tainted,
	}
	if !from.set || !to.set {
		return given, false
	}
	value, moves := t.customMotion(name)(from.CustomEnd, to.CustomEnd, e)
	given.value = value

	return given, moves
}

// stack puts v, a value of an animation later in the list than those of
// list, after those of the same longhand (same), which it drops when it
// replaces them.
func stack[T interface{ composite() composite }](list []T, v T, same func(T) bool) []T {
	if v.composite().replaces() {
		list = slices.DeleteFunc(list, same)
	}
	return append(list, v)
}

// stackPaint is stack for a painted value.
func stackPaint(list []paintValue, v paintValue) []paintValue {
	return stack(list, v, func(q paintValue) bool { return q.index == v.index })
}

// paint is what tr gives its painted longhand at p.
func (tr *track) paint(p float32) paintValue {
	from, to, e := tr.at(p)

	return paintValue{
		index:  tr.index,
		from:   from.s,
		to:     to.s,
		e:      e,
		comp:   composite{from.op, to.op},
		ofFrom: from.of,
		ofTo:   to.of,
	}
}

func (p paintValue) composite() composite { return p.comp }

func (o override) composite() composite { return o.comp }

// at is the keyframes of the interval p falls in and how far along it,
// eased.
func (tr *track) at(p float32) (key, key, float32) {
	i := 0
	for i+2 < len(tr.keys) && tr.keys[i+1].at <= p {
		i++
	}
	from, to := tr.keys[i], tr.keys[i+1]
	if to.at <= from.at {
		return from, to, 1
	}
	return from, to, from.easing((p - from.at) / (to.at - from.at))
}

// activeDuration is how long an runs, all its iterations.
func (an *animation) activeDuration() float64 {
	if an.Duration <= 0 || an.Iterations <= 0 {
		return 0
	}
	return float64(an.Duration) * float64(an.Iterations)
}

func (an *animation) endless() bool { return math.IsInf(an.activeDuration(), 1) }

// standAtEnd has an stand where it ends, an endless one where its first round does: a picture of
// shapes does not move.
func (an *animation) standAtEnd() {
	an.atEnd = true
	if !an.endless() {
		an.elapsed = an.Delay + float32(an.activeDuration())
	}
}

// phaseNow is an's phase at its time now, from its delay.
func (an *animation) phaseNow() phase {
	local := float64(an.elapsed - an.Delay)
	switch {
	case an.off:
		return idle
	case an.atEnd && an.endless():
		return active
	case an.atEnd:
		return after
	case local < 0 || an.elapsed < 0:
		return before
	case local >= an.activeDuration():
		return after
	}
	return active
}

// countable is rounds, how many of its rounds an animation has made, or 1 where no number says how many:
// one of no time that repeats without end shows the end of its first round, as Chrome's.
func countable(rounds float64) float64 {
	if math.IsInf(rounds, 0) || math.IsNaN(rounds) {
		return 1
	}

	return rounds
}

// progress is an's iteration progress now, directed, as Web Animations
// works it out; false where it has no effect: in its delay or after its
// end without a fill.
func (an *animation) progress() (float32, bool) {
	if an.off {
		return 0, false
	}
	local := float64(an.elapsed - an.Delay)
	var overall float64
	switch an.phaseNow() {
	case before:
		if an.Fill != computed.FillBackwards && an.Fill != computed.FillBoth {
			return 0, false
		}
		if an.Duration > 0 {
			overall = max(local, 0) / float64(an.Duration)
		}
	case after:
		if an.Fill != computed.FillForwards && an.Fill != computed.FillBoth {
			return 0, false
		}
		overall = countable(float64(an.Iterations))
	case active:
		overall = countable(local / float64(an.Duration))
		if an.atEnd {
			overall = 1
		}
	case idle:
	}
	iteration, simple := math.Floor(overall), overall-math.Floor(overall)
	if simple == 0 && overall != 0 && (an.atEnd || an.phaseNow() == after) {
		simple, iteration = 1, iteration-1
	}
	odd := math.Mod(iteration, 2) == 1
	switch an.Direction {
	case computed.AnimateReverse:
		simple = 1 - simple
	case computed.AnimateAlternate:
		if odd {
			simple = 1 - simple
		}
	case computed.AnimateAlternateReverse:
		if !odd {
			simple = 1 - simple
		}
	case computed.AnimateNormal:
	}
	directed := float32(simple)
	if an.effect != nil {
		return an.effect(directed), true
	}

	return directed, true
}

// advance appends the events of an's move to where it is now, as CSS
// Animations has them: a program may have moved it back, or taken it off.
func (an *animation) advance(n *dom.Node, events []AnimationEvent) []AnimationEvent {
	now := an.phaseNow()
	ev := func(kind AnimationEventKind, elapsed float64) {
		events = append(events, AnimationEvent{Node: n, Name: an.Name, Kind: kind, Elapsed: float32(elapsed)})
	}
	first, last := min(max(float64(-an.Delay), 0), an.activeDuration()), an.activeDuration()
	iteration := 0.0
	if now == active {
		iteration = math.Floor(countable(float64(an.elapsed-an.Delay) / float64(an.Duration)))
	}

	switch was := an.phase; now {
	case active:
		switch {
		case was == after:
			ev(AnimationStart, last)
		case was != active:
			ev(AnimationStart, first)
		case iteration > an.iteration:
			ev(AnimationIteration, iteration*float64(an.Duration))
		case iteration < an.iteration:
			ev(AnimationIteration, (iteration+1)*float64(an.Duration))
		}
	case after:
		if was == idle || was == before {
			ev(AnimationStart, first)
		}
		if was != after {
			ev(AnimationEnd, last)
		}
	case before:
		if was == after {
			ev(AnimationStart, last)
		}
		if was == active || was == after {
			ev(AnimationEnd, first)
		}
	case idle:
		if was == before || was == active {
			ev(AnimationCancel, max(float64(an.elapsed), 0))
		}
	}
	an.phase, an.iteration = now, iteration

	return events
}

// running reports whether an still moves by itself: before its end, not
// paused and not a program's.
func (an *animation) running() bool {
	return !an.Paused && !an.taken && !an.atEnd && an.phaseNow() != after
}

// restyle flags n DirtyStyle, and its ancestors DirtyDescendant; a
// generated node's element, which styles it.
func restyle(n *dom.Node) {
	if dom.PseudoOf(n) != dom.NoPseudo {
		n = dom.ParentOf(n)
	}
	dom.Data(n).Dirty |= dom.DirtyStyle
	dom.MarkAbove(n)
}

// hiddenNode reports whether n or an element above it is display: none.
func hiddenNode(n *dom.Node) bool {
	for ; n != nil; n = dom.ParentOf(n) {
		if s := dom.Data(n).Style; s != nil && s.Display == computed.DisplayNone {
			return true
		}
	}
	return false
}

// live reports whether n is in the tree under the root: a generated node
// while its element keeps it.
func (t *Transitions) live(n *dom.Node) bool {
	if p := dom.PseudoOf(n); p != dom.NoPseudo {
		d := dom.Data(dom.ParentOf(n))
		if d.Before != n && d.After != n {
			return false
		}
	}
	return t.attached(n)
}
