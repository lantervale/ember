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
	// pass is the number of the pass that the rest is of.
	pass uint64
	// reached is whether a rule may say something of it.
	reached bool
	// made are the last copies of it, for the uses under the same style to share.
	made []look
}

// look is a copy of an element, as it is under a style.
type look struct {
	under *computed.Computed
	copy  *dom.Copy
	// viewport is whether it reads a unit of the viewport.
	viewport bool
}

const (
	// fewLooks is how many copies of an element are kept for other uses.
	fewLooks = 8
	// manyCopied is how many elements a pass copies. Uses of uses may ask for more than there is time
	// for: those past it show what they name as that stands.
	manyCopied = 50_000
	// deepUses is how deep a use may stand in what others show, to be shown a copy.
	deepUses = 1_000
)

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
	lent, more := lendersOf(svg)
	if more {
		lent = lendersIn(nil, svg, map[*dom.Node]bool{})
	}
	if len(lent) == 0 {
		delete(c.known, svg)

		return
	}
	if c.known == nil {
		c.known = map[*dom.Node][]lender{}
	}
	c.known[svg] = lent
}

// lendersOf is what the uses in svg name, and whether that holds uses too.
func lendersOf(svg *dom.Node) ([]lender, bool) {
	var lent []lender
	more := false
	for use := range dom.Uses(svg) {
		l := lenderOf(use)
		lent = append(lent, l)
		more = more || l.from != nil && dom.ShowsMore(l.from)
	}

	return lent, more
}

func lenderOf(use *dom.Node) lender {
	l := lender{use: use, from: dom.UsedBy(use)}
	if l.from != nil {
		l.version = dom.VersionOf(l.from)
	}

	return l
}

// lendersIn adds to lent what the uses that n is or holds name, but for those in seen.
func lendersIn(lent []lender, n *dom.Node, seen map[*dom.Node]bool) []lender {
	for use := range dom.Uses(n) {
		if seen[use] {
			continue
		}
		seen[use] = true
		l := lenderOf(use)
		lent = append(lent, l)
		if l.from != nil {
			lent = lendersIn(lent, l.from, seen)
		}
	}

	return lent
}

// copier works out the copies of one pass.
type copier struct {
	t        *Transitions
	r        *restyler
	reaching []*subjects
	// above are those of the element being styled, and around those of the one asked for a rule.
	above, around *ancestors
	// styles are those of the uses in svgs whose shapes have none, and of what stands round them.
	styles map[*dom.Node]*computed.Computed
	// viewport is set once a style read a unit of the viewport.
	viewport bool
	// copied counts the elements copied, and spent is set once a use asked for more than there may be.
	copied int
	spent  bool
	// round is set once a use came round to what it stands in, whose copy is not another use's.
	round bool
	end   func()
}

func (w *copier) open() {
	if w.r != nil {
		return
	}
	w.r = w.t.apart(probing{off: w.t.off, env: &w.t.env, vars: &w.t.vars})
	w.r.drawing = 1
	w.above, w.around = &ancestors{}, &ancestors{}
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
	for _, o := range w.t.copying.originals {
		o.made = nil
	}
}

