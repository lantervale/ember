package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

//nolint:gochecknoglobals // made once, shared by every picture
var (
	colorRectStyle = style.New(
		style.MinWidth(style.Px(0)),
	)

	tileImageStyle = style.New(
		style.BackgroundRepeat(style.RepeatBoth),
		style.BackgroundPosition(style.FromStart(style.Percent(0)), style.FromStart(style.Percent(0))),
	)
)

// imageLook is how the stretch modes of an Image fit its picture in its box, which it fills
// without one. A program asks for one by a class, which a style cannot ask, so these stay
// rules, which weigh nothing: any rule of a program wins over them.
func imageLook() []rule {
	mode := func(class string) selector.Subject {
		return selector.Any().Where(selector.Class("kit-image").Class(class))
	}
	topLeft := style.ObjectPosition(style.FromStart(style.Percent(0)), style.FromStart(style.Percent(0)))

	return []rule{
		typed(mode("kit-keep"),
			style.ObjectFit(style.FitNone),
			topLeft,
		),
		typed(mode("kit-keep-centered"),
			style.ObjectFit(style.FitNone),
		),
		typed(mode("kit-keep-aspect"),
			style.ObjectFit(style.FitContain),
			topLeft,
		),
		typed(mode("kit-keep-aspect-centered"),
			style.ObjectFit(style.FitContain),
		),
		typed(mode("kit-keep-aspect-covered"),
			style.ObjectFit(style.FitCover),
		),
	}
}
