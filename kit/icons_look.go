package kit

import (
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every icon
var (
	// iconStyle is a glyph upright and regular, whatever the text round it.
	iconStyle = style.New(
		style.WhiteSpace(style.WhiteSpaceNoWrap),
		style.FontStyle(style.FontStyleNormal),
		style.FontWeight(style.WeightNormal),
	)

	// iconBeforeStyle keeps an icon apart from the text after it.
	iconBeforeStyle = style.New(
		style.MarginRight(style.Em(0.3)),
	)
)
