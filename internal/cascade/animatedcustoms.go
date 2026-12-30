package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/color"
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

// settlePasses bounds how many times the keyframes are worked out again for one
// Compute: an element's, then those reading what it set, then its children's.
// One left out by it, under as many that each read their parent's, follows at the
// next Compute.
const settlePasses = 64

// steadyTurns is how many turns an element's keyframes take to settle besides one
// for each custom property they set: the first, those reading them, the font they
// give, and what is measured in it.
const steadyTurns = 4

// settle works the animations out and restyles what they set, again while that
// gave an element whose keyframes set or read a custom property another style.
func (t *Transitions) settle(restyle func()) {
	for _, a := range t.anims {
		a.turns = 0
	}
	t.settling = true
	defer func() { t.settling = false }()

	for t.rounds = 0; t.rounds < settlePasses; {
		if !t.animate() {
			return
		}
		t.rounds++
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
		if a.restyled && (a.varied || a.apart || a.ofParent) {
			return true
		}
	}

	return false
}

// styleAbove is the style n inherits from, nil for the root.
func (t *Transitions) styleAbove(n *dom.Node) *computed.Computed {
	if n == t.root {
		return nil
	}

	return dom.Data(dom.ParentOf(n)).Style
}

// turned counts that the keyframes of n, running, are worked out once more, and has
// a be looped once that is more than their custom properties account for with the
// parent as it was: a registered one in em that gives the font its size, two that
// read each other. They take their initial value then, as in Chrome, where nothing
// would stop them growing.
func (t *Transitions) turned(n *dom.Node, a *nodeAnims, running []*animation) {
	if under := t.styleAbove(n); under != a.under {
		a.under, a.turns = under, 0
	}
	a.turns++

	set := map[string]bool{}
	for _, an := range running {
		an.declares(func(d *rules.Declaration) bool {
			if isCustom(d) {
				set[d.Name()] = true
			}

			return false
		})
	}
	a.looped = a.turns > len(set)+steadyTurns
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
// worked out on it, the others as n shows them, and why the property has not its value.
func (t *Transitions) registeredOn(n *dom.Node, d *rules.Declaration) (*computed.Computed, computed.Refusal) {
	on, parent := n, t.env.initialStyle()
	pseudo := dom.PseudoOf(n) != dom.NoPseudo
	if n != t.root {
		parent = dom.Data(dom.ParentOf(n)).Style
	}
	if pseudo {
		on = dom.ParentOf(n)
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

	return c, x.refused
}

// customMove is what an animation gives the custom property name now, at e between two of its
// keyframes, over base, the element without its animations.
type customMove struct {
	name     string
	base     *computed.Computed
	from, to key
	e        float32
}

// colourShown is the colour n shows now, whose style without its animations is own: by them,
// or else by its transition moving, nil for none, or by those of an element it inherits its colour from.
func (t *Transitions) colourShown(n *dom.Node, own *computed.Computed, moving *run) color.Color {
	paints := t.colourPaints(n)
	if len(paints) == 0 && moving == nil {
		if n == t.root || !own.ColorInherited {
			return own.Color
		}
		above := dom.ParentOf(n)

		return t.colourShown(above, dom.Data(above).Style, t.colourRun(above))
	}

	shown := own.Clone()
	for _, p := range paints {
		p.on(shown, nil)
	}
	longhands[colorIndex].prop.held(shown)
	if moving != nil && len(paints) == 0 {
		moving.on(shown, colorIndex)
	}

	return shown.Color
}

// colourPaints is what the animations of n give its colour now, the earlier first.
func (t *Transitions) colourPaints(n *dom.Node) []paintValue {
	a := t.anims[n]
	if a == nil {
		return nil
	}

	var paints []paintValue
	for _, list := range [][]*animation{a.list, a.scripted} {
		for _, an := range list {
			p, ok := an.progress()
			if !ok {
				continue
			}
			for i := range an.tracks {
				if tr := &an.tracks[i]; tr.custom == "" && tr.index == colorIndex {
					paints = stackPaint(paints, tr.paint(p))
				}
			}
		}
	}

	return paints
}

// colourRun is the transition of the colour of n, nil for none.
func (t *Transitions) colourRun(n *dom.Node) *run {
	a := t.nodes[n]
	if a == nil {
		return nil
	}

	return a.runs[colorIndex]
}

// stackCustom puts on over what m gives its custom property, in place of what the animations
// before it gave, which a registered one may add to. An implicit keyframe gives what is under
// it, and currentcolor is colour. With looped, a registered one has its initial value.
func (t *Transitions) stackCustom(
	over []override,
	m customMove,
	colour func() color.Color,
	looped bool,
) []override {
	name, from, to := m.name, m.from, m.to
	kept := slices.DeleteFunc(slices.Clone(over), func(o override) bool { return o.custom == name })
	if looped && t.registered(name) {
		initial := t.initialOverride(name)
		initial.yields = true

		return append(kept, initial)
	}

	under, flips := customUnder(over, m.base, name)
	value, moves := override{}, false
	if t.registered(name) {
		a, b := registeredEnds(name, from, to, under)
		value, moves = t.customOverride(name, a.showing(colour), b.showing(colour), m.e)
	}
	nearer := from
	if m.e >= 0.5 {
		nearer = to
	}
	switch {
	case !moves && nearer.op == implicit:
		value = flips
	case !t.registered(name):
		value = override{index: -1, custom: name, decl: nearer.decl}
	}
	if value.custom == "" {
		return kept
	}
	value.comp = composite{from.op, to.op}
	value.flips = !moves
	value.yields = true

	return append(kept, value)
}

// showing is e with colour for its currentcolor, and for that of what is under it.
func (e customEnd) showing(colour func() color.Color) customEnd {
	e.Colour = colour
	if e.Under != nil {
		under := *e.Under
		under.Colour = colour
		e.Under = &under
	}

	return e
}

// registeredEnds are what two keyframes give the registered custom property name over under.
// One that reads itself has what stands in for it all the way, unless the other is implicit,
// as in Chrome.
func registeredEnds(name string, from, to key, under customEnd) (customEnd, customEnd) {
	if from.op != implicit && to.op != implicit {
		for _, k := range []key{from, to} {
			if k.refused == computed.ReadsItself {
				alone := customOf(name, k.s)
				alone.Refused = true

				return alone, alone
			}
		}
	}

	return from.custom(name, under), to.custom(name, under)
}

// customUnder is the custom property name as the animations of over leave it, or else as base
// has it, and what an animation over them flips to where it has no keyframe: that too, but the
// element's own, none, over an animation that replaces and flips itself, as in Chrome.
func customUnder(over []override, base *computed.Computed, name string) (customEnd, override) {
	for _, o := range over {
		if o.custom != name {
			continue
		}
		under := customEnd{
			CustomEnd: computed.CustomEnd{Value: o.value, On: base, Refused: o.refused},
			set:       !o.unset,
			tainted:   o.tainted,
		}
		if o.flips && o.comp.replaces() {
			return under, override{}
		}

		return under, o
	}

	return customOf(name, base), override{}
}

// custom is what the keyframe k gives the registered custom property name over under.
func (k key) custom(name string, under customEnd) customEnd {
	if k.op == implicit {
		under.Implicit = true

		return under
	}

	given := customOf(name, k.s)
	if k.refused == computed.WrongType {
		given.Refused = true

		return given
	}

	return given.on(under, computed.Composite(k.op))
}

// initialOverride gives the registered custom property name its initial value.
func (t *Transitions) initialOverride(name string) override {
	initials := t.env.props.InheritedCustoms(computed.Customs{}, true)
	initial, set := initials.Get(name)

	return override{index: -1, custom: name, value: initial.Value, unset: !set}
}

// standOnBase has the keyframes of over and paints that are missing or add, on an element
// whose animations set a custom property or its font, stand on base, the element's style as
// it is without them, as in Chrome: the style under them reads the animated one. One over
// another animation of the same longhand still stands on what that gives.
func standOnBase(base *computed.Computed, over []override, paints []paintValue) {
	for i := range over {
		o := &over[i]
		if o.custom != "" {
			continue
		}
		under := slices.ContainsFunc(over[:i], func(q override) bool {
			return q.custom == "" && q.index == o.index
		})
		if !under {
			o.base = base
		}
	}
	for i := range paints {
		p := &paints[i]
		under := slices.ContainsFunc(paints[:i], func(q paintValue) bool { return q.index == p.index })
		if !under {
			p.base = base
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
