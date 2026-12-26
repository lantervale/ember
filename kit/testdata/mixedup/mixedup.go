// Package mixedup takes the kit's variables for style's properties of the same names,
// and the other way round. No line of it compiles.
package mixedup

import (
	"github.com/lantervale/ember/ui/kit"
	"github.com/lantervale/ember/ui/style"
)

var (
	accentProperty = style.Set(style.AccentColor, style.Hex("#8cc7f2"))
	accentVariable = kit.AccentColor(style.Hex("#8cc7f2"))
	borderProperty = style.Set(style.BorderColor, style.Hex("#8cc7f2"))
	borderVariable = kit.BorderColor(style.Hex("#8cc7f2"))
	sizeProperty   = style.Set(style.FontSize, style.Px(20))
	sizeVariable   = kit.FontSize(style.Px(20))
	sizeInAColour  = style.Set(kit.AccentColor, style.Px(20))
)
