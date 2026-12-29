package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// Subject is what a query asks of the container a: its content box,
// on the axes it answers once laid out, and its custom properties.
func (m *measures) Subject(a *dom.Node) *conditions.Subject {
	st := dom.Data(a).Style
	s := conditions.ContainerSubject(a, st, m)
	if st.ContainerScrollState {
		s.Scrolled(m.scrollOf(a))
	}
	if size, ok := m.size(a); ok {
		s.Sized(size[0], size[1], conditions.AxesOf(st.ContainerType))
	}

	return s
}

func (m *measures) size(a *dom.Node) ([2]float32, bool) {
	if m == nil {
		return [2]float32{}, false
	}
	s, ok := m.sizes[a]
	return s, ok
}

// UnitsAt are what lengths stand for on the styled element a: its font's
// units, the root's, the viewport's and its own containers'.
func (m *measures) UnitsAt(a *dom.Node) *values.Units {
	st := dom.Data(a).Style
	u := &values.Units{Em: float64(st.Font.Size), Rem: float64(st.Font.Size)}
	root := st
	if r := m.rootStyle(); r != nil {
		root = r
		u.Rem = float64(r.Font.Size)
	}
	for i, s := range []*computed.Computed{st, root} {
		in := m.fontUnits(s.Font)
		line := in.Line
		switch lh := s.LineHeight; {
		case lh.Normal:
		case lh.Factor != 0:
			line = lh.Factor * s.Font.Size
		default:
			line = lh.Px
		}
		at := values.RelUnit(i) * values.UnitRex
		u.Rel[at+values.UnitEx] = float64(in.Ex)
		u.Rel[at+values.UnitCh] = float64(in.Ch)
		u.Rel[at+values.UnitCap] = float64(in.Cap)
		u.Rel[at+values.UnitIc] = float64(in.Ic)
		u.Rel[at+values.UnitLh] = float64(line)
	}
	w, h := m.viewport(a)
	u.Rel[values.UnitVw], u.Rel[values.UnitVh] = float64(w)/100, float64(h)/100
	u.Rel[values.UnitVmin], u.Rel[values.UnitVmax] = float64(min(w, h))/100, float64(max(w, h))/100
	u.Rel[values.UnitVi], u.Rel[values.UnitVb] = u.Rel[values.UnitVw], u.Rel[values.UnitVh]
	for unit := values.UnitCqw; unit < values.RelUnits; unit++ {
		u.Rel[unit] = float64(m.containerUnit(a, false, unit)) / 100
	}
	return u
}

// containerUnit is what a hundred of the container unit u stand for on
// the element e, or its pseudo-element when self: the content box of the
// nearest container above it that answers on u's axis, or the viewport's
// with none laid out. Each container passed is noted as read.
func (m *measures) containerUnit(e *dom.Node, self bool, u values.RelUnit) float32 {
	if u == values.UnitCqmin || u == values.UnitCqmax {
		w, h := m.containerUnit(e, self, values.UnitCqw), m.containerUnit(e, self, values.UnitCqh)
		if u == values.UnitCqmin {
			return min(w, h)
		}
		return max(w, h)
	}
	if m != nil {
		m.apartRead = true
	}
	axis, at := conditions.InlineAxis, 0
	if u == values.UnitCqh {
		axis, at = conditions.BlockAxis, 1
	}
	a := e
	if !self && a != nil {
		a = dom.ParentOf(a)
	}
	for ; a != nil && m != nil; a = dom.ParentOf(a) {
		st := dom.Data(a).Style
		if st == nil || conditions.AxesOf(st.ContainerType)&axis == 0 {
			continue
		}
		if m.read == nil {
			m.read = map[*dom.Node]bool{}
		}
		m.read[a] = true
		if s, ok := m.sizes[a]; ok {
			return s[at]
		}
	}
	if m != nil {
		m.used |= 1 << values.UnitVw
		m.readViewport(e)
	}
	w, h := m.viewport(e)
	return [2]float32{w, h}[at]
}

// contain notes n, a styled element, as a container whose size Requery
// asks for.
func (m *measures) contain(n *dom.Node) {
	if m.containers == nil {
		m.containers = map[*dom.Node]bool{}
	}
	m.containers[n] = true
}

