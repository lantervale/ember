package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// scrolled holds list in a box 100 points tall that scrolls.
func scrolled(list *ui.Node) *ui.Node {
	return html.Div(css.Style("height: 100px; overflow: auto"), list)
}

// rowsOf is a grid of n rows 20 points tall, under a title stuck to its top.
func rowsOf(of gridParts, n int) *ui.Node {
	tall := css.Style("height: 20px; padding: 0; line-height: 20px")
	title := of.title(ui.Text("Name"), css.Style("height: 20px; padding: 0; line-height: 20px; position: sticky; top: 0"))
	body := of.body()
	for i := range n {
		body.Append(of.row(of.cell(ui.Text(fmt.Sprintf("row %d", i)), tall)))
	}

	return of.grid(css.Style("border-spacing: 0"), of.head(of.row(title)), body)
}

func TestThePageKeysOfAGridGoAPageOfRows(t *testing.T) {
	onEachGrid(t, func(t *testing.T, of gridParts) {
		grid := rowsOf(of, 12)
		l := liveDoc(t, scrolled(grid))
		l.doc.Focus(grid)

		var got []int
		for _, k := range []input.Key{
			input.KeyPageDown, input.KeyPageDown, input.KeyPageDown, input.KeyPageDown, input.KeyPageDown, input.KeyPageUp,
		} {
			l.key(k)
			got = append(got, l.doc.Selected(grid))
		}

		assert.Equal(t, []int{0, 3, 6, 9, 11, 8}, got, "four rows show under the title: a page is three on")
		assert.Len(t, l.changes, 6)
	})
}

func TestThePageKeysOfAListboxKeepToTheirColumn(t *testing.T) {
	list := html.Div(
		ui.Attr("role", "listbox"),
		css.Style("display: grid; grid-template-columns: 50px 50px; width: 100px"),
	)
	for i := range 20 {
		list.Append(html.Div(
			ui.Attr("role", "option"),
			ui.Text(fmt.Sprint(i)),
			css.Style("height: 25px"),
		))
	}
	l := liveDoc(t, scrolled(list))
	l.doc.Focus(list)
	l.doc.SetSelected(list, 1)

	l.key(input.KeyPageDown)
	assert.Equal(t, 7, l.doc.Selected(list), "three lines of two on")
	l.key(input.KeyPageUp)
	assert.Equal(t, 1, l.doc.Selected(list))
	l.key(input.KeyPageUp)
	assert.Equal(t, 1, l.doc.Selected(list), "nothing over the first line")
}

func TestALetterFindsARowOfAGridAndAnOptionOfAListbox(t *testing.T) {
	names := []string{"ant", "bee", "Boa", "cat", "bat", "dog"}
	list := html.Div(ui.Attr("role", "listbox"))
	body := html.Tbody()
	for _, name := range names {
		option := html.Div(ui.Attr("role", "option"), ui.Text(name))
		row := html.Tr(html.Td(ui.Text(name)), html.Td(ui.Text("zebra")))
		if name == "cat" {
			option.SetAttr("aria-disabled", "true")
			row.SetAttr("aria-disabled", "true")
		}
		list.Append(option)
		body.Append(row)
	}
	grid := html.Table(ui.Attr("role", "grid"), body)

	for name, n := range map[string]*ui.Node{"grid": grid, "listbox": list} {
		t.Run(name, func(t *testing.T) {
			l := liveDoc(t, n)
			l.doc.Focus(n)

			var got []int
			for _, letter := range "bbbbcz" {
				l.typed(string(letter))
				l.frames(120)
				got = append(got, l.doc.Selected(n))
			}
			assert.Equal(t, []int{1, 2, 4, 1, 1, 1}, got, "the next each time, a dimmed one never")

			l.typed("b")
			l.typed("o")
			assert.Equal(t, 2, l.doc.Selected(n), "letters close together spell the name")
			assert.Empty(t, l.submits)
		})
	}
}

func TestASpaceBelongsToTheNameBeingSpelt(t *testing.T) {
	onEachGrid(t, func(t *testing.T, of gridParts) {
		body := of.body()
		for _, name := range []string{"ant", "big ant", "big cat"} {
			body.Append(of.row(of.cell(ui.Text(name))))
		}
		grid := of.grid(body)
		l := liveDoc(t, grid)
		l.doc.Focus(grid)
		space := func() {
			l.win.Input().AddText(' ')
			l.key(input.KeySpace)
		}

		l.typed("big")
		space()
		l.typed("c")
		assert.Equal(t, 2, l.doc.Selected(grid))
		assert.Empty(t, l.submits, "no row is activated by its name")

		l.frames(120)
		space()
		assert.Len(t, l.submits, 1, "a space on its own activates")
	})
}

func TestTheKeysPassOverARowThatDoesNotShow(t *testing.T) {
	onEachGrid(t, func(t *testing.T, of gridParts) {
		grid := rowsOf(of, 4)
		rows := grid.Children()[1].Children()
		rows[1].Children()[0].Children()[0].SetText("zebra")
		ui.Styled(style.Display(style.DisplayNone)).Apply(rows[1])
		l := liveDoc(t, grid)
		l.clickAt(rows[0])

		l.key(input.KeyDown)
		assert.Equal(t, 2, l.doc.Selected(grid))

		l.typed("z")
		assert.Equal(t, 2, l.doc.Selected(grid), "a letter finds none of a filtered table's")
	})
}

func TestTheLettersInAListAreThoseOfAProgramThatHearsThem(t *testing.T) {
	list := html.Div(
		ui.Attr("role", "listbox"),
		html.Div(ui.Attr("role", "option"), ui.Text("ant")),
		html.Div(ui.Attr("role", "option"), ui.Text("bee")),
	)
	heard := 0
	l := liveDoc(t, html.Div(list, ui.OnKey(func() { heard++ })))
	l.doc.Focus(list)

	l.win.Input().SetKey(input.KeyB, true)
	l.typed("b")

	assert.Equal(t, -1, l.doc.Selected(list))
	assert.Equal(t, 1, heard)
}
