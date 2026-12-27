package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// dropCap lays st, a ::first-letter's style of an initial-letter, out as
// Chrome does in its block of style block: a float at the line's start
// whose capitals reach from the cap height of the first line to the
// baseline of the size-th, its own baseline on that of the sink-th line,
// its content box from its capitals' height down to its baseline, or to
// the bottom of its ink where the letter reaches lower (decision 0317).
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
	*side.across = computed.Px(own.Cap)
	st.LineHeight = computed.LineHeight{Px: max(2*own.Cap-own.Ascent+own.Descent, 0)}
	if r.env.ink != nil {
		o := st.Orientation
		if !block.Mode.Vertical() || block.Mode == computed.SidewaysRL || block.Mode == computed.SidewaysLR {
			o = computed.OrientSideways
		}
		if ink, ok := r.env.ink(st.Font, letter, o); ok {
			if o == computed.OrientSideways {
				*side.across = computed.Px(own.Cap + ink.Below)
			}
			*side.along = computed.Px(ink.Length)
			st.TextIndent = computed.Px(-ink.Start)
		}
	}
	firstBaseline := (lh-para.Ascent-para.Descent)/2 + para.Ascent
	st.InitialLetter.Raise = max(il.Size-float32(il.Sink), 0) * lh
	top := firstBaseline + float32(il.Sink-1)*lh - own.Cap
	*side.margin = computed.Px(top - side.padding.Px - *side.border)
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
