package kit

import (
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every text area
var textAreaStyle = style.New(
	style.CaretColor(style.Var(AccentColor)),
	fieldStyle,
	darkBarsStyle,
	style.Width(style.Px(240)),
	style.MinWidth(style.Px(120)),
	style.Height(style.Px(102)),
	style.PaddingXY(style.Px(7), style.Px(5)),
	style.LineHeight(style.LineHeightOf(style.Px(18))),
	style.WhiteSpace(style.WhiteSpacePreWrap),
	style.Overflow(style.OverflowAuto),
	style.Resize(style.ResizeNone),

	style.When(
		style.Attribute(wrapAttribute, wrapOff),
		style.WhiteSpace(style.WhiteSpacePre),
	),
)
