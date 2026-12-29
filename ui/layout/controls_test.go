package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func inlineBlock(st *computed.Computed) { st.Display = computed.InlineBlock }

// control is a form control showing shown through its shadow text node.
func control(tag dom.Tag, shown string, edit func(*computed.Computed), children ...*dom.Node) (*dom.Node, *dom.Node) {
	n := el(tag, func(st *computed.Computed) {
		inlineBlock(st)
		if tag != dom.Textarea {
			st.WhiteSpace = computed.NoWrapSpace
		} else {
			st.WhiteSpace = computed.PreWrap
			st.Overflow = computed.Size[computed.Overflow]{Width: computed.OverflowAuto, Height: computed.OverflowAuto}
			st.ScrollbarWidth, st.ScrollbarHeight = 15, 15
		}
		if edit != nil {
			edit(st)
		}
	}, children...)
	shadow := dom.NewText(shown)
	ss := dom.Data(n).Style.Clone()
	dom.Data(shadow).Style = ss
	dom.Data(n).SetShadow(shadow)
	return n, shadow
}

// Ahem's x is 10 wide at 10px, and the engine's max-char estimate is 1.875 of it.
const ahemInputWidth = 200 + 18.75 - 10

func TestAnInputIsTwentyCharactersWide(t *testing.T) {
	in, _ := control(dom.Input, "HI", nil)
	tr := lay(el(dom.Div, block, in), 400)
	assert.Equal(t, geom.Vec2{X: ahemInputWidth, Y: 10}, tr.Of[in].Size)
}

func TestAValueNeverWidensAnInput(t *testing.T) {
	in, _ := control(dom.Input, "a value far longer than twenty characters", nil)
	tr := lay(el(dom.Div, block, in), 1000)
	assert.Equal(t, float32(ahemInputWidth), tr.Of[in].Size.X)
	assert.Equal(t, float32(10), tr.Of[in].Size.Y, "one line, no wrap")
}

func TestAnEmptyInputIsOneLineHigh(t *testing.T) {
	in, _ := control(dom.Input, "", func(st *computed.Computed) {
		st.Padding = computed.All(computed.Px(2))
	})
	tr := lay(el(dom.Div, block, in), 400)
	assert.Equal(t, float32(14), tr.Of[in].Size.Y)
}

func TestTheShadowIsTheInputsTextRun(t *testing.T) {
	in, shadow := control(dom.Input, "HI", nil)
	tr := lay(el(dom.Div, block, in), 400)
	b := tr.Of[in]
	require.Len(t, b.Children, 1)
	run := b.Children[0]
	assert.Equal(t, box.TextRun, run.Kind)
	assert.Same(t, shadow, run.Node)
	require.Len(t, run.Lines, 1)
	assert.Equal(t, "HI", run.Lines[0].Text)
}

func TestAWidthOverridesTheInputsSize(t *testing.T) {
	in, _ := control(dom.Input, "HI", func(st *computed.Computed) { st.Size.Width = computed.Px(50) })
	tr := lay(el(dom.Div, block, in), 400)
	assert.Equal(t, float32(50), tr.Of[in].Size.X)
}

func TestASelectIsItsWidestOption(t *testing.T) {
	opt := func(label string) *dom.Node { return el(dom.Option, nil, text(label)) }
	sel, _ := control(dom.Select, "H", nil, opt("H"), opt("HHHH"), opt("HH"))
	tr := lay(el(dom.Div, block, sel), 400)
	assert.Equal(t, geom.Vec2{X: 40, Y: 10}, tr.Of[sel].Size)
	assert.Len(t, tr.Of[sel].Children, 1, "only the shown label, never the options")
}

func TestATextareaIsTwentyColumnsByTwoRows(t *testing.T) {
	ta, _ := control(dom.Textarea, "HH HH", nil)
	tr := lay(el(dom.Div, block, ta), 400)
	assert.Equal(t, geom.Vec2{X: 200 + 15 + 1, Y: 20}, tr.Of[ta].Size)
}

func TestATextareaWraps(t *testing.T) {
	ta, _ := control(dom.Textarea, "HHHHHHHHHH HHHHHHHHHH HHHHHHHHHH", func(st *computed.Computed) {
		st.Size.Width = computed.Px(150)
		st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
	})
	tr := lay(el(dom.Div, block, ta), 400)
	require.Len(t, tr.Of[ta].Children, 1)
	assert.Len(t, tr.Of[ta].Children[0].Lines, 3)
	assert.Equal(t, float32(20), tr.Of[ta].Size.Y, "the box stays two rows; the rest overflows")
}

