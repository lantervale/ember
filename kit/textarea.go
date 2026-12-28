package kit

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// TextArea is a text to edit, of class "kit-text-area"
// holding text, five lines high unless Rows says otherwise; NoWrap keeps
// its lines whole, scrolling sideways.
func TextArea(text string, args ...ui.Arg) *ui.Node {
	own := []ui.Arg{
		ui.Class("kit-text-area"),
		ui.Text(text),
	}

	return newArea(append(own, args...)...)
}

// areaLine is a TextArea's line height, the old ember/ui's for its 15-point text,
// and areaPad the room above and below its lines.
const (
	areaLine = 18
	areaPad  = 12
)

// Rows makes a TextArea n lines high.
func Rows(n int) ui.Arg {
	height := max(n, 1)*areaLine + areaPad

	return ui.Styled(style.Height(style.Px(float64(height))))
}

// NoWrap keeps a TextArea's lines whole, scrolling sideways instead;
// SetNoWrap changes it while the game runs, and Wraps reads it.
func NoWrap() ui.Arg {
	return args{
		ui.Class("kit-no-wrap"),
		ui.Attr(wrapAttribute, wrapOff),
	}
}

// The attribute by which HTML has a textarea keep its lines whole.
const (
	wrapAttribute = "wrap"
	wrapOff       = "off"
)

// SetNoWrap keeps area's lines whole, or wraps them again.
func SetNoWrap(area *ui.Node, on bool) {
	if on {
		area.AddClass("kit-no-wrap")
		area.SetAttr(wrapAttribute, wrapOff)
	} else {
		area.RemoveClass("kit-no-wrap")
		area.RemoveAttr(wrapAttribute)
	}
}

// Wraps reports whether area wraps its lines, as it does unless NoWrap.
func Wraps(area *ui.Node) bool { return !area.HasClass("kit-no-wrap") }
