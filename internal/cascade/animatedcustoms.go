package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// The custom properties an element's animations set are read as they stand at
// each moment, by its declarations, its keyframes and its children, whatever
// the animations' order, as in Chrome. One that is not registered never moves
// between two values: it stands as the keyframe's own declaration, worked out
// with the element's others, so a chain or a cycle is one as anywhere else. A
// registered one has a value between two keyframes', which the others read.

// settlePasses is how many times the keyframes are worked out again for one
// Compute: an element's, then those reading what it set, then its children's.
// One left out by it follows at the next Compute.
const settlePasses = 8

// settle works the animations out and restyles what they set, again while that
// gave an element whose keyframes set or read a custom property another style.
func (t *Transitions) settle(restyle func()) {
	for range settlePasses {
		if !t.animate() {
			return
		}
		restyle()
		if !t.unsettled() {
			return
		}
	}
}

// unsettled reports whether an element restyled since its keyframes were worked
// out may have others now.
func (t *Transitions) unsettled() bool {
	for _, a := range t.anims {
		if a.restyled && a.varied {
			return true
		}
	}

	return false
}

func isCustom(d *rules.Declaration) bool { return strings.HasPrefix(d.Name(), "--") }

// setsCustom reports whether a keyframe of an sets a custom property.
func setsCustom(an *animation) bool { return an.declares(isCustom) }

// readsLate reports whether a keyframe of an has a value only the element
// settles, as one reading a custom property.
func readsLate(an *animation) bool {
	return an.declares(func(d *rules.Declaration) bool { return d.Late() != nil })
}

// declares reports whether a declaration of an's keyframes is one of which.
func (an *animation) declares(which func(d *rules.Declaration) bool) bool {
	frames := an.frames.Frames()
	for i := range frames {
		declared := frames[i].Declarations()
		for j := range declared {
			if which(&declared[j]) {
				return true
			}
		}
	}

	return false
}

func (t *Transitions) registered(name string) bool {
	return t.env.props != nil && t.env.props.Registered(name)
}

// registeredOn is the style of n with the registered custom property d declares
// worked out on it, the others as n shows them.
func (t *Transitions) registeredOn(n *dom.Node, d *rules.Declaration) *computed.Computed {
	on, parent := n, t.env.initialStyle()
	pseudo := dom.PseudoOf(n) != dom.NoPseudo
	if n != t.root {
		parent = dom.Data(n.Parent()).Style
	}
	if pseudo {
		on = n.Parent()
	}

	c := dom.Data(n).Style.Clone()
	x := &ctx{
		c:      c,
		parent: parent,
		em:     c.Font.Size,
		rem:    t.rem(),
		env:    &t.env,
		root:   n == t.root,
		sized:  true,
		lined:  true,
		node:   on,
		self:   pseudo,
		flow:   properties.FlowOf(c),
	}
	alone := cascaded{longhands: make([]*rules.Declaration, len(properties.Order))}
	x.ownVars(alone, []*rules.Declaration{d})

	return c
}

// stackCustom puts on over what an animation gives the custom property name, at e
// between two of its keyframes, in place of what those before it gave. An implicit
// keyframe gives the element's own.
func (t *Transitions) stackCustom(over []override, name string, from, to key, e float32) []override {
	over = slices.DeleteFunc(over, func(o override) bool { return o.custom == name })
	if t.registered(name) {
		given := t.customOverride(name, from.s, to.s, e)
		given.yields = true

		return append(over, given)
	}

	nearer := from
	if e >= 0.5 {
		nearer = to
	}
	if nearer.decl == nil {
		return over
	}

	return append(over, override{index: -1, custom: name, decl: nearer.decl, yields: true})
}

// standOnBase has the implicit keyframes of over, on an element whose animations set
// a custom property, take the element's value as it is without them, as in Chrome:
// the style under them reads the animated one. One over another animation of the same
// longhand still takes what that gives.
func standOnBase(over []override) {
	for i := range over {
		o := &over[i]
		if o.custom != "" {
			continue
		}
		under := slices.ContainsFunc(over[:i], func(q override) bool {
			return q.custom == "" && q.index == o.index
		})
		if under {
			continue
		}
		for j := range o.comp {
			if o.comp[j] == implicit {
				o.comp[j] = end(computed.ComposeReplace)
			}
		}
	}
}

// standing is the declarations own of the element's custom properties with those its
// animations stand on, and what they start from: the inherited ones, with those its
// animations and transitions give a value, which it then declares no more. An
// !important declaration stands over an animation.
func (x *ctx) standing(own []*rules.Declaration) ([]*rules.Declaration, computed.Customs) {
	decls := own
	var edit computed.Editing
	edited := false
	for _, o := range x.over {
		if o.custom == "" {
			continue
		}
		named := func(d *rules.Declaration) bool { return d.Name() == o.custom }
		important := func(d *rules.Declaration) bool { return named(d) && d.Important() }
		if o.yields && slices.ContainsFunc(own, important) {
			continue
		}
		decls = slices.DeleteFunc(slices.Clone(decls), named)
		if o.decl != nil {
			decls = append(decls, o.decl)
			continue
		}
		if !edited {
			edit, edited = x.inherited.Edit(1), true
		}
		if o.unset {
			edit.Unset(o.custom)
		} else {
			edit.Set(o.custom, computed.Custom{Value: o.value, Tainted: o.tainted})
		}
	}
	if !edited {
		return decls, x.inherited
	}

	return decls, edit.Customs()
}
