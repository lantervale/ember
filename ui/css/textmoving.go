//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// tab-size and vertical-align, written from the style they show while a
// transition or an animation moves them.

var (
	_ = writes("tab-size", tabSizeText, whileMoving)
	_ = writes("vertical-align", verticalAlignText, whileMoving)
)

// verticalAlignNames are vertical-align's keywords by the alignment
// each stands for.
//
//nolint:gochecknoglobals // a lookup table
var verticalAlignNames = func() map[computed.VerticalAlign]string {
	names := make(map[computed.VerticalAlign]string, len(verticalAligns))
	for name, align := range verticalAligns {
		names[align] = name
	}
	return names
}()

// tabSizeText is tab-size: a number of spaces, or a length.
func tabSizeText(s *computed.Computed) string {
	if s.TabSize.Length {
		return decimal(s.TabSize.Px) + "px"
	}
	return decimal(s.TabSize.Spaces)
}

// verticalAlignText is vertical-align: its length, or its keyword.
func verticalAlignText(s *computed.Computed) string {
	if s.VerticalAlign == computed.AlignLength {
		return lengthValue(s.VerticalShift)
	}
	return verticalAlignNames[s.VerticalAlign]
}
