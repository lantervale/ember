package ui_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

//nolint:gochecknoglobals // made once, as a kit's
var (
	isSelected = style.Attribute("aria-selected", "true")

	// cellStyle is blue, grey in a hovered row and gold in a selected one.
	cellStyle = style.New(
		style.BackgroundColor(keyBlue),

		style.When(
			style.Parent(style.Hovered),
			style.BackgroundColor(keyGrey),
		),
		style.When(
			style.Parent(isSelected),
			style.BackgroundColor(keyGold),
		),
	)
)

// rowOf is a row of cells, which are given cell.
func rowOf(cell *style.Style, cells int) *ui.Node {
	row := html.Div()
	for range cells {
		row.Append(html.Div(ui.BaseStyle(cell)))
	}

	return row
}

// shownBackground is the background n is drawn with after a layout, where
// css.ComputedValue would work it out anew.
func shownBackground(doc *ui.Document, n *ui.Node) string {
	doc.Layout(geom.V2(640, 400))

	return dom.Data(n).Style.Background.Hex()
}

func TestACellAsksTheRowItIsDirectlyIn(t *testing.T) {
	t.Parallel()
	inner := rowOf(cellStyle, 1)
	outer := rowOf(cellStyle, 1)
	outerCell, innerCell := outer.Children()[0], inner.Children()[0]
	outerCell.Append(html.Div(inner))
	doc := usual.Document()
	doc.Body().Append(outer)

	outer.SetAttr("aria-selected", "true")
	assert.Equal(t, goldShown, shownBackground(doc, outerCell))
	assert.Equal(t, blueShown, shownBackground(doc, innerCell), "its own row is not selected")

	inner.SetAttr("aria-selected", "true")
	outer.RemoveAttr("aria-selected")
	assert.Equal(t, blueShown, shownBackground(doc, outerCell))
	assert.Equal(t, goldShown, shownBackground(doc, innerCell))
}

func TestAHoveredRowTurnsItsCells(t *testing.T) {
	t.Parallel()
	row, other := rowOf(cellStyle, 2), rowOf(cellStyle, 2)
	doc := usual.Document()
	doc.Body().Append(row, other)

	for _, step := range []struct {
		hovered bool
		want    string
	}{
		{false, blueShown},
		{true, greyShown},
		{false, blueShown},
		{true, greyShown},
	} {
		dom.SetState(row, dom.Hover, step.hovered)

		for _, cell := range row.Children() {
			assert.Equal(t, step.want, shownBackground(doc, cell))
		}
		assert.Equal(t, blueShown, shownBackground(doc, other.Children()[0]), "of the other row")
	}
}

// A change of variables alone has the elements under it keep the rules they matched: not
// those that ask the element it is on.
func TestARowThatSetsAVariableTooTurnsItsCells(t *testing.T) {
	t.Parallel()
	setting := style.New(
		style.When(
			style.Hovered,
			style.Set(keyColor, keyRed),
		),
	)
	row := rowOf(cellStyle, 1)
	ui.BaseStyle(setting).Apply(row)
	one := row.Children()[0]
	doc := usual.Document()
	doc.Body().Append(row)
	doc.Layout(geom.V2(640, 400))

	dom.SetState(row, dom.Hover, true)

	assert.Equal(t, greyShown, shownBackground(doc, one))
}

func TestAStyleAsksWhereItsParentStands(t *testing.T) {
	t.Parallel()
	striped := style.New(
		style.BackgroundColor(keyBlue),
		style.When(
			style.Parent(style.Even),
			style.BackgroundColor(keyGrey),
		),
	)
	rows := html.Div(rowOf(striped, 1), rowOf(striped, 1), rowOf(striped, 1))
	first := rows.Children()[0]
	second := rows.Children()[1].Children()[0]
	third := rows.Children()[2].Children()[0]
	doc := usual.Document()
	doc.Body().Append(rows)
	assert.Equal(t, greyShown, shownBackground(doc, second))
	assert.Equal(t, blueShown, shownBackground(doc, third))

	first.Remove()

	assert.Equal(t, blueShown, shownBackground(doc, second), "in the first row now")
	assert.Equal(t, greyShown, shownBackground(doc, third), "in the second")
}

