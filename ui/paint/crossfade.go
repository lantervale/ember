package paint

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// crossFade draws l, a cross-fade() layer: each picture at its share of
// the whole, every one sized as the cross-fade is, summed in a picture of
// their own as CSS composes them, so what is under shows through the
// share left clear. A surface without pictures draws them over one
// another, each at its share.
func (p *painter) crossFade(view, area geom.Rect, radius radii, l *computed.BackgroundLayer, st *computed.Computed,
	alpha float32) {
	fades := l.Image.Fades
	shares := computed.Shares(fades)
	natural := scaled(p.fadedNatural(fades, shares, st), l.Image.Scale())
	draw := func(i int) {
		p.fadeLayer(view, area, radius, l, st, fades[i], alpha*shares[i], natural)
	}

	on, ok := p.s.(Pictures)
	if !ok || p.probing {
		for i := range fades {
			draw(i)
		}
		return
	}
	p.inPicture(view)
	group := &layering{on: on, p: p, xf: p.s.Transform()}
	on.BeginPicture()
	p.s.SetTransform(group.xf)
	draw(0)
	for i := 1; i < len(fades); i++ {
		group.layer(computed.BlendPlusLighter, func() { draw(i) })
	}
	group.end()
}

// fadeLayer draws one picture of a cross-fade() at alpha, tiled as the
// layer is: a colour as a picture of that one colour, a picture at the
// cross-fade's natural size where it has one.
func (p *painter) fadeLayer(view, area geom.Rect, radius radii, l *computed.BackgroundLayer, st *computed.Computed,
	f computed.Fade, alpha float32, natural box.Intrinsic) {
	if alpha <= 0 {
		return
	}
	sub := *l
	sub.Image = computed.Image{Source: f.Source, Gradient: f.Gradient}
	if f.Colored {
		sub.Image = computed.Image{Gradient: computed.Solid(f.Color)}
	}
	if natural.Ratio > 0 {
		size := tileSize(l.Size, natural, geom.V2(area.W, area.H), p.snapScale())
		sub.Size = computed.BackgroundSize{Width: computed.Px(size.X), Height: computed.Px(size.Y)}
	}

	p.tiled(view, area, radius, &sub, st, alpha, fade(color.White, alpha), false)
}

// fadedNatural is a cross-fade()'s natural size: the average of its
// pictures' own, weighted by their shares, colours and gradients left
// out; none where no picture has one.
func (p *painter) fadedNatural(fades []computed.Fade, shares []float32, st *computed.Computed) box.Intrinsic {
	var sum geom.Vec2
	total := float32(0)
	for i, f := range fades {
		size, ok := p.naturalOf(f, st)
		if !ok {
			continue
		}
		sum = sum.Add(size.Scale(shares[i]))
		total += shares[i]
	}
	if total <= 0 {
		return box.Intrinsic{}
	}

	return box.Sized(sum.Scale(1 / total))
}

// naturalOf is the natural size of f's picture, false for a colour, a
// gradient or a picture not found.
func (p *painter) naturalOf(f computed.Fade, st *computed.Computed) (geom.Vec2, bool) {
	if f.Colored || f.Gradient != nil {
		return geom.Vec2{}, false
	}
	if v := p.shapes(f.Source); v != nil {
		return v.Intrinsic().Natural(geom.V2(defaultWidth, defaultHeight)), true
	}
	tex := p.find(computed.Image{Source: f.Source}, st)
	if tex == nil {
		return geom.Vec2{}, false
	}
	return tex.Size(), true
}
