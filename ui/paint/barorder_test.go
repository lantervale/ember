package paint //nolint:testpackage // white-box: builds box trees by hand

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
)

// overlaid is a scroller 100×100 with overlay bars, w wide.
func overlaid(w float32, edit func(s *computed.Computed), children ...*box.Box) *box.Box {
	b := list(0)
	b.Size.X = w
	b.Style.ScrollbarOverlay = true
	if edit != nil {
		edit(b.Style)
	}
	b.Append(children...)

	return b
}

func relative(s *computed.Computed) { s.Position = computed.Relative }

func seeThrough(c color.Color) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.Background = c
		s.Opacity = 0.5
	}
}

func above(c color.Color, z int) func(s *computed.Computed) {
	return func(s *computed.Computed) {
		s.Background = c
		s.Position = computed.Relative
		s.ZAuto = false
		s.ZIndex = z
	}
}

// drawOrder names what r drew, in order: a box by its colour, red, green
// or blue, a scroller's bar by its thumb's left edge.
func drawOrder(r *recorder) string {
	var out []string
	for _, o := range r.ops {
		switch {
		case o.Kind == "rect" && o.Color.R > o.Color.G && o.Color.R > o.Color.B:
			out = append(out, "red")
		case o.Kind == "rect" && o.Color.G > o.Color.R:
			out = append(out, "green")
		case o.Kind == "rect" && o.Color.B > o.Color.R:
			out = append(out, "blue")
		case o.Kind == "round" && o.Color.A > 0 && o.Color.R == overlayThumb.R && o.Rect.X < 95:
			out = append(out, "inner bar")
		case o.Kind == "round" && o.Color.A > 0 && o.Color.R == overlayThumb.R:
			out = append(out, "bar")
		}
	}

	return strings.Join(out, ", ")
}

func TestAScrollersBarsComeAfterTheLastBoxItScrolls(t *testing.T) {
	absolute := func(c color.Color) func(s *computed.Computed) {
		return func(s *computed.Computed) {
			seeThrough(c)(s)
			s.Position = computed.Absolute
		}
	}
	for name, c := range map[string]struct {
		in   []*box.Box
		want string
	}{
		"a faint box in it": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 50, seeThrough(red)))}, "red, bar",
		},
		"a static scroller": {
			[]*box.Box{overlaid(200, nil, el(0, 0, 50, 50, seeThrough(red)))}, "red, bar",
		},
		"one with a z-index, over a later one with none": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 50, above(red, 2)), el(0, 0, 50, 50, seeThrough(green)))},
			"green, red, bar",
		},
		"a box outside it, between two of its own": {
			[]*box.Box{
				overlaid(200, relative, el(0, 0, 50, 50, above(red, 1)), el(0, 0, 50, 50, above(blue, 3))),
				el(0, 0, 50, 50, above(green, 2)),
			},
			"red, green, blue, bar",
		},
		"a box outside it, over all it holds": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 50, seeThrough(red))), el(0, 0, 50, 50, above(green, 1))},
			"red, bar, green",
		},
		"a positioned box after one that holds none": {
			[]*box.Box{overlaid(200, nil, el(0, 0, 50, 50, bg(red))), el(0, 0, 50, 50, absolute(green))},
			"red, bar, green",
		},
		"a box with a z-index after one that holds none": {
			[]*box.Box{overlaid(200, nil, el(0, 0, 50, 50, bg(red))), el(0, 0, 50, 50, above(green, 1))},
			"red, bar, green",
		},
		"an absolute box it does not scroll": {
			[]*box.Box{overlaid(200, nil, el(0, 0, 50, 50, seeThrough(red)), el(0, 0, 50, 50, absolute(green)))},
			"red, bar, green",
		},
		"an absolute box in a faint group that does not hold it": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 0, seeThrough(blue), el(0, 0, 50, 50, absolute(red))))},
			"red, bar",
		},
		"only a box under it": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 50, above(red, -1)))}, "red, bar",
		},
		"a box at opacity 0": {
			[]*box.Box{overlaid(200, relative, el(0, 0, 50, 50, func(s *computed.Computed) { s.Opacity = 0 }))}, "bar",
		},
		"one scroller in another": {
			[]*box.Box{overlaid(200, relative, overlaid(80, relative, el(0, 0, 50, 50, seeThrough(red))))},
			"red, inner bar, bar",
		},
		"a scroller of its own context": {
			[]*box.Box{overlaid(200, above(blue, 1), el(0, 0, 50, 50, seeThrough(red)), el(0, 0, 50, 50, bg(green)))},
			"blue, green, red, bar",
		},
		"in an inline-block": {
			[]*box.Box{el(0, 0, 200, 100, func(s *computed.Computed) { s.Display = computed.InlineBlock },
				overlaid(200, nil, el(0, 0, 50, 50, seeThrough(red))))},
			"red, bar",
		},
		"in a float": {
			[]*box.Box{el(0, 0, 200, 100, func(s *computed.Computed) { s.Float = computed.FloatLeft },
				overlaid(200, relative, el(0, 0, 50, 50, seeThrough(red))))},
			"red, bar",
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := paintOne(el(0, 0, 400, 400, nil, c.in...))
			assert.Equal(t, c.want, drawOrder(r))
		})
	}
}

