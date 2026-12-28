package kit

import (
	"github.com/lantervale/ember/ui/style"
)

// numberFieldStyle is a narrow text input, without Chrome's spin buttons.
//
//nolint:gochecknoglobals // made once, shared by every number field
var numberFieldStyle = style.New(
	lineStyle,
	style.Width(style.Px(72)),
	style.MinWidth(style.Px(56)),
	style.Appearance(style.AppearanceTextfield),
)