func tall(st *computed.Computed) {
	st.Size.Height = computed.Px(32)
	st.Padding = computed.All(computed.Px(3))
}

func TestControlsCentreTheirLine(t *testing.T) {
	in, _ := control(dom.Input, "HI", tall)
	sel, _ := control(dom.Select, "H", tall, el(dom.Option, nil, text("H")))
	btn := el(dom.Button, func(st *computed.Computed) { inlineBlock(st); tall(st) }, text("OK"))
	tr := lay(el(dom.Div, block, in, sel, btn), 600)
	for _, n := range []*dom.Node{in, sel, btn} {
		require.Len(t, tr.Of[n].Children, 1, "%v", dom.TagOf(n))
		assert.Equal(t, float32(11), tr.Of[n].Children[0].Pos.Y, "%v: 3 of padding and (26-10)/2", dom.TagOf(n))
	}
}

func TestAButtonCentresItsBlocks(t *testing.T) {
	inner := el(dom.Div, func(st *computed.Computed) { st.Display = computed.Block; st.Size.Height = computed.Px(10) })
	btn := el(dom.Button, func(st *computed.Computed) { inlineBlock(st); tall(st) }, inner)
	tr := lay(el(dom.Div, block, btn), 600)
	assert.Equal(t, float32(11), tr.Of[inner].Pos.Y)
}

func TestATextareaKeepsItsTextAtTheTop(t *testing.T) {
	ta, _ := control(dom.Textarea, "HH", tall)
	tr := lay(el(dom.Div, block, ta), 600)
	assert.Equal(t, float32(3), tr.Of[ta].Children[0].Pos.Y)
}

func sizedArea(st *computed.Computed) {
	st.Display = computed.Block
	st.Size = computed.Size[computed.Length]{Width: computed.Px(100), Height: computed.Px(20)}
}

func TestATextareasContentIsItsTextAtItsWidth(t *testing.T) {
	empty, _ := control(dom.Textarea, "", sizedArea)
	full, _ := control(dom.Textarea, "HHHH HHHH HHHH HHHH HHHH HHHH", sizedArea)
	tr := lay(el(dom.Div, block, empty, full), 400)
	assert.Equal(t, geom.Vec2{X: 100, Y: 20}, tr.Of[empty].Content, "never less than its box, never the twenty columns")
	assert.Equal(t, geom.Vec2{X: 85, Y: 60}, tr.Of[full].Content, "three lines overflow two rows, so the gutter takes 15")
	require.Len(t, tr.Of[full].Children, 1)
	assert.Len(t, tr.Of[full].Children[0].Lines, 6, "HHHH HHHH fits 100, not 85")
}

func TestATextareaThatFitsKeepsItsWholeWidth(t *testing.T) {
	ta, _ := control(dom.Textarea, "HHHHH HHHH", sizedArea)
	tr := lay(el(dom.Div, block, ta), 400)
	assert.Equal(t, geom.Vec2{X: 100, Y: 20}, tr.Of[ta].Content)
	require.Len(t, tr.Of[ta].Children, 1)
	assert.Len(t, tr.Of[ta].Children[0].Lines, 1)
}

func TestATallControlsBaselineIsItsCentredTexts(t *testing.T) {
	label := el(dom.Span, nil, text("HH"))
	in, _ := control(dom.Input, "HH", func(st *computed.Computed) { st.Size.Height = computed.Px(30) })
	row := el(dom.Div,
		func(st *computed.Computed) { st.Display = computed.FlexDisplay; st.AlignItems = computed.AlignBaseline }, label, in)
	tr := lay(el(dom.Div, block, row), 400)
	assert.Equal(t, float32(10), tr.Of[label].Pos.Y, "the label's baseline on the input's text, 10 down in its 30")
}

