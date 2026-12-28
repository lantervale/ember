package paint

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// filteredLayer draws l, a filter() layer: its picture tiled as any
// layer's, drawn apart and shown through the image's filters. What they
// draw past the picture is cut, along each axis it does not repeat on; a
// surface without pictures draws it unfiltered.
func (p *painter) filteredLayer(view, area geom.Rect, radius radii, l *computed.BackgroundLayer, st *computed.Computed,
	alpha float32) {
	plain := *l
	plain.Image.Filters = nil

	on, ok := p.s.(Pictures)
	if !ok || p.probing {
		p.backgroundImage(view, area, radius, &plain, st, alpha)
		return
	}

	unname := p.because("filter()")
	defer unname()
	filters := l.Image.Filters
	if alpha < 1 {
		faded := computed.Filter{Kind: computed.OpacityFilter, Amount: alpha}
		filters = append(filters[:len(filters):len(filters)], faded)
	}
	reach := filterReach(filters)

	if radius.zero() {
		p.s.PushClip(view)
	} else {
		p.s.PushClipRounded(view, radius)
	}
	defer p.s.PopClip()
	if reach > 0 {
		if held, cut := p.unrepeated(view, area, &plain, st); cut {
			p.s.PushClip(held)
			defer p.s.PopClip()
		}
	}

	p.inPicture(grow(view, reach))
	xf := p.s.Transform()
	for range picturesFor(filters) {
		on.BeginPicture()
	}
	p.s.SetTransform(xf)
	p.backgroundImage(grow(view, reach), area, radii{}, &plain, st, 1)
	p.showFiltered(on, filters, xf, func() {})
	p.s.SetTransform(xf)
}

// unrepeated is view cut to l's picture along each axis the picture does
// not repeat on, false where it repeats on both or there is none.
func (p *painter) unrepeated(
	view, area geom.Rect,
	l *computed.BackgroundLayer,
	st *computed.Computed,
) (geom.Rect, bool) {
	natural, ok := p.layerNatural(l, st)
	if !ok {
		return view, false
	}
	at, ok := p.placeTiles(l, natural, area)
	if !ok {
		return view, false
	}

	first := p.snapped(at.first, area, at.rep)
	held, cut := view, false
	if at.rep.X == computed.TileNoRepeat {
		held.X, held.W, cut = first.X, first.W, true
	}
	if at.rep.Y == computed.TileNoRepeat {
		held.Y, held.H, cut = first.Y, first.H, true
	}

	return held, cut
}

// layerNatural is what l's picture asks to be sized by, false while the
// picture is not there.
func (p *painter) layerNatural(l *computed.BackgroundLayer, st *computed.Computed) (box.Intrinsic, bool) {
	if fades := l.Image.Fades; len(fades) > 0 {
		natural := p.fadedNatural(fades, computed.Shares(fades), st)
		return scaled(natural, l.Image.Scale()), true
	}
	if p.layerGradient(l, st) != nil {
		return box.Intrinsic{}, true
	}
	if vec := p.shapes(l.Image.Source); vec != nil {
		return scaled(vec.Intrinsic(), l.Image.Scale()), true
	}
	tex := p.find(l.Image, st)
	if tex == nil {
		return box.Intrinsic{}, false
	}
	natural := box.Sized(tex.Size().Scale(1 / l.Image.Scale()))

	return natural, natural.Ratio > 0
}
