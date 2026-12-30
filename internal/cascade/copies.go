package cascade

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// What a use shows is styled as a copy that stands alone, the use for its parent (dom.Copy), where the
// rules of the page may say something of the copy, or say something of what it is of. Any other use
// shows what it names as that stands.

// copying is what a Transitions keeps to give the uses of its page their copies.
type copying struct {
	// visited are the svgs that the pass under way found changed.
	visited []*dom.Node
	// known are the svgs that hold a use, with what its copies were worked out from.
	known map[*dom.Node][]lender
	// at is dom.DrawingsAt when they were last gone through.
	at [2]uint64
	// passes counts the passes that gave copies.
	passes uint64
	// originals are what the copies are of.
	originals map[*dom.Node]*original
}

// lender is what a use named when it was given its copy, and the version of that then.
type lender struct {
	use, from *dom.Node
	version   uint64
}

// original is an element that uses show, set apart to be styled.
type original struct {
	version uint64
	apart   *dom.Node
	of      map[*dom.Node]*dom.Node
	// reached is whether a rule may say something of it, as asked in the pass numbered askedIn.
	reached bool
	askedIn uint64
	// made are the last copies of it, of the pass numbered madeIn, which uses of one look share.
	made   []*dom.Copy
	madeIn uint64
	// last is the last of them that another svg shows, under the style lastUnder, nil for none.
	last      *dom.Copy
	lastUnder *computed.Computed
	// lastReads is whether it reads a unit of the viewport.
	lastReads bool
}

// fewLooks is how many copies of an element are looked at for one that another use can share.
const fewLooks = 8

func (c *copying) visit(svg *dom.Node) { c.visited = append(c.visited, svg) }

// copyUses gives the uses their copies, once the page is styled.
func (t *Transitions) copyUses() {
	c := &t.copying
	visited := c.visited
	c.visited = nil
	if at := dom.DrawingsAt(); at != c.at {
		c.forgetGone(t)
		for svg, lent := range c.known {
			if slices.ContainsFunc(lent, lender.isOutdated) {
				visited = append(visited, svg)
			}
		}
	}

	w := &copier{t: t, styles: map[*dom.Node]*computed.Computed{}}
	for _, svg := range visited {
		w.copyIn(svg)
	}
	w.close()
	for _, svg := range visited {
		c.note(svg)
	}
	c.at = dom.DrawingsAt()
}

// forgetGone drops what is of an element that left the page.
func (c *copying) forgetGone(t *Transitions) {
	for svg := range c.known {
		if !t.attached(svg) {
			delete(c.known, svg)
		}
	}
	for from := range c.originals {
		if !t.attached(from) {
			delete(c.originals, from)
		}
	}
}

func (l lender) isOutdated() bool {
	from := dom.UsedBy(l.use)

	return from != l.from || from != nil && dom.VersionOf(from) != l.version
}

// note keeps what the uses of svg name now, and the uses in that, to the end.
func (c *copying) note(svg *dom.Node) {
	lent := lendersIn(nil, svg)
	if len(lent) == 0 {
		delete(c.known, svg)

		return
	}
	if c.known == nil {
		c.known = map[*dom.Node][]lender{}
	}
	c.known[svg] = lent
}

func lendersIn(lent []lender, n *dom.Node) []lender {
	for use := range dom.Uses(n) {
		if slices.ContainsFunc(lent, func(l lender) bool { return l.use == use }) {
			continue
		}
		from := dom.UsedBy(use)
		l := lender{use: use, from: from}
		if from != nil {
			l.version = dom.VersionOf(from)
		}
		lent = append(lent, l)
		if from != nil {
			lent = lendersIn(lent, from)
		}
	}

	return lent
}

// copier works out the copies of one pass.
type copier struct {
	t        *Transitions
	r        *restyler
	reaching []*subjects
	above    *ancestors
	// styles are those of the uses in svgs whose shapes have none, and of what stands round them.
	styles map[*dom.Node]*computed.Computed
	// viewport is set once a style read a unit of the viewport.
	viewport bool
	end      func()
}

