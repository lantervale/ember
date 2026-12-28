package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// tryTurner turns the declarations of an element as the tactics of a
// position-try fallback say. The values are the language's, so it plugs itself in
// (tryTurnerPlug).
type tryTurner interface {
	Turned(on ElementRead, long []*rules.Declaration, flips []computed.Flip) ([]*rules.Declaration, bool)
}

//nolint:gochecknoglobals // the language plugs itself in once, as the program starts
var TryTurnerPlug tryTurner = noTryTurner{}

// noTryTurner is a program without the language: it turns nothing.
type noTryTurner struct{}

func (noTryTurner) Turned(_ ElementRead, long []*rules.Declaration, flips []computed.Flip) ([]*rules.Declaration,
	bool) {
	return long, len(flips) == 0
}

// positionTryNamed is the last @position-try rule named name.
func (r *restyler) positionTryNamed(name string) *rules.PositionTry {
	var found *rules.PositionTry
	for _, s := range r.sheets {
		for i := range s.PositionTries {
			if s.PositionTries[i].Name() == name {
				found = &s.PositionTries[i]
			}
		}
	}
	return found
}

// tries works out the style each of c's position-try-fallbacks gives the
// element: casc with the @position-try rule's declarations over those
// no !important one beats, then flipped as its tactics say, or c with
// the position-area it names. A fallback naming no rule is left out, and so is one
// with tactics when nothing turns the values.
func (r *restyler) tries(x *ctx, c *computed.Computed, casc cascaded, root bool) {
	if len(c.Anchoring.Fallbacks) == 0 || !outOfFlow(c.Position) {
		return
	}
	var out []*computed.Computed
	for _, f := range c.Anchoring.Fallbacks {
		if f.Area.Set {
			t := c.Clone()
			t.Anchoring.Area, t.Anchoring.Tries = f.Area, nil
			out = append(out, t)
			continue
		}
		long := slices.Clone(casc.longhands)
		if f.Name != "" {
			rule := r.positionTryNamed(f.Name)
			if rule == nil {
				continue
			}
			decls := rule.Declarations()
			for i := range decls {
				d := &decls[i]
				for _, name := range properties.Longhands(d.Name()) {
					name = casc.flow.Place(name, d)
					if w := long[properties.Index[name]]; w == nil || !w.Important() {
						long[properties.Index[name]] = d
					}
				}
			}
		}
		y := *x
		t := computed.Starting(initial, x.parent)
		y.c = t
		y.transit, y.over = nil, nil
		y.customs(casc)
		long, turned := TryTurnerPlug.Turned(readOf(&y), long, f.Flips)
		if !turned {
			continue
		}
		y.cascaded(cascaded{longhands: long, custom: casc.custom, flow: casc.flow, list: casc.list}, root)
		t.Anchoring.Tries = nil
		out = append(out, t)
	}
	c.Anchoring.Tries = out
}

func outOfFlow(p computed.Position) bool {
	return p == computed.Absolute || p == computed.FixedPosition
}