func TestABoxScrolledOutOfViewStillPlacesTheBars(t *testing.T) {
	outside := func(z int) *box.Box { return el(0, 0, 50, 50, above(green, z)) }
	for name, c := range map[string]struct {
		in   []*box.Box
		want string
	}{
		"above a box outside": {
			[]*box.Box{
				overlaid(200, relative, el(0, 0, 50, 50, above(red, 1)), el(0, 300, 50, 50, above(blue, 3))),
				outside(2),
			},
			"red, green, bar",
		},
		"under a later box outside, nothing before it drawn": {
			[]*box.Box{overlaid(200, nil, el(0, 300, 50, 50, seeThrough(blue))), outside(0)}, "bar, green",
		},
		"two scrollers, by the last box of each": {
			[]*box.Box{
				overlaid(80, relative, el(0, 300, 50, 50, above(blue, 1))),
				overlaid(200, relative, el(0, 300, 50, 50, above(blue, 2))),
				outside(3),
			},
			"inner bar, bar, green",
		},
		"in a faint box out of view, which counts alone": {
			[]*box.Box{
				overlaid(200, relative, el(0, 300, 50, 50, seeThrough(blue), el(0, 0, 50, 50, above(blue, 9)))),
				outside(1),
			},
			"bar, green",
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, drawOrder(paintOne(el(0, 0, 400, 400, nil, c.in...))))
		})
	}
}

func TestBarsInAGutterStayWithTheirBox(t *testing.T) {
	b := overlaid(200, relative, el(0, 0, 50, 50, above(red, 1)))
	b.Style.ScrollbarOverlay = false
	b.Scrollbar = geom.V2(15, 0)
	assert.False(t, coversContent(b))

	b.Style.Resize = computed.ResizeBoth
	assert.True(t, coversContent(b), "a resizer lies over the content all the same")

	fits := overlaid(200, relative)
	fits.Content = fits.Size
	assert.False(t, coversContent(fits), "no bar shows")
}

func TestAFixedBoxUnderAScrollersClipPropertyLeavesItsBarsAlone(t *testing.T) {
	fixed := el(0, 0, 50, 50, func(s *computed.Computed) {
		s.Background = green
		s.Position = computed.FixedPosition
	})
	b := overlaid(200, func(s *computed.Computed) {
		s.Position = computed.Absolute
		s.Clip.Set = true
	}, el(0, 0, 50, 50, seeThrough(red)), fixed)

	bound(b)

	last, _ := new(painter).lastHeld(b)
	assert.Equal(t, b.Children[0], last, "its clip property cuts the fixed box, which it does not scroll")
}

func TestALineClampLeavesTheBarsOfWhatItDraws(t *testing.T) {
	clamped := func(b *box.Box) *box.Box {
		past := el(0, 0, 400, 100, nil, b)
		past.Discarded = true

		return el(0, 0, 400, 400, nil, past)
	}

	faded := overlaid(200, relative, el(0, 0, 50, 50, seeThrough(red)))
	assert.Equal(t, 1, strings.Count(drawOrder(paintOne(clamped(faded))), "bar"),
		"a positioned scroller past the clamp is drawn, its bars once")

	held := overlaid(200, nil, el(0, 0, 50, 50, func(s *computed.Computed) {
		s.Background = red
		s.Position = computed.Relative
	}))
	assert.Equal(t, "red", drawOrder(paintOne(clamped(held))), "a static one is not, only the box it scrolls")
}

func TestAScrollerFindsTheLastBoxItHoldsAsAWalkOfAllOfThemDoes(t *testing.T) {
	inContext := above(blue, 1)
	for name, c := range map[string]struct {
		rows     []*box.Box
		heldRise uint32
	}{
		"plain rows": {
			[]*box.Box{el(0, 0, 50, 50, bg(red)), el(0, 0, 50, 50, bg(red))}, 0,
		},
		"one under the flow": {
			[]*box.Box{el(0, 0, 50, 50, above(red, -1))}, 0,
		},
		"two at the highest z-index": {
			[]*box.Box{el(0, 0, 50, 50, above(red, 2)), el(0, 0, 50, 50, above(green, 2)), el(0, 0, 50, 50, relative)}, 3,
		},
		"one deep in a plain row": {
			[]*box.Box{el(0, 0, 50, 50, nil, el(0, 0, 50, 50, nil, el(0, 0, 50, 50, seeThrough(red))))}, 1,
		},
		"one higher in a context of its own": {
			[]*box.Box{el(0, 0, 50, 50, inContext, el(0, 0, 50, 50, above(red, 9))), el(0, 0, 50, 50, relative)}, 2,
		},
		"one in a positioned row": {
			[]*box.Box{el(0, 0, 50, 50, relative, el(0, 0, 50, 50, relative))}, 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := overlaid(200, relative, c.rows...)
			bound(b)
			assert.Equal(t, c.heldRise, b.HeldRise)

			last, z := new(painter).lastHeld(b)
			whole, wholeZ := (&painter{whole: true}).lastHeld(b)
			assert.Same(t, whole, last)
			assert.Equal(t, wholeZ, z)
		})
	}
}

func TestARowThatFadesHasItsListsBarsFindIt(t *testing.T) {
	row := el(0, 0, 50, 50, bg(red))
	list := overlaid(200, relative, row)
	page := tree(el(0, 0, 400, 400, nil, list, el(0, 0, 50, 50, above(green, 0))))
	inked(page)
	assert.Zero(t, list.HeldRise)

	row.Style.Opacity = 0.5
	Reink(page, []*box.Box{row})

	last, _ := new(painter).lastHeld(list)
	assert.Same(t, row, last)
}
