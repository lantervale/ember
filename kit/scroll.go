package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Scroll is a box of class "kit-scroll" that clips its content and scrolls
// it, with bars while it overflows. It may shrink below its content in a row or column.
func Scroll(args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-scroll"),
		ui.BaseStyle(scrollStyle),
	}

	return newBox(append(own, args...)...)
}

// BarMode is when a scrollbar shows, the old ember/ui's.
type BarMode int

const (
	// BarAuto shows the bar when the content overflows that way.
	BarAuto BarMode = iota
	// BarAlways shows it, and reserves its room, even when everything fits.
	BarAlways
	// BarNever hides it while the content still turns by the wheel and keys: overflow
	// auto with scrollbar-width: none, which hides both axes' bars, so BarNever on one
	// axis hides the other's too.
	BarNever
)

// VerticalBar and HorizontalBar set when a Scroll's bars show, as overflow-y and
// overflow-x.
func VerticalBar(m BarMode) ui.Arg {
	overflow := style.OverflowY(overflowOf(m))

	return bar(overflow, m)
}

func HorizontalBar(m BarMode) ui.Arg {
	overflow := style.OverflowX(overflowOf(m))

	return bar(overflow, m)
}

func overflowOf(m BarMode) style.OverflowKind {
	if m == BarAlways {
		return style.OverflowScroll
	}

	return style.OverflowAuto
}

func bar(overflow style.Declaration, m BarMode) ui.Arg {
	if m == BarNever {
		return ui.Styled(overflow, style.ScrollbarWidth(style.ScrollbarNone))
	}

	return ui.Styled(overflow)
}