func TestARangeTakesChromesNaturalSize(t *testing.T) {
	rng := func(edit func(*computed.Computed)) *dom.Node {
		n := el(dom.Input, func(st *computed.Computed) {
			inlineBlock(st)
			st.Appearance = computed.AppearanceAuto
			if edit != nil {
				edit(st)
			}
		})
		n.SetAttr("type", "range")
		return n
	}
	plain := rng(nil)
	upright := rng(func(st *computed.Computed) { st.Appearance = computed.AppearanceSliderVertical })
	vertical := rng(func(st *computed.Computed) { st.Mode = computed.VerticalRL })
	bare := rng(func(st *computed.Computed) { st.Appearance = computed.AppearanceNone })
	padded := rng(func(st *computed.Computed) {
		st.Appearance, st.BoxSizing = computed.AppearanceSliderVertical, computed.BorderBox
		st.Padding = computed.Sides[computed.Length]{Top: computed.Px(4), Right: computed.Px(4), Bottom: computed.Px(4),
			Left: computed.Px(4)}
	})
	stretched, blockRange := rng(nil), rng(func(st *computed.Computed) { st.Display = computed.Block })
	grid := el(dom.Div, func(st *computed.Computed) { st.Display = computed.GridDisplay }, stretched)
	tr := lay(el(dom.Div, block, el(dom.P, block, plain, upright, vertical, bare, padded), grid, blockRange), 400)
	for name, c := range map[string]struct {
		n    *dom.Node
		want geom.Vec2
	}{
		"a range": {plain, geom.V2(129, 16)}, "slider-vertical": {upright, geom.V2(129, 129)},
		"vertical-rl": {vertical, geom.V2(16, 129)}, "appearance none": {bare, geom.V2(129, 0)},
		"padded border-box": {padded, geom.V2(137, 137)}, "stretched by its grid": {stretched, geom.V2(400, 16)},
		"a block": {blockRange, geom.V2(129, 16)},
	} {
		assert.Equal(t, c.want, tr.Of[c.n].Size, name)
	}
}

// TestAFieldsLineStandsAsInChromesInnerEditor lays out a field of Ahem at 10px, whose
// normal line is 10 high.
func TestAFieldsLineStandsAsInChromesInnerEditor(t *testing.T) {
	percent := computed.Length{
		Kind:      computed.Fixed,
		Percent:   50,
		IsPercent: true,
	}

	for _, c := range []struct {
		name         string
		line         computed.LineHeight
		edit         func(*computed.Computed)
		field        float32
		top, tallest float32
	}{
		{"its own line-height", computed.LineHeight{Px: 20}, nil, 20, 0, 20},
		{"a line the font's size", computed.LineHeight{Factor: 1}, nil, 10, 0, 10},
		{"a line under the font's size", computed.LineHeight{Px: 6}, nil, 10, 0, 10},
		{"a line a fraction over it", computed.LineHeight{Px: 10.5}, nil, 10, 0, 10},
		{"a taller height", computed.LineHeight{Px: 20}, ofHeight(40), 40, 15, 10},
		{"a height as tall", computed.LineHeight{Px: 20}, ofHeight(20), 20, 0, 20},
		{"a shorter height", computed.LineHeight{Px: 20}, ofHeight(12), 12, -4, 20},
		{"a taller min-height", computed.LineHeight{Px: 20}, func(st *computed.Computed) {
			st.MinSize.Height = computed.Px(40)
		}, 40, 10, 20},
		{"a height in percent", computed.LineHeight{Px: 20}, func(st *computed.Computed) {
			st.Size.Height = percent
		}, 10, 0, 10},
		{"an align-content", computed.LineHeight{Px: 20}, func(st *computed.Computed) {
			st.Size.Height = computed.Px(40)
			st.AlignContent = computed.AlignStart
		}, 40, 15, 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			in, _ := control(dom.Input, "HI", func(st *computed.Computed) {
				st.LineHeight = c.line
				if c.edit != nil {
					c.edit(st)
				}
			})
			b := lay(el(dom.Div, block, in), 400).Of[in]
			run := b.Children[0]
			line := run.Lines[0].Rect

			assert.InDelta(t, c.field, b.Size.Y, 0.01, "the field's height")
			assert.InDelta(t, c.top, run.Pos.Y+line.Y, 0.01, "where its line starts")
			assert.InDelta(t, c.tallest, line.H, 0.01, "how tall its line is")
		})
	}

	t.Run("a wider vertical field", func(t *testing.T) {
		in, _ := control(dom.Input, "HI", func(st *computed.Computed) {
			st.LineHeight = computed.LineHeight{Px: 20}
			st.Mode = computed.VerticalRL
			st.Size.Width = computed.Px(50)
		})
		line := lay(el(dom.Div, block, in), 400).Of[in].Children[0].Lines[0].Rect

		assert.InDelta(t, 10, line.W, 0.01, "its line is as wide as its letters")
	})
}

// TestAButtonKeepsItsLineHeight holds what a field drops to fields alone.
func TestAButtonKeepsItsLineHeight(t *testing.T) {
	in, _ := control(dom.Input, "HI", func(st *computed.Computed) {
		st.LineHeight = computed.LineHeight{Px: 6}
	})
	in.SetAttr("type", "submit")

	b := lay(el(dom.Div, block, in), 400).Of[in]

	assert.InDelta(t, 6, b.Size.Y, 0.01)
}

// ofHeight gives a style a height.
func ofHeight(height float32) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Size.Height = computed.Px(height)
	}
}
