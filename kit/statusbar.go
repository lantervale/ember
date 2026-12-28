package kit

import (
	"github.com/lantervale/ember/ui"
)

// StatusBar is a box of class "kit-status-bar" along a
// window's bottom reading text in a muted Label of class "kit-status", cut
// with an ellipsis at its end, then children, then an accent dot of class
// "kit-status-dot" while something is unsaved (SetDot). args go on the bar:
// children, classes, an ID.
func StatusBar(text string, args ...ui.Arg) *ui.Node {
	status := Label(
		text,
		ui.Class("kit-status"),
		ui.BaseStyle(statusStyle),
		Truncate(),
	)
	dot := newText(
		ui.Class("kit-status-dot"),
		ui.BaseStyle(statusDotStyle),
		ui.Attr("hidden", ""),
	)

	bar := newBox(
		ui.Class("kit-status-bar"),
		ui.BaseStyle(statusBarStyle),
		status,
	)
	for _, arg := range args {
		arg.Apply(bar)
	}
	bar.Append(dot)

	return bar
}

// Status is the text bar reads.
func Status(bar *ui.Node) string { return bar.Children()[0].Text() }

// SetStatus makes bar read text.
func SetStatus(bar *ui.Node, text string) { bar.Children()[0].SetText(text) }

// Dot reports whether bar's dot shows: something is unsaved.
func Dot(bar *ui.Node) bool { _, hidden := dotOf(bar).Attr("hidden"); return !hidden }

// SetDot shows bar's dot, or hides it.
func SetDot(bar *ui.Node, on bool) {
	if on {
		dotOf(bar).RemoveAttr("hidden")
	} else {
		dotOf(bar).SetAttr("hidden", "")
	}
}

func dotOf(bar *ui.Node) *ui.Node { c := bar.Children(); return c[len(c)-1] }
