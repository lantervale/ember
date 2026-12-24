//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// computedTemplate is grid-template-columns or -rows as the computed style
// keeps it: its tracks, or a subgrid's line names, and whether it is a subgrid.
type computedTemplate struct {
	tracks  []computed.TrackRepeat
	subgrid bool
}

// templateField is where the computed style holds a template: its tracks, and
// its subgrid flag beside them.
type templateField func(c *computed.Computed) (*[]computed.TrackRepeat, *bool)

func (f templateField) of(c *computed.Computed) computedTemplate {
	tracks, subgrid := f(c)

	return computedTemplate{tracks: *tracks, subgrid: *subgrid}
}

func (f templateField) store(c *computed.Computed, template computedTemplate) {
	tracks, subgrid := f(c)
	*tracks = template.tracks
	*subgrid = template.subgrid
}

// describedTemplate is grid-template-columns or -rows: two track lists interpolate
// and add up as trackLists, a subgrid flips.
func describedTemplate(field templateField) describedFlagged[values.Template, computedTemplate] {
	inherit := func(dst, src *computed.Computed) {
		field.store(dst, field.of(src))
	}

	return describedFlagged[values.Template, computedTemplate]{
		resolve: (*ctx).resolveTemplate,
		store:   field.store,
		inherit: inherit,
		anim:    templateMoves(field),
	}
}

// resolveTemplate is a template on the element: a subgrid's line names need
// nothing of it.
func (x *ctx) resolveTemplate(s values.Template) computedTemplate {
	if s.Subgrid {
		return computedTemplate{tracks: s.Lines, subgrid: true}
	}

	return computedTemplate{tracks: x.resolveTrackList(s.Tracks)}
}

// templateMoves is how a template interpolates and adds up.
func templateMoves(field templateField) anim {
	return anim{
		kind: interpolated,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			from, to := field.of(a), field.of(b)
			if from.subgrid || to.subgrid {
				return false
			}

			tracks, ok := trackLists.lerp(from.tracks, to.tracks, t)
			if ok {
				field.store(dst, computedTemplate{tracks: tracks})
			}

			return ok
		},
		equal: func(a, b *computed.Computed) bool {
			one, other := field.of(a), field.of(b)

			return one.subgrid == other.subgrid && trackLists.equal(one.tracks, other.tracks)
		},
		add: func(dst, a, b *computed.Computed, accumulate bool) bool {
			base, added := field.of(a), field.of(b)
			if base.subgrid || added.subgrid {
				return false
			}

			tracks, ok := trackLists.add(base.tracks, added.tracks, accumulate)
			if ok {
				field.store(dst, computedTemplate{tracks: tracks})
			}

			return ok
		},
	}
}
