package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/selectors"
)

// decorations are the decorations drawn on the element's text: its
// parent's, which a float, a box out of the flow and an atomic inline
// leave behind, then its own. A box that is not inline starts lines of
// its own, whose root inline box decorates them, so those it takes are
// drawn in its font. The parent's slice is kept where nothing changes.
func (x *ctx) decorations() []computed.Decoration {
	c := x.c
	var out []computed.Decoration
	if !stopsDecorations(c) {
		out = x.parent.Decorations
		if c.Display != computed.Inline && c.Display != computed.Contents {
			out = decoratedIn(out, c.Font)
		}
	}
	if c.TextDecoration.Line == 0 {
		return out
	}
	return append(slices.Clip(out), computed.Decoration{TextDecoration: c.TextDecoration, Font: c.Font,
		Offset: c.UnderlineOffset, Position: c.UnderlinePosition, RightInVertical: c.Stands() && x.rightUnderlined()})
}

// ownDecorationColour gives the line s itself draws, the last of its decorations, the
// colour s has for it now, in a copy when it is another.
func ownDecorationColour(s *computed.Computed) {
	last := len(s.Decorations) - 1
	if s.TextDecoration.Line == 0 || last < 0 || s.Decorations[last].Color == s.TextDecoration.Color {
		return
	}
	s.Decorations = slices.Clone(s.Decorations)
	s.Decorations[last].Color = s.TextDecoration.Color
}

// drawsOtherwise reports whether a line that s draws for the boxes above it, the first of its
// decorations, is of another colour than above shows it in.
func drawsOtherwise(above, s *computed.Computed) bool {
	if stopsDecorations(s) {
		return false
	}
	for i := range min(len(above.Decorations), len(s.Decorations)) {
		if s.Decorations[i].Color != above.Decorations[i].Color {
			return true
		}
	}

	return false
}

// decorationColoursOf gives the lines s draws for the boxes above it the colours above
// shows them in, in a copy.
func decorationColoursOf(above, s *computed.Computed) {
	s.Decorations = slices.Clone(s.Decorations)
	for i := range min(len(above.Decorations), len(s.Decorations)) {
		s.Decorations[i].Color = above.Decorations[i].Color
	}
}

// rightUnderlined reports whether the element's language is Japanese or
// Korean, whose vertical lines Chrome underlines on their right.
func (x *ctx) rightUnderlined() bool {
	if x.node == nil {
		return false
	}
	lang := strings.ToLower(selectors.Language(x.node))
	for _, l := range []string{"ja", "ko"} {
		if lang == l || strings.HasPrefix(lang, l+"-") {
			return true
		}
	}
	return false
}

func stopsDecorations(c *computed.Computed) bool {
	switch c.Display {
	case computed.InlineBlock, computed.InlineFlex, computed.InlineGrid:
		return true
	case computed.Inline, computed.Block, computed.FlexDisplay, computed.GridDisplay, computed.DisplayNone,
		computed.Contents:
		// in the flow of its parent's text
	}
	return c.Float != computed.FloatNone || c.Position == computed.Absolute || c.Position == computed.FixedPosition
}

// decoratedIn is ds with f as each one's font, in a copy when one changes.
func decoratedIn(ds []computed.Decoration, f computed.Font) []computed.Decoration {
	var out []computed.Decoration
	for i := range ds {
		if ds[i].Font.Equal(f) {
			continue
		}
		if out == nil {
			out = slices.Clone(ds)
		}
		out[i].Font = f
	}
	if out == nil {
		return ds
	}
	return out
}