func (w *copier) open() {
	if w.r != nil {
		return
	}
	w.r = w.t.apart(probing{off: w.t.off, env: &w.t.env, vars: &w.t.vars})
	w.r.drawing = 1
	w.above = &ancestors{}
	w.reaching = w.r.sayingOfShapes()
	w.end = selectors.BeginRestyle()
	w.t.copying.passes++
}

func (w *copier) close() {
	if w.r == nil {
		return
	}
	w.r.dropAncestors()
	w.end()
}

// copyIn gives the uses in svg their copies.
func (w *copier) copyIn(svg *dom.Node) {
	st := dom.Data(svg).Style
	if st == nil || st.Display == computed.DisplayNone || !w.t.attached(svg) {
		forgetCopies(svg)

		return
	}

	moved := false
	for use := range dom.Uses(svg) {
		w.open()
		from := dom.UsedBy(use)
		if from == nil || !w.isRuled(from, svg, nil) {
			moved = dom.SetCopy(use, nil) || moved
			continue
		}

		w.viewport = false
		moved = dom.SetCopy(use, w.copyFor(use, from)) || moved
		if w.viewport {
			w.t.env.viewportReaders[svg] = true
		}
	}
	if moved {
		dom.MarkAbove(svg)
	}
}

// forgetCopies takes from the uses in svg, which shows nowhere, their copies.
func forgetCopies(svg *dom.Node) {
	for use := range dom.Uses(svg) {
		dom.SetCopy(use, nil)
	}
}

// isRuled reports whether a rule may say something of from as a copy, or of what the uses in it show;
// or says something of one of them where it stands in svg, which is not to be said of the copy. asked
// are the elements this was asked of on the way there.
func (w *copier) isRuled(from, svg *dom.Node, asked []*dom.Node) bool {
	if slices.Contains(asked, from) {
		return false
	}
	o := w.original(from)
	if o.askedIn != w.t.copying.passes {
		o.askedIn, o.reached = w.t.copying.passes, w.reachesApart(o.apart)
	}
	if o.reached || dom.IsIn(from, svg) && dom.IsSaidOf(from) {
		return true
	}

	asked = append(asked, from)
	for use := range dom.Uses(from) {
		if shown := dom.UsedBy(use); shown != nil && w.isRuled(shown, svg, asked) {
			return true
		}
	}

	return false
}

func (w *copier) reachesApart(alone *dom.Node) bool {
	reached := slices.ContainsFunc(w.reaching, func(s *subjects) bool { return s.holds(alone, w.above) })

	return reached || reachesUnder(alone, w.reaching, w.above)
}

func (w *copier) original(from *dom.Node) *original {
	c := &w.t.copying
	version := dom.VersionOf(from)
	if o := c.originals[from]; o != nil && o.version == version {
		return o
	}
	if c.originals == nil {
		c.originals = map[*dom.Node]*original{}
	}

	o := &original{version: version}
	o.apart, o.of = dom.Apart(from)
	c.originals[from] = o

	return o
}

// copyFor is the copy of from that use shows. Most icons of a page are under the same style as the one
// before, and take its copy.
func (w *copier) copyFor(use, from *dom.Node) *dom.Copy {
	st, own := dom.Data(use).Style, true
	if st == nil {
		st, own = w.compute(use, w.styleOf(dom.ParentOf(use))), false
	}

	o := w.original(from)
	alike := !dom.SameDrawing(use, from) && !dom.ShowsMore(from)
	if alike && o.last != nil && o.madeIn == w.t.copying.passes && o.lastUnder.Equal(st) {
		if !own {
			w.r.spare = st
		}
		w.viewport = o.lastReads

		return o.last
	}

	made := w.copyOf(use, from, st, nil)
	if alike {
		o.last, o.lastUnder, o.lastReads = made, st, w.viewport
	}

	return made
}