// queries are the @container rules of sheets, each once.
func containerQueries(sheets []*rules.Sheet) []*conditions.ContainerRule {
	var out []*conditions.ContainerRule
	for _, s := range sheets {
		for i := range s.Rules {
			for _, c := range s.Rules[i].Containers() {
				if !slices.Contains(out, c) {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

// Requery tells the cascade the content box of each container, as size
// reports it after a layout (false for one laid out with no box of a
// size: an inline box, a table, no box at all), and reports whether that
// changes the answer of some @container rule's condition or what a
// container unit stands for under one: the caller then lays out again
// after the next Compute, which restyles what the moved rules key under
// those containers. A container whose size changed nothing costs only
// its conditions.
func (t *Transitions) Requery(size func(n *dom.Node) (w, h float32, ok bool)) bool {
	env := &t.env
	var viewport [2]float32
	viewport[0], viewport[1] = env.viewport(nil)
	moved := viewport != t.queried && slices.ContainsFunc(t.queries, conditions.ReadsViewport)
	t.queried = viewport
	changed := false
	for n := range env.containers {
		st := dom.Data(n).Style
		if st == nil || st.ContainerType == computed.ContainerNormal && !st.ContainerScrollState || !t.attached(n) {
			delete(env.containers, n)
			delete(env.sizes, n)
			delete(env.read, n)
			delete(env.scroll, n)
			continue
		}
		if st.ContainerType == computed.ContainerNormal {
			continue
		}
		w, h, ok := size(n)
		old, had := env.sizes[n]
		now := [2]float32{w, h}
		if ok == had && (!ok || old == now) && !moved {
			continue
		}
		t.touch()
		before := env.Subject(n)
		if ok {
			if env.sizes == nil {
				env.sizes = map[*dom.Node][2]float32{}
			}
			env.sizes[n] = now
		} else {
			delete(env.sizes, n)
		}
		if t.requery(n, before, moved || env.read[n]) {
			changed = true
		}
	}
	return changed
}

// requery has the next Compute restyle what the container n holds that
// its answers moving from before can change, and reports whether they
// moved: the elements the selectors of the rules under the moved
// @container rules key, as a sheet added restyles what its rules key;
// everything under n where deep is set (a unit of n was read, the
// viewport moved) or such a selector has no key.
func (t *Transitions) requery(n *dom.Node, before *conditions.Subject, deep bool) bool {
	moved := t.movedRules(before, t.env.Subject(n))
	if !deep && len(moved) == 0 {
		return false
	}

	restyle(n)
	if r, ok := t.movedReach(moved); !deep && ok {
		invalidate(n, []reach{r})
		return true
	}
	if t.env.requery == nil {
		t.env.requery = map[*dom.Node]bool{}
	}
	t.env.requery[n] = true

	return true
}

// movedRules are the sheets' @container rules a condition of which
// answers otherwise for after than for before.
func (t *Transitions) movedRules(before, after *conditions.Subject) []*conditions.ContainerRule {
	var moved []*conditions.ContainerRule
	for _, q := range t.queries {
		if conditions.AnswersMoved(q, before, after) {
			moved = append(moved, q)
		}
	}
	return moved
}

// movedReach is what the rules under the @container rules moved can
// restyle, keyed by their subjects alone: the walk starts at the
// container, so a key above it or before it would never be met. False
// when a subject has no key.
func (t *Transitions) movedReach(moved []*conditions.ContainerRule) (reach, bool) {
	var r reach
	for _, s := range t.all {
		for i := range s.Rules {
			rule := &s.Rules[i]
			if !under(rule, moved) {
				continue
			}
			for _, sel := range rule.Selectors() {
				if !r.keyedBySubject(sel) {
					return reach{}, false
				}
			}
		}
	}
	return r, true
}

// under reports whether rule stands in one of the @container rules moved.
func under(rule *rules.SheetRule, moved []*conditions.ContainerRule) bool {
	return slices.ContainsFunc(rule.Containers(), func(q *conditions.ContainerRule) bool {
		return slices.Contains(moved, q)
	})
}

// scrollOf is a's scroll state as the last layout or scroll left it.
func (m *measures) scrollOf(a *dom.Node) conditions.ScrollState {
	if m == nil {
		return conditions.ScrollState{}
	}
	return m.scroll[a]
}

// RequeryScroll tells the cascade the scroll state of each scroll-state
// container, as state reports it after a layout or a scroll, and reports
// whether that changes the answer of some @container rule's condition:
// the caller then styles and lays out again.
func (t *Transitions) RequeryScroll(state func(n *dom.Node) conditions.ScrollState) bool {
	env := &t.env
	changed := false
	for n := range env.containers {
		st := dom.Data(n).Style
		if st == nil || !st.ContainerScrollState || !t.attached(n) {
			delete(env.scroll, n)
			continue
		}
		now := state(n)
		if old, had := env.scroll[n]; had && old == now {
			continue
		}
		t.touch()
		before := env.Subject(n)
		if env.scroll == nil {
			env.scroll = map[*dom.Node]conditions.ScrollState{}
		}
		env.scroll[n] = now
		if t.requery(n, before, false) {
			changed = true
		}
	}
	return changed
}
