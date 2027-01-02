package draw

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
)

// TestSameDrawingInsideLooksIntoAPictureDrawnPlainly holds two boxes drawn through a picture, which
// stands at 10, 10, to the same drawn straight.
func TestSameDrawingInsideLooksIntoAPictureDrawnPlainly(t *testing.T) {
	window := geom.Rect{W: 100, H: 100}
	first, second := geom.Rect{W: 20, H: 20}, geom.Rect{X: 30, Y: 30, W: 20, H: 20}
	unseen := geom.Rect{X: 200, W: 20, H: 20}
	boxes := func(c *List, at float32, of color.Color) {
		for _, r := range []geom.Rect{first, second} {
			c.Rect(geom.Rect{X: r.X + at, Y: r.Y + at, W: r.W, H: r.H}, of)
		}
	}
	whole := geom.Rect{X: 10, Y: 10, W: 300, H: 50}
	round := NewPass()

	for name, c := range map[string]struct {
		held func(c *List)
		show func(c *List, p *Pass)
		same bool
	}{
		"the same": {same: true},
		"with one out of sight that blends": {
			held: func(c *List) {
				boxes(c, 0, color.Red)
				c.SetBlend(Plus)
				c.Rect(unseen, color.Red)
			},
			same: true,
		},
		"of another colour": {held: func(c *List) { boxes(c, 0, color.Blue) }},
		"at another place":  {held: func(c *List) { boxes(c, 1, color.Red) }},
		"one of them alone": {held: func(c *List) { c.Rect(first, color.Red) }},
		"with one that blends": {held: func(c *List) {
			c.SetBlend(Plus)
			boxes(c, 0, color.Red)
		}},
		"with one under them that blends": {held: func(c *List) {
			c.SetBlend(Plus)
			c.Rect(geom.Rect{X: 60, W: 20, H: 20}, color.Red)
			c.SetBlend(Alpha)
			boxes(c, 0, color.Red)
		}},
		"cut by a picture": {show: func(c *List, p *Pass) {
			c.PushClipMask(window, &render.Texture{})
			c.Picture(whole, p, Alpha, nil)
			c.PopClip()
		}},
		"through an effect": {show: func(c *List, p *Pass) {
			p.Effects = []*render.Effect{{}}
			c.Picture(whole, p, Alpha, nil)
		}},
		"blended":        {show: func(c *List, p *Pass) { c.Picture(whole, p, Plus, nil) }},
		"through a mask": {show: func(c *List, p *Pass) { c.Picture(whole, p, Alpha, NewPass()) }},
		"cut by its clip": {show: func(c *List, p *Pass) {
			c.PushClip(geom.Rect{W: 40, H: 40})
			c.Picture(whole, p, Alpha, nil)
			c.PopClip()
		}},
		"in a round clip": {show: func(c *List, p *Pass) {
			c.PushClipRounded(window, [4]float32{9, 9, 9, 9})
			c.Picture(whole, p, Alpha, nil)
			c.PopClip()
		}},
		"in another picture": {show: func(c *List, _ *Pass) { c.Picture(window, round, Alpha, nil) }, same: true},
	} {
		t.Run(name, func(t *testing.T) {
			p := NewPass()
			if c.held == nil {
				c.held = func(c *List) { boxes(c, 0, color.Red) }
			}
			c.held(p.List)
			round.List = &List{}
			round.List.Picture(whole, p, Alpha, nil)
			if c.show == nil {
				c.show = func(c *List, p *Pass) { c.Picture(whole, p, Alpha, nil) }
			}

			list := &List{}
			a := list.Mark()
			c.show(list, p)
			b := list.Mark()
			boxes(list, 10, color.Red)
			_, same := list.SameDrawingInside(a, b, list.Mark(), 0, window, []*Pass{p, round})

			assert.Equal(t, c.same, same)
		})
	}
}
