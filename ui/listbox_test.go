package ui_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// pictures is a listbox laid out three options a line, 60 high, in a box 100 high that
// scrolls: walls, floor, props / flags, old (dimmed), dungeon / crypt.
func pictures() (*ui.Node, []*ui.Node) {
	var opts []*ui.Node
	lb := html.Div(ui.Attr("role", "listbox"),
		css.Style("display: grid; grid-template-columns: repeat(3, 80px); grid-auto-rows: 60px; "+
			"width: 260px; height: 100px; overflow-y: auto"))
	for _, name := range []string{"walls", "floor", "props", "flags", "old", "dungeon", "crypt"} {
		o := html.Div(ui.Attr("role", "option"), html.Span(ui.Text(name)))
		if name == "old" {
			o.SetAttr("aria-disabled", "true")
		}
		lb.Append(o)
		opts = append(opts, o)
	}
	return lb, opts
}

func TestAListboxSelectsByClickAndActivatesByADoubleClick(t *testing.T) {
	lb, opts := pictures()
	l := liveDoc(t, lb)
	assert.Equal(t, -1, l.doc.Selected(lb))
	l.clickAt(opts[1].Children()[0])
	assert.Equal(t, "true", attr(opts[1], "aria-selected"), "a click inside an option selects it")
	assert.Equal(t, 1, l.doc.Selected(lb))
	assert.True(t, slices.Equal([]*ui.Node{lb}, l.changes))
	assert.True(t, l.doc.Focused(lb), "the listbox takes the focus")

	l.clickAt(opts[1])
	require.Len(t, l.submits, 1, "a second click soon after activates it")
	assert.Same(t, lb, l.submits[0].Node)

	l.clickAt(opts[4])
	assert.Equal(t, 1, l.doc.Selected(lb), "a dimmed option is never selected")
}

func TestAListboxIsWalkedALineAtATime(t *testing.T) {
	lb, opts := pictures()
	l := liveDoc(t, lb)
	l.clickAt(opts[0])
	l.key(input.KeyRight)
	assert.Equal(t, 1, l.doc.Selected(lb))
	l.key(input.KeyDown)
	assert.Equal(t, 3, l.doc.Selected(lb), "below floor is old, dimmed: of the two nearest that can be, the first")
	l.key(input.KeyRight)
	assert.Equal(t, 5, l.doc.Selected(lb), "Right skips the dimmed one")
	l.key(input.KeyDown)
	assert.Equal(t, 6, l.doc.Selected(lb), "the only one on the line below")
	l.key(input.KeyUp)
	assert.Equal(t, 3, l.doc.Selected(lb), "up to the nearest on the line above")
	l.key(input.KeyEnd)
	assert.Equal(t, 6, l.doc.Selected(lb))
	box, sel := l.doc.BorderBox(lb), l.doc.BorderBox(opts[6])
	assert.LessOrEqual(t, sel.Y+sel.H, box.Y+box.H+0.5, "the selection scrolled into view")
	l.key(input.KeyHome)
	assert.Equal(t, 0, l.doc.Selected(lb))
	l.key(input.KeyEnter)
	assert.Len(t, l.submits, 1, "Enter activates the selection")
}

func TestAListboxsOptionsAreSelectablesForAutomation(t *testing.T) {
	lb, opts := pictures()
	l := liveDoc(t, lb)
	assert.Contains(t, l.roles(automation.RoleSelect), "props")
	l.doc.SetSelected(lb, 2)
	assert.Equal(t, "true", attr(opts[2], "aria-selected"))
	assert.Empty(t, l.changes, "SetSelected emits nothing")
}

func TestALineOfOptionsLeavesUpAndDownToTheFocus(t *testing.T) {
	opts := []ui.Arg{ui.Attr("role", "listbox"), ui.TabIndex(0), css.Style("display: flex; gap: 4px")}
	for _, name := range []string{"Fox", "Gladiator", "+"} {
		opts = append(opts, html.Div(ui.Attr("role", "option"), css.Style("width: 40px; height: 40px"), ui.Text(name)))
	}
	lb := html.Div(opts...)
	play := html.Button(ui.Text("Play"))
	l := liveDoc(t, html.Div(css.Style("display: flex; flex-direction: column; align-items: center; gap: 12px"), lb, play))
	l.doc.Focus(lb)
	l.frames(1)
	l.key(input.KeyRight)
	l.key(input.KeyRight)
	assert.Equal(t, 1, l.doc.Selected(lb), "Left and Right walk the line")
	l.key(input.KeyDown)
	assert.True(t, l.doc.Focused(play), "no line below: Down moves the focus on")
	assert.Equal(t, 1, l.doc.Selected(lb), "and leaves the selection")
	l.key(input.KeyUp)
	assert.True(t, l.doc.Focused(lb), "and Up comes back")
}

// A checked option of a listbox wears the selection's colours over a page's
// own option colours, focused or not, as Chrome's sheet sets them important
// (WPT's list-box-important-colors).
func TestAListboxsCheckedOptionKeepsTheSelectionsColours(t *testing.T) {
	sheet := css.CSS(`option {
	background-color: green;
	color: blue;
}`)
	doc := usual.Document(sheet)

	plain := html.Option(ui.Text("option"))
	checked := html.Option(
		ui.Text("focused and checked"),
		ui.Attr("selected", ""),
	)
	lb := html.Select(
		ui.Attr("multiple", ""),
		ui.Attr("size", "4"),
		plain,
		checked,
	)
	doc.Body().Append(lb)

	for _, focused := range []bool{false, true} {
		if focused {
			doc.Focus(lb)
		}
		doc.Layout(geom.V2(400, 300))

		pageBackground, _ := css.ComputedValue(doc, plain, "background-color")
		pageColor, _ := css.ComputedValue(doc, plain, "color")
		background, _ := css.ComputedValue(doc, checked, "background-color")
		color, _ := css.ComputedValue(doc, checked, "color")

		assert.NotEqual(t, pageBackground, background, "the checked option's background, focused %v", focused)
		assert.NotEqual(t, pageColor, color, "the checked option's text, focused %v", focused)
	}
}

// A select's options are its option descendants, in wrappers and optgroups at any
// depth, as a customizable select reads them: a listbox selects each by its place
// (WPT's select-options-id, options re-parsed into a multiple select).
func TestAListboxCountsTheOptionsInItsWrappers(t *testing.T) {
	doc := usual.Document()

	group := html.Optgroup(
		"group",
		html.Option(ui.Text("five")),
	)
	lb := html.Select(
		ui.Attr("multiple", ""),
		html.Option(ui.Text("one")),
		html.Div(
			html.Option(ui.Text("two")),
			html.Div(html.Option(ui.Text("three"))),
			html.Option(ui.Text("four")),
		),
		html.Div(group),
	)
	doc.Body().Append(lb)
	doc.Layout(geom.V2(400, 300))

	for i := range 5 {
		doc.SetSelected(lb, i)

		assert.Equal(t, i, doc.Selected(lb), "option %d selected by its place", i)
	}

	doc.SetSelectedOptions(lb, 1, 4)

	assert.Equal(t, []int{1, 4}, doc.SelectedOptions(lb), "two options, one in a wrapper, one in its optgroup")
}
