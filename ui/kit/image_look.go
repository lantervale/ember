package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func imageLook() []rule {
	image := selector.Class("kit-image")

	return []rule{
		typed(selector.Class("kit-color-rect"),
			style.MinWidth(style.Px(0)),
		),
		typed(selector.Class("kit-nine-patch"),
			style.Display(style.DisplayBlock),
		),
		typed(image,
			style.ObjectFit(style.FitFill),
		),
		typed(image.Class("kit-keep"),
			style.ObjectFit(style.FitNone),
			style.ObjectPosition(style.FromStart(style.Percent(0)), style.FromStart(style.Percent(0))),
		),
		typed(image.Class("kit-keep-centered"),
			style.ObjectFit(style.FitNone),
		),
		typed(image.Class("kit-keep-aspect"),
			style.ObjectFit(style.FitContain),
			style.ObjectPosition(style.FromStart(style.Percent(0)), style.FromStart(style.Percent(0))),
		),
		typed(image.Class("kit-keep-aspect-centered"),
			style.ObjectFit(style.FitContain),
		),
		typed(image.Class("kit-keep-aspect-covered"),
			style.ObjectFit(style.FitCover),
		),
		typed(selector.Class("kit-tile-image"),
			style.BackgroundRepeat(style.RepeatBoth),
			style.BackgroundPosition(style.FromStart(style.Percent(0)), style.FromStart(style.Percent(0))),
		),
	}
}