func TestAStyleAsksTwoLevelsUp(t *testing.T) {
	t.Parallel()
	arrow := style.New(
		style.BackgroundColor(keyBlue),
		style.When(
			style.Parent(style.Parent(isSelected)),
			style.BackgroundColor(keyGold),
		),
	)
	mark := html.Div(ui.BaseStyle(arrow))
	head := html.Div(mark)
	panel := html.Div(head)
	doc := usual.Document()
	doc.Body().Append(panel)

	for range 2 {
		panel.SetAttr("aria-selected", "true")
		assert.Equal(t, goldShown, shownBackground(doc, mark))
		panel.SetAttr("aria-selected", "false")
		assert.Equal(t, blueShown, shownBackground(doc, mark))
	}

	head.SetAttr("aria-selected", "true")
	assert.Equal(t, blueShown, shownBackground(doc, mark), "one level up only")
}

func TestACellMovedAsksItsNewRow(t *testing.T) {
	t.Parallel()
	row, selected := rowOf(cellStyle, 1), rowOf(cellStyle, 1)
	selected.SetAttr("aria-selected", "true")
	cell := row.Children()[0]
	doc := usual.Document()
	doc.Body().Append(row, selected)
	assert.Equal(t, blueShown, shownBackground(doc, cell))

	selected.Append(cell)
	assert.Equal(t, goldShown, shownBackground(doc, cell))

	selected.RemoveAttr("aria-selected")
	assert.Equal(t, blueShown, shownBackground(doc, cell))
}

func TestARowThatTurnsWhileItIsHiddenShowsTurned(t *testing.T) {
	t.Parallel()
	row := rowOf(cellStyle, 1)
	table := html.Div(row)
	cell := row.Children()[0]
	doc := usual.Document()
	doc.Body().Append(table)
	assert.Equal(t, blueShown, shownBackground(doc, cell))

	for _, selected := range []bool{true, false} {
		table.SetAttr("hidden", "")
		doc.Layout(geom.V2(640, 400))
		row.SetAttr("aria-selected", fmt.Sprint(selected))
		doc.Layout(geom.V2(640, 400))
		table.RemoveAttr("hidden")

		want := blueShown
		if selected {
			want = goldShown
		}
		assert.Equal(t, want, shownBackground(doc, cell), "selected %v", selected)
	}
}

// A row asked about while it hides, as a menu measured while closed, answers its cells anew
// once it shows, though it turned in the same frame.
func TestARowAskedWhileItIsHiddenShowsAndTurnsAtOnce(t *testing.T) {
	t.Parallel()
	row := rowOf(cellStyle, 1)
	cell := row.Children()[0]
	doc := usual.Document()
	doc.Body().Append(row)
	row.SetAttr("hidden", "")
	doc.Layout(geom.V2(640, 400))
	_, known := css.ComputedValue(doc, cell, "background-color")
	require.True(t, known)

	row.SetAttr("aria-selected", "true")
	row.RemoveAttr("hidden")
	assert.Equal(t, goldShown, shownBackground(doc, cell))

	row.RemoveAttr("aria-selected")
	assert.Equal(t, blueShown, shownBackground(doc, cell))
}

// What the cells do not ask about costs them nothing.
func TestARowRestylesItsCellsOnlyForWhatTheyAsk(t *testing.T) {
	t.Parallel()
	const cells = 10
	inSelected := style.New(
		style.When(
			style.Parent(isSelected),
			style.BackgroundColor(keyGold),
		),
	)
	row := rowOf(inSelected, cells)
	w, doc := inWorld(row)
	w.RunFrames(1)

	dom.SetState(row, dom.Hover, true)
	w.RunFrames(1)
	assert.Equal(t, 1, doc.Costs().Restyled, "the row alone")

	row.SetAttr("aria-selected", "true")
	w.RunFrames(1)
	assert.Equal(t, 1+cells, doc.Costs().Restyled)
}

func inWorld(n *ui.Node) (*world.World, *ui.Document) {
	doc := usual.Document()
	doc.Body().Append(n)
	win := platform.NewWindow(platform.Size(640, 400))
	win.Add(doc)

	return ember.New().AddEntities(win), doc
}

// asking are the styles of the boxes of a random page, each of which asks its parent.
func asking() []*style.Style {
	inBoth := style.Parent(style.Parent(style.Hovered))

	return []*style.Style{
		cellStyle,
		style.New(
			style.When(style.Parent(style.Even), style.Width(style.Px(31))),
			style.When(style.Hovered, style.When(style.Parent(isSelected), style.Width(style.Px(32)))),
		),
		style.New(
			style.When(inBoth, style.When(style.Parent(style.Last), style.Height(style.Px(33)))),
			style.When(style.Parent(style.Parent(isSelected)), style.Height(style.Px(34))),
		),
	}
}

