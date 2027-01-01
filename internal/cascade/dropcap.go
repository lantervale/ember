package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// dropCap lays st, a ::first-letter's style of an initial-letter, out as
// Chrome does in its block of style block: a float at the line's start
// whose capitals reach from the cap height of the first line to the
// baseline of the size-th, its own baseline on that of the sink-th line,
// its content box from its capitals' height down to where its ink has it
// end (capEnd). A margin of its own on that side moves it from there.
// It reads the fonts' capitals, so a font landing styles it again.
func (r *restyler) dropCap(st, block *computed.Computed, letter string) {
	r.env.used |= 1 << values.UnitCap
	st.OwnText()
	para := r.env.fontUnits(block.Font)
	lh := para.Line
	switch l := block.LineHeight; {
	case l.Normal:
	case l.Factor > 0:
		lh = l.Factor * block.Font.Size
	default:
		lh = l.Px
	}
	own := r.env.fontUnits(st.Font)
	if own.Cap <= 0 || para.Cap <= 0 {
		return
	}
	il := st.InitialLetter
	capital := (il.Size-1)*lh + para.Cap
	st.Font.Size *= capital / own.Cap
	own = r.env.fontUnits(st.Font)
	st.Float = computed.FloatLeft
	if block.Dir == computed.RTL {
		st.Float = computed.FloatRight
	}
	st.BoxSizing = computed.ContentBox
	side := blockStart(st, block.Mode)
	indent := letterIndent(st)
	lead := lineStart(st, block)
	*lead = lead.Plus(indent)
	*side.across = computed.Px(own.Cap)
	st.LineHeight = computed.LineHeight{Px: max(2*own.Cap-own.Ascent+own.Descent, 0)}
	if r.env.ink != nil {
		o := st.Orientation
		if !block.Mode.Vertical() || block.Mode == computed.SidewaysRL || block.Mode == computed.SidewaysLR {
			o = computed.OrientSideways
		}
		if ink, ok := r.env.ink(st.Font, letter, o); ok {
			*side.across = computed.Px(capEnd(own.Cap, ink, o))
			*side.along = computed.Px(max(ink.Length+indent.Px, 0))
			st.TextIndent = indent.Plus(computed.Px(-ink.Start))
		}
	}
	firstBaseline := (lh-para.Ascent-para.Descent)/2 + para.Ascent
	st.InitialLetter.Raise = max(il.Size-float32(il.Sink), 0) * lh
	top := st.InitialLetter.Raise + firstBaseline + float32(il.Sink-1)*lh - own.Cap
	written := *side.margin
	*side.margin = written.Plus(computed.Px(top - side.padding.Px - *side.border))
}

// lineStart is st's margin where the lines of its block start: a drop cap stands after the
// block's text-indent, and the lines go round it there.
func lineStart(st, block *computed.Computed) *computed.Length {
	backwards := block.Dir == computed.RTL
	switch {
	case !block.Mode.Vertical() && backwards:
		return &st.Margin.Right
	case !block.Mode.Vertical():
		return &st.Margin.Left
	case backwards != (block.Mode == computed.SidewaysLR):
		return &st.Margin.Bottom
	}

	return &st.Margin.Top
}

// letterIndent takes from st, a ::first-letter's style, the text-indent of its block, which it
// inherits: it moves the letter in its own box once more, after the line, as in Chrome.
func letterIndent(st *computed.Computed) computed.Length {
	indent := st.TextIndent
	if st.IndentHanging {
		indent = computed.Px(0)
	}
	st.IndentHanging = false

	return indent
}

// capEnd is how far under the top of its capitals, capital tall, the box of a drop cap of
// ink ink ends in text-orientation o (decision 0317): at its baseline, or at the bottom of
// its ink where the letter reaches lower. Turned in a vertical line of mixed text, the ink
// is centered on the capitals, and the box ends where it does.
func capEnd(capital float32, ink computed.Ink, o computed.TextOrientation) float32 {
	turned := o == computed.OrientMixed && ink.Above > 0
	if !turned {
		return capital + ink.Below
	}
	tall := ink.Above + ink.Below

	return (capital + tall) / 2
}

// startSide is where a box has its size across its lines and along them,
// and its margin, padding and border on the side its blocks start from.
type startSide struct {
	across, along, margin, padding *computed.Length
	border                         *float32
}

// blockStart is st's startSide in a block of writing mode mode: a
// vertical drop cap is the horizontal one turned.
func blockStart(st *computed.Computed, mode computed.WritingMode) startSide {
	switch {
	case !mode.Vertical():
		return startSide{&st.Size.Height, &st.Size.Width, &st.Margin.Top, &st.Padding.Top, &st.Border.Top}
	case mode.BlockFromRight():
		return startSide{&st.Size.Width, &st.Size.Height, &st.Margin.Right, &st.Padding.Right, &st.Border.Right}
	default:
		return startSide{&st.Size.Width, &st.Size.Height, &st.Margin.Left, &st.Padding.Left, &st.Border.Left}
	}
}