// copyIn gives the uses in svg their copies.
func (w *copier) copyIn(svg *dom.Node) {
	st := dom.Data(svg).Style
	if st == nil || st.Display == computed.DisplayNone || !w.t.attached(svg) {
		forgetCopies(svg)

		return
	}

	moved := false
	asked := &ruling{svg: svg}
	for use := range dom.Uses(svg) {
		w.open()
		from := dom.UsedBy(use)
		if from == nil || !w.isRuled(from, asked) {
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

// ruling is what isRuled was asked for the uses of svg, with its answers.
type ruling struct {
	svg  *dom.Node
	told map[*dom.Node]bool
}

// isRuled reports whether a rule may say something of from as a copy, or of what the uses in it show;
// or says something of one of them where it stands in the svg, which is not to be said of the copy.
func (w *copier) isRuled(from *dom.Node, asked *ruling) bool {
	if ruled, told := asked.told[from]; told {
		return ruled
	}
	if !dom.ShowsMore(from) {
		return w.hasRule(from, asked.svg)
	}

	if asked.told == nil {
		asked.told = map[*dom.Node]bool{}
	}
	seen := map[*dom.Node]bool{}
	ruled := w.findsRule(from, asked, seen)
	if !ruled {
		// None of those gone through on the way has one either.
		for n := range seen {
			asked.told[n] = false
		}
	}

	return ruled
}

// hasRule is isRuled for from alone.
func (w *copier) hasRule(from, svg *dom.Node) bool {
	return w.original(from).reached || dom.IsWithin(from, svg) && dom.IsSaidOf(from)
}

// findsRule looks for a rule in from and in what the uses in it show, but for what is in seen. It tells
// asked of each element on the way to one.
func (w *copier) findsRule(from *dom.Node, asked *ruling, seen map[*dom.Node]bool) bool {
	if ruled, told := asked.told[from]; told {
		return ruled
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	if w.hasRule(from, asked.svg) {
		return true
	}
	for use := range dom.Uses(from) {
		if shown := dom.UsedBy(use); shown != nil && w.findsRule(shown, asked, seen) {
			asked.told[from] = true

			return true
		}
	}

	return false
}

func (w *copier) reachesApart(alone *dom.Node) bool {
	reached := slices.ContainsFunc(w.reaching, func(s *subjects) bool { return s.holds(alone, w.around) })

	return reached || reachesUnder(alone, w.reaching, w.around)
}

// original is from set apart, as it is in this pass.
func (w *copier) original(from *dom.Node) *original {
	c := &w.t.copying
	o := c.originals[from]
	if version := dom.EditionOf(from); o == nil || o.version != version {
		if c.originals == nil {
			c.originals = map[*dom.Node]*original{}
		}
		o = &original{version: version}
		o.apart, o.of = dom.Apart(from)
		c.originals[from] = o
	}
	if o.pass != c.passes {
		o.pass, o.made = c.passes, nil
		o.reached = w.reachesApart(o.apart)
	}

	return o
}

// copyFor is the copy of from that use shows, nil where the pass has copied enough.
func (w *copier) copyFor(use, from *dom.Node) *dom.Copy {
	if w.spent {
		return nil
	}
	st, own := dom.Data(use).Style, true
	if st == nil {
		st, own = w.compute(use, w.styleOf(dom.ParentOf(use))), false
	}

	made, kept := w.copyOf(use, from, st, nil)
	if !own && !kept {
		w.r.spare = st
	}
	if w.spent {
		return nil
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

// copyOf is the copy of from that use shows, styled st, and whether st is kept with it. in are the uses
// it stands in, each in what the one before it shows.
func (w *copier) copyOf(use, from *dom.Node, st *computed.Computed, in []*dom.Node) (*dom.Copy, bool) {
	in = append(in, use)
	if slices.ContainsFunc(in, func(u *dom.Node) bool { return dom.IsWithin(u, from) }) {
		w.round = true

		return &dom.Copy{}, false
	}

	o := w.original(from)
	// Most uses are under the same style as one before, and take its copy.
	for _, had := range o.made {
		if had.under.Equal(st) {
			w.viewport = w.viewport || had.viewport

			return had.copy, false
		}
	}
	w.spent = w.spent || w.copied > manyCopied || len(in) > deepUses
	if w.spent {
		return &dom.Copy{}, false
	}

	round, viewport := w.round, w.viewport
	w.round, w.viewport = false, false
	made := w.newCopy(o, st, in)
	keeps := !w.round && !w.spent
	if keeps {
		o.keep(look{under: st, copy: made, viewport: w.viewport})
	}
	w.round, w.viewport = w.round || round, w.viewport || viewport

	return made, keeps
}

func (w *copier) newCopy(o *original, st *computed.Computed, in []*dom.Node) *dom.Copy {
	made := dom.NewCopy(o.of[o.apart], o.version)
	w.style(o.apart, st, func(n *dom.Node, st *computed.Computed, said string) bool {
		n = o.of[n]
		if said != "" {
			made.Say(n, said)
		}
		if !dom.IsUse(n) {
			return false
		}
		shown := dom.UsedBy(n)
		if shown == nil {
			return false
		}
		held, kept := w.copyOf(n, shown, st, in)
		made.Hold(n, held)

		return kept
	})

	return made
}

// keep has l among the last looks of o, with the copy of one that is the same.
func (o *original) keep(l look) {
	for _, had := range o.made {
		if had.copy.Same(l.copy) {
			l.copy = had.copy
		}
	}
	if len(o.made) == fewLooks {
		o.made = slices.Delete(o.made, 0, 1)
	}
	o.made = append(o.made, l)
}

// style works out the styles of n and of what it holds, under parent, and has each told with what the
// rules say of it. tell reports whether it keeps the style.
func (w *copier) style(n *dom.Node, parent *computed.Computed,
	tell func(n *dom.Node, st *computed.Computed, said string) bool) {
	w.copied++
	w.r.m.anc = w.above
	st := w.r.compute(n, parent, w.t.rem())
	said := computed.ShapeText(st, w.r.shape&^w.moving(st))
	w.viewport = w.viewport || w.t.env.viewportReaders[n]
	w.t.env.forget(n)
	kept := tell(n, st, said)

	w.above.push(n)
	for c := range dom.ChildrenOf(n) {
		w.style(c, st, tell)
	}
	w.above.pop()
	if !kept {
		w.r.spare = st
	}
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