// boxLike is a new box as box is, with all it holds. The style of each is by its title.
func boxLike(box *ui.Node, styles []*style.Style) *ui.Node {
	title, _ := box.Attr("title")
	like := html.Div(ui.Attr("title", title), ui.BaseStyle(styles[len(title)]))
	dom.SetState(like, dom.Hover, dom.StateOf(box).Has(dom.Hover))
	if selected, is := box.Attr("aria-selected"); is {
		like.SetAttr("aria-selected", selected)
	}
	for _, child := range box.Children() {
		like.Append(boxLike(child, styles))
	}

	return like
}

func boxesIn(root *ui.Node) []*ui.Node {
	var boxes []*ui.Node
	dom.Walk(root, func(n *ui.Node) bool {
		boxes = append(boxes, n)

		return true
	})

	return boxes
}

// changeOf changes something of a random box under root, and says what.
func changeOf(r *rand.Rand, root *ui.Node, styles []*style.Style) string {
	boxes := boxesIn(root)
	at := r.IntN(len(boxes))
	box := boxes[at]

	switch r.IntN(5) {
	case 0:
		dom.SetState(box, dom.Hover, !dom.StateOf(box).Has(dom.Hover))
		return fmt.Sprintf("hover of %d", at)
	case 1:
		_, selected := box.Attr("aria-selected")
		if selected {
			box.RemoveAttr("aria-selected")
			return fmt.Sprintf("%d no more selected", at)
		}
		box.SetAttr("aria-selected", "true")
		return fmt.Sprintf("%d selected", at)
	case 2:
		if box != root {
			box.Remove()
		}
		return fmt.Sprintf("%d away", at)
	case 3:
		into := boxes[r.IntN(at+1)]
		if box != root && box != into {
			into.Append(box)
		}
		return fmt.Sprintf("%d moved", at)
	}
	title := strings.Repeat("x", r.IntN(len(styles)))
	box.Append(html.Div(ui.Attr("title", title), ui.BaseStyle(styles[len(title)])))

	return fmt.Sprintf("one more in %d", at)
}

func TestARandomPageAskingParentsRestylesAsAFreshPage(t *testing.T) {
	t.Parallel()
	const (
		rounds = 100
		steps  = 25
	)
	styles := asking()
	look := func(n *ui.Node) string { return fmt.Sprint(dom.Data(n).Style.Background, dom.BorderBoxOf(n)) }
	for seed := range uint64(rounds) {
		r := rand.New(rand.NewPCG(seed, 1652))
		root := html.Div(ui.Attr("title", ""), ui.BaseStyle(styles[0]))
		doc := usual.Document()
		doc.Body().Append(root)
		var log []string
		for range steps {
			for range 1 + r.IntN(3) {
				log = append(log, changeOf(r, root, styles))
			}
			doc.Layout(geom.V2(640, 400))

			like := boxLike(root, styles)
			fresh := usual.Document()
			fresh.Body().Append(like)
			fresh.Layout(geom.V2(640, 400))

			want := boxesIn(like)
			for i, box := range boxesIn(root) {
				require.Equal(t, look(want[i]), look(box), "seed %d, box %d: %s", seed, i, strings.Join(log, "; "))
			}
		}
	}
}

// BenchmarkAHoveredRow hovers a row of a table and leaves it. Its cells turn with it, by a
// variable the row sets or by asking the row, or ask only whether it is selected.
func BenchmarkAHoveredRow(b *testing.B) {
	const (
		rows  = 200
		cells = 8
	)
	setting := style.New(
		style.Set(keyColor, keyBlue),
		style.When(
			style.Hovered,
			style.Set(keyColor, keyGrey),
		),
	)
	reading := style.New(style.BackgroundColor(style.Var(keyColor)))
	inSelected := style.New(
		style.When(
			style.Parent(isSelected),
			style.BackgroundColor(keyGold),
		),
	)

	for _, way := range []struct {
		name      string
		row, cell *style.Style
	}{
		{"variable", setting, reading},
		{"parent", style.New(), cellStyle},
		{"unasked", style.New(), inSelected},
	} {
		b.Run(way.name, func(b *testing.B) {
			b.ReportAllocs()
			table := html.Div()
			for range rows {
				row := rowOf(way.cell, cells)
				ui.BaseStyle(way.row).Apply(row)
				table.Append(row)
			}
			doc := usual.Document()
			doc.Body().Append(table)
			doc.Layout(geom.V2(640, 400))
			one := table.Children()[rows/2]

			on := false
			for b.Loop() {
				on = !on
				dom.SetState(one, dom.Hover, on)
				doc.Layout(geom.V2(640, 400))
			}
		})
	}
}
