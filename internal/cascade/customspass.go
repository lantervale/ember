package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// inheritance is what changed, of what an element's children take from
// it, when its style was worked out again.
type inheritance int

const (
	// inheritsSame: nothing they take changed.
	inheritsSame inheritance = iota
	// inheritsCustoms: its custom properties alone changed.
	inheritsCustoms
	// inheritsAll: an inherited property changed, or a shorthand some
	// declaration inherits explicitly.
	inheritsAll
)

// customsChange is custom properties an element passed down in place of
// others, and nothing else: a child whose values read none of the names
// changed, and that sets none of its own, takes its old style with the
// new ones (recustomed) rather than being worked out again. On a page of
// design tokens a media flip that moves a few on the root restyled every
// element for them; now the elements reading them.
type customsChange struct {
	was, now computed.Customs
	// from is the identity of what the children started from under was:
	// was itself, or the registry's copy of it with a property reset.
	from *computed.Identity
	// names are those whose value differs between the two, worked out
	// when first asked.
	names map[string]bool
	named bool
}

// changed reports whether one of reads, sorted, names a custom property
// the change moved.
func (c *customsChange) changed(reads []string) bool {
	if !c.named {
		c.named = true
		c.names = movedNames(c.was, c.now)
	}

	return slices.ContainsFunc(reads, func(name string) bool { return c.names[name] })
}

// movedNames are the custom properties whose value or taint differs
// between was and now, those one alone holds included.
func movedNames(was, now computed.Customs) map[string]bool {
	names := map[string]bool{}
	for name, value := range was.All() {
		other, has := now.Get(name)
		if !has || !computed.SameCustom(value.Value, other.Value) || value.Tainted != other.Tainted {
			names[name] = true
		}
	}
	for name := range now.Names() {
		if _, has := was.Get(name); !has {
			names[name] = true
		}
	}

	return names
}

// inheritedChange is what changed, of what an element's children take
// from it, from a to b.
func (r *restyler) inheritedChange(a, b *computed.Computed) inheritance {
	switch {
	case explicitInherit(r.sheets):
		r.restyles.Why.Explicit++
	case a.Text != b.Text && !a.Text.Equal(b.Text):
		r.restyles.Why.Text++
	case (a.CurrentColor^b.CurrentColor)&inheritedCurrent != 0:
		r.restyles.Why.Color++
	case r.explicitlyInheritedChanged(a, b):
		r.restyles.Why.Longhand++
	case a.OverflowPropagated != b.OverflowPropagated || !a.HighlightsEqual(b):
		r.restyles.Why.Look++
	case !a.Customs.Equal(b.Customs):
		return inheritsCustoms
	default:
		return inheritsSame
	}

	return inheritsAll
}

// passed is what an element restyled from old to next passes its
// children as the one change: its custom properties, nil when more or
// nothing changed, or when a container rule reads style, whose answer
// the elements under a container take from its custom properties.
func (r *restyler) passed(old, next *computed.Computed, change inheritance) *customsChange {
	if change != inheritsCustoms || old == nil || r.stylesQueried {
		return nil
	}

	return &customsChange{was: old.Customs, now: next.Customs, from: r.inheritedOf(old).Identity()}
}

// byCustomsAlone reports whether an element forced by its parent, not
// deep, not for itself, is visited for a change of custom properties
// alone, which it may take its old style with.
func (r *restyler) byCustomsAlone(force, deep, own bool) bool {
	return force && !deep && !own && r.recustom != nil
}

// passingDown visits an element's children (visit) with the change of
// custom properties alone it passed them, unless more forces them: a
// deep restyle, children that changed, a details opened or closed. It
// gives what visit gave.
func (r *restyler) passingDown(passed *customsChange, deep, kidsChanged, slotted bool, visit func() bool) bool {
	recustom := r.recustom
	r.recustom = nil
	if passed != nil && !deep && !kidsChanged && !slotted {
		r.recustom = passed
	}
	below := visit()
	r.recustom = recustom

	return below
}

// recustomed is the style of n, of style old under a parent of style
// parent, when the parent passed its children a change of custom
// properties alone (recustom) that old can take as it stands: the
// element set none of its own, as its map is its parent's old one, and
// its values read none of the names changed. nil where it must be worked
// out again. The custom properties taken are what the element would
// start from (inheritedOf): its parent's, but for a registered property
// that does not inherit, reset. The elements alike, of one old style
// under one parent, take one style.
func (r *restyler) recustomed(old, parent *computed.Computed) *computed.Computed {
	change := r.recustom
	if change == nil || old == nil {
		return nil
	}
	if id := old.Customs.Identity(); id != change.was.Identity() && id != change.from {
		r.restyles.Missed.Map++
		return nil
	}
	if change.changed(old.Reads) {
		r.restyles.Missed.Reads++
		return nil
	}
	key := recloneKey{old: old, parent: parent.Customs.Identity()}
	if taken := r.reclones[key]; taken != nil {
		return taken
	}
	taken := old.WithCustoms(r.inheritedOf(parent))
	if r.reclones == nil {
		r.reclones = map[recloneKey]*computed.Computed{}
	}
	r.reclones[key] = taken

	return taken
}

// recloneKey names a style taken for the pass: the old style it stands
// for, under a parent of these custom properties.
type recloneKey struct {
	old    *computed.Computed
	parent *computed.Identity
}

// inheritedOf is the custom properties an element under parent starts
// from (ctx.customs): the parent's, those registered as not inheriting
// at their initial value.
func (r *restyler) inheritedOf(parent *computed.Computed) computed.Customs {
	if r.env.props == nil {
		return parent.Customs
	}

	return r.env.props.InheritedCustoms(parent.Customs, false)
}

// Restyles counts, for one Compute, why the elements were worked out:
// for themselves (a change of theirs, a selector reaching them), for a
// deep restyle above them, for an inherited change of their parent's,
// or for a change of custom properties alone, those that took their
// old style (Taken) and those worked out since they read a name moved
// or set one (Customs).
type Restyles struct {
	Own, Deep, Inherited, Customs, Taken int
	// Why counts the parents whose change had their whole subtree worked
	// out: a sheet with inherit on a property ui can't read so (Explicit),
	// their text properties (Text), their colour (Color), a property some
	// declaration inherits (Longhand), their overflow or highlights (Look).
	Why struct{ Explicit, Text, Color, Longhand, Look int }
	// Missed counts the elements the pass could not take: their map was
	// not their parent's (Map), their values read a name moved (Reads).
	Missed struct{ Map, Reads int }
}

func (c *Restyles) count(own, deep, customs bool) {
	switch {
	case own:
		c.Own++
	case deep:
		c.Deep++
	case customs:
		c.Customs++
	default:
		c.Inherited++
	}
}

// retook has n take the style taken (recustomed) as a restyle would have
// it take one worked out: shown, its container noted, its
// pseudo-elements worked out again under it, which read the custom
// properties too.
func (r *restyler) retook(n *dom.Node, data *dom.Pipeline, taken *computed.Computed, rem float32) {
	*r.retaken++
	r.restyles.Customs--
	r.restyles.Taken++
	old := data.Style
	data.Style = taken
	if taken.ContainerType != computed.ContainerNormal || taken.ContainerScrollState {
		r.env.contain(n)
	}
	if r.changed != nil {
		r.changed(n, old, taken)
	} else {
		data.Shown = taken
	}
	r.generate(n, data, rem)
}
