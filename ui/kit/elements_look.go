package kit

import (
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// elementsLook is what the kit's own elements are before their classes say more. It
// weighs nothing, so any rule of a program wins over it. A hidden one is left alone: the
// rule that hides it is of the default look, under every rule of the kit.
func elementsLook() []rule {
	press := selector.Any().Where(selector.Tag(pressName))

	return []rule{
		typed(shown(boxName),
			style.Display(style.DisplayBlock),
		),
		typed(shown(pressName),
			style.Display(style.DisplayInlineBlock),
		),
		typed(press,
			style.BoxSizing(style.BorderBox),
			style.AlignContent(style.AlignCenter),
			style.TextAlign(style.TextAlignCenter),
			style.Cursor(style.CursorDefault),
		),
	}
}

// shown is the elements called name that no hidden attribute hides.
func shown(name string) selector.Subject {
	hidden := selector.Any().Attr(selector.Attr("hidden"))

	return selector.Any().Where(selector.Tag(name).Not(hidden))
}