// styleOf is the style of n, which an svg holds: one of its own where the shapes of that have styles.
func (w *copier) styleOf(n *dom.Node) *computed.Computed {
	if st := dom.Data(n).Style; st != nil {
		return st
	}
	if st := w.styles[n]; st != nil {
		return st
	}

	st := w.compute(n, w.styleOf(dom.ParentOf(n)))
	w.styles[n] = st

	return st
}

// compute is the style of n where it stands in the page, under parent.
func (w *copier) compute(n *dom.Node, parent *computed.Computed) *computed.Computed {
	w.r.dropAncestors()

	return w.r.compute(n, parent, w.t.rem())
}

// copyOf is the copy of from that use shows, styled st. in are the uses it stands in, each in what the
// one before it shows.
func (w *copier) copyOf(use, from *dom.Node, st *computed.Computed, in []*dom.Node) *dom.Copy {
	in = append(in, use)
	round := slices.ContainsFunc(in, func(u *dom.Node) bool { return dom.IsIn(u, from) })
	if round || len(in) > maxUses {
		return &dom.Copy{}
	}

	o := w.original(from)
	made := &dom.Copy{From: from, Said: map[*dom.Node]string{}, Held: map[*dom.Node]*dom.Copy{}}
	if !dom.SameDrawing(in[0], from) {
		made.Version = o.version
	}
	w.style(o.apart, st, func(n *dom.Node, st *computed.Computed, said string) {
		n = o.of[n]
		if said != "" {
			made.Said[n] = said
		}
		if !dom.IsUse(n) {
			return
		}
		if shown := dom.UsedBy(n); shown != nil {
			made.Held[n] = w.copyOf(n, shown, st, in)
		}
	})

	return o.shared(made, w.t.copying.passes)
}

// shared is made, or one like it that another use of the pass has.
func (o *original) shared(made *dom.Copy, pass uint64) *dom.Copy {
	if o.madeIn != pass {
		o.made, o.madeIn = nil, pass
		o.last, o.lastUnder = nil, nil
	}
	for _, had := range o.made {
		if had.Same(made) {
			return had
		}
	}
	if len(o.made) == fewLooks {
		o.made = slices.Delete(o.made, 0, 1)
	}
	o.made = append(o.made, made)

	return made
}

// maxUses is how deep a use may stand in what others show.
const maxUses = 32

// style works out the styles of n and of what it holds, under parent, and has each told with what the
// rules say of it.
func (w *copier) style(n *dom.Node, parent *computed.Computed,
	tell func(n *dom.Node, st *computed.Computed, said string)) {
	w.r.m.anc = w.above
	st := w.r.compute(n, parent, w.t.rem())
	said := computed.ShapeText(st, w.r.shape&^w.moving(st))
	w.viewport = w.viewport || w.t.env.viewportReaders[n]
	w.t.env.forget(n)
	tell(n, st, said)

	w.above.push(n)
	for c := range dom.ChildrenOf(n) {
		w.style(c, st, tell)
	}
	w.above.pop()
	w.r.spare = st
}

// moving are the properties that the animations of st leave set at their end: a copy does not run them,
// and has what it would without a rule for those.
func (w *copier) moving(st *computed.Computed) computed.ShapeSet {
	var set computed.ShapeSet
	for _, an := range st.Animations {
		stays := an.Fill == computed.FillForwards || an.Fill == computed.FillBoth ||
			math.IsInf(float64(an.Iterations), 1)
		frames := w.t.keyframes(an.Name)
		if frames == nil || an.Paused || !stays {
			continue
		}
		for _, frame := range frames.Frames() {
			set |= shapesIn(frame.Declarations())
		}
	}

	return set
}

func shapesIn(declarations []rules.Declaration) computed.ShapeSet {
	var set computed.ShapeSet
	for _, d := range declarations {
		names := []string{d.Name()}
		if long, several := properties.SetAtOnce(d.Name()); several {
			names = long
		}
		for i, name := range computed.ShapeProperties {
			if slices.Contains(names, name) {
				set |= 1 << i
			}
		}
	}

	return set
}
